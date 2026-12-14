//go:build windows

// Epic Account Switcher (WebView2 UI) - one Windows user, many Epic accounts.
// Storage is shared with EpicSwitch.bat:  <exe folder>\Accounts\<MachineGuid>\<name>.ini + current.txt
package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed ui.html
var uiHTML string

//go:embed logo.png
var logoPNG []byte

//go:embed fonts/Vazirmatn-Regular.woff2
var fontRegular []byte

//go:embed fonts/Vazirmatn-Medium.woff2
var fontMedium []byte

//go:embed fonts/Vazirmatn-Bold.woff2
var fontBold []byte

const appTitle = "Epic Account Switcher"

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	pMessageBoxW     = user32.NewProc("MessageBoxW")
	pGetDpiForSystem = user32.NewProc("GetDpiForSystem")
	pGetWindowRect   = user32.NewProc("GetWindowRect")
	pSetWindowPos    = user32.NewProc("SetWindowPos")
	pSysParamsInfo   = user32.NewProc("SystemParametersInfoW")
	pGetWindowLongW  = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongW  = user32.NewProc("SetWindowLongPtrW")
	pShowWindow      = user32.NewProc("ShowWindow")
	pGetDpiForWindow = user32.NewProc("GetDpiForWindow")

	dwmapi                    = syscall.NewLazyDLL("dwmapi.dll")
	pDwmSetWindowAttribute    = dwmapi.NewProc("DwmSetWindowAttribute")
	pDwmExtendFrameIntoClient = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
)

type rect struct{ L, T, R, B int32 }

func workArea() rect {
	var r rect
	pSysParamsInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0) // SPI_GETWORKAREA
	return r
}

// placeWindow keeps the window on screen; center=true centers it on the work area.
func placeWindow(hwnd uintptr, center bool) {
	var r rect
	pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	wa := workArea()
	w, h := r.R-r.L, r.B-r.T
	x, y := r.L, r.T
	if center {
		x = wa.L + (wa.R-wa.L-w)/2
		y = wa.T + (wa.B-wa.T-h)/2
	}
	if y+h > wa.B {
		y = wa.B - h
	}
	if y < wa.T {
		y = wa.T
	}
	if x+w > wa.R {
		x = wa.R - w
	}
	if x < wa.L {
		x = wa.L
	}
	pSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, 0x0001|0x0004|0x0010)
}

// frameless: no Windows title bar/border; keeps taskbar + minimize; Win11 rounded corners + shadow.
func frameless(hwnd uintptr) {
	gwlStyle := ^uintptr(15) // -16
	st, _, _ := pGetWindowLongW.Call(hwnd, gwlStyle)
	st &^= 0x00C00000 | 0x00040000 | 0x00010000 // caption, thick frame, maximize box
	st |= 0x80000000 | 0x00020000 | 0x00080000  // popup, minimize box, sysmenu
	pSetWindowLongW.Call(hwnd, gwlStyle, st)
	if pDwmSetWindowAttribute.Find() == nil {
		pref := int32(2) // DWMWCP_ROUND
		pDwmSetWindowAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&pref)), 4)
		dark := int32(1)
		pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
		border := uint32(0x003a2c27)
		pDwmSetWindowAttribute.Call(hwnd, 34, uintptr(unsafe.Pointer(&border)), 4)
	}
	if pDwmExtendFrameIntoClient.Find() == nil {
		m := [4]int32{0, 0, 0, 1}
		pDwmExtendFrameIntoClient.Call(hwnd, uintptr(unsafe.Pointer(&m)))
	}
	pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, 0x0001|0x0002|0x0004|0x0020)
}

func windowDPI(hwnd uintptr) int {
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(hwnd); d > 0 {
			return int(d)
		}
	}
	return 96
}

func resize(hwnd uintptr, w, h int) {
	pSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(w), uintptr(h), 0x0002|0x0004|0x0010)
}

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func msgBox(text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(appTitle))), 0x10)
}

// ---------------------------------------------------------------- storage / Epic logic
var (
	baseDir  string // <exe>\Accounts
	storeDir string // <exe>\Accounts\<MachineGuid>
	iniPath  string
	epicExe  string
)

func machineID() string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, u16(`SOFTWARE\Microsoft\Cryptography`), 0, syscall.KEY_READ|0x0100, &h) == nil {
		defer syscall.RegCloseKey(h)
		buf := make([]uint16, 128)
		n := uint32(len(buf) * 2)
		var typ uint32
		if syscall.RegQueryValueEx(h, u16("MachineGuid"), nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n) == nil {
			if s := syscall.UTF16ToString(buf); s != "" {
				return s
			}
		}
	}
	return os.Getenv("COMPUTERNAME")
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func setupPaths() {
	exe, _ := os.Executable()
	baseDir = filepath.Join(filepath.Dir(exe), "Accounts")
	storeDir = filepath.Join(baseDir, machineID())
	os.MkdirAll(storeDir, 0o755)

	cfgRoot := filepath.Join(os.Getenv("LOCALAPPDATA"), "EpicGamesLauncher", "Saved", "Config")
	cfg := filepath.Join(cfgRoot, "WindowsEditor")
	if !exists(cfg) && exists(filepath.Join(cfgRoot, "Windows", "GameUserSettings.ini")) {
		cfg = filepath.Join(cfgRoot, "Windows")
	}
	os.MkdirAll(cfg, 0o755)
	iniPath = filepath.Join(cfg, "GameUserSettings.ini")

	epicExe = findEpicExe()
}

// findEpicExe looks in the usual folders, then asks Windows where the launcher is registered.
func findEpicExe() string {
	cands := []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Epic Games", "Launcher", "EpicGamesLauncher.exe")}
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		for _, arch := range []string{"Win64", "Win32"} {
			cands = append(cands, filepath.Join(root, "Epic Games", "Launcher", "Portal", "Binaries", arch, "EpicGamesLauncher.exe"))
		}
	}
	// the epic:// link handler and the uninstall entry point at the real install folder
	for _, k := range []struct {
		root syscall.Handle
		path string
		val  string
	}{
		{syscall.HKEY_CLASSES_ROOT, `com.epicgames.launcher\shell\open\command`, ""},
		{syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Epic Games\EpicGamesLauncher`, "AppDataPath"},
	} {
		if v := regString(k.root, k.path, k.val); v != "" {
			v = strings.Trim(strings.SplitN(strings.TrimPrefix(v, `"`), `"`, 2)[0], " ")
			if strings.HasSuffix(strings.ToLower(v), ".exe") {
				cands = append(cands, v, filepath.Join(filepath.Dir(v), "EpicGamesLauncher.exe"))
			}
		}
	}
	for _, c := range cands {
		if exists(c) {
			return c
		}
	}
	return ""
}

func regString(root syscall.Handle, path, name string) string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(root, u16(path), 0, syscall.KEY_READ|0x0100, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf) * 2)
	var typ uint32
	var namePtr *uint16
	if name != "" {
		namePtr = u16(name)
	}
	if syscall.RegQueryValueEx(h, namePtr, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func currentAccount() string {
	b, err := os.ReadFile(filepath.Join(storeDir, "current.txt"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func setCurrent(name string) error {
	return os.WriteFile(filepath.Join(storeDir, "current.txt"), []byte(name+"\r\n"), 0o644)
}

func savedAccounts() []string {
	var out []string
	seen := map[string]bool{}
	entries, _ := os.ReadDir(storeDir)
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, "_") {
			continue
		}
		var name string
		switch {
		case e.IsDir() && strings.HasSuffix(strings.ToLower(n), v2Suffix):
			name = n[:len(n)-len(v2Suffix)]
		case !e.IsDir() && strings.EqualFold(filepath.Ext(n), ".ini"):
			name = strings.TrimSuffix(n, filepath.Ext(n))
		default:
			continue
		}
		if !seen[strings.ToLower(name)] {
			seen[strings.ToLower(name)] = true
			out = append(out, name)
		}
	}
	return out
}

// ---------------------------------------------------------------- new Epic launcher (v2)
const v2Suffix = ".eglv2"

func v2Root() string            { return filepath.Join(os.Getenv("LOCALAPPDATA"), "com.epicgames.eglv2") }
func v2AuthDir() string         { return filepath.Join(v2Root(), "auth") }
func v2Slot(name string) string { return filepath.Join(storeDir, name+v2Suffix) }

// isV2: the new launcher is installed (it keeps its login in the auth folder, not in the old ini).
func isV2() bool { return exists(v2Root()) }

func hasToken(dir string) bool {
	m, _ := filepath.Glob(filepath.Join(dir, "access-token-*.dpapi"))
	return len(m) > 0
}

// copyDirFiles replaces every file in dst with the files of src (one level, which is all auth uses).
func copyDirFiles(src, dst string) error {
	os.MkdirAll(dst, 0o755)
	old, _ := os.ReadDir(dst)
	for _, e := range old {
		if !e.IsDir() {
			os.Remove(filepath.Join(dst, e.Name()))
		}
	}
	files, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range files {
		if e.IsDir() {
			continue
		}
		if err := copyFile(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func clearDirFiles(dir string) {
	files, _ := os.ReadDir(dir)
	for _, e := range files {
		if !e.IsDir() {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// epicDisplayName: the Epic name inside the saved access token (always the real account),
// else the name the launcher cached in auth.json (can be stale).
func epicDisplayName(dir string) string {
	if _, dn := tokenInfo(dir); dn != "" {
		return dn
	}
	b, err := os.ReadFile(filepath.Join(dir, "auth.json"))
	if err != nil {
		return ""
	}
	var a struct {
		Prod struct {
			AccountInfo struct {
				DisplayName string `json:"display_name"`
			} `json:"account_info"`
		} `json:"prod"`
	}
	json.Unmarshal(b, &a)
	return a.Prod.AccountInfo.DisplayName
}

func accountSaved(name string) bool {
	if isV2() {
		return hasToken(v2Slot(name)) && hasKeychain(v2Slot(name))
	}
	return exists(filepath.Join(storeDir, name+".ini"))
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	return os.Rename(tmp, dst)
}

func epicRunning() bool { return processRunning("EpicGamesLauncher.exe") }

// Fortnite keeps its graphics settings locally, so each account gets its own copy.
func fortniteRunning() bool {
	return processRunning("FortniteClient-Win64-Shipping.exe") || processRunning("FortniteLauncher.exe")
}

func fnGfxPath() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "FortniteGame", "Saved", "Config", "WindowsClient", "GameUserSettings.ini")
}

func gfxSlot(name string) string { return filepath.Join(storeDir, name+".fortnite-gfx.cfg") }

func processRunning(exe string) bool {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(snap)
	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = syscall.Process32First(snap, &pe); err == nil; err = syscall.Process32Next(snap, &pe) {
		if strings.EqualFold(syscall.UTF16ToString(pe.ExeFile[:]), exe) {
			return true
		}
	}
	return false
}

func hidden(name string, args ...string) {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	c.Run()
}

func closeEpic() {
	if !epicRunning() {
		return
	}
	hidden("taskkill", "/im", "EpicGamesLauncher.exe")
	for i := 0; i < 16 && epicRunning(); i++ {
		time.Sleep(500 * time.Millisecond)
	}
	if epicRunning() {
		hidden("taskkill", "/f", "/t", "/im", "EpicGamesLauncher.exe")
	}
	hidden("taskkill", "/f", "/im", "EpicWebHelper.exe")
	time.Sleep(time.Second)
}

func saveCurrent() {
	cur := currentAccount()
	if isV2() {
		if cur == "" {
			saveV2Login(filepath.Join(storeDir, "_before-first-switch"+v2Suffix), "")
		} else {
			saveV2Login(v2Slot(cur), cur)
		}
	}
	if !exists(iniPath) {
		return
	}
	if cur == "" {
		copyFile(iniPath, filepath.Join(storeDir, "_before-first-switch.ini"))
		return
	}
	copyFile(iniPath, filepath.Join(storeDir, cur+".ini"))
	if exists(fnGfxPath()) {
		copyFile(fnGfxPath(), gfxSlot(cur))
	}
}

func startEpic() error {
	if epicExe == "" || !exists(epicExe) {
		epicExe = findEpicExe()
	}
	if epicExe != "" {
		c := exec.Command(epicExe)
		c.Dir = filepath.Dir(epicExe)
		return c.Start()
	}
	// last resort: Windows opens Epic through its registered link
	c := exec.Command("cmd.exe", "/c", "start", "", "com.epicgames.launcher://store")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c.Start()
}

func epicInstalled() bool {
	return epicExe != "" && exists(epicExe) || regString(syscall.HKEY_CLASSES_ROOT, `com.epicgames.launcher`, "") != ""
}

func switchTo(name string) (bool, error) {
	if !epicInstalled() {
		return false, errors.New(tr("Epic Games Launcher پیدا نشد", "Epic Games Launcher was not found"))
	}
	if strings.EqualFold(currentAccount(), name) {
		if !epicRunning() {
			saveCurrent()
		}
		return !accountSaved(name), startEpic()
	}
	if fortniteRunning() {
		return false, errors.New(tr("اول Fortnite رو ببند، بعد اکانت رو عوض کن (تا تنظیمات گرافیکش درست ذخیره بشه)", "Close Fortnite first, then switch accounts (so its graphics settings are saved correctly)"))
	}
	closeEpic()
	saveCurrent()
	// this account's own Fortnite graphics (first time: it keeps the current ones)
	if exists(gfxSlot(name)) {
		os.MkdirAll(filepath.Dir(fnGfxPath()), 0o755)
		copyFile(gfxSlot(name), fnGfxPath())
	}

	needsLogin := !accountSaved(name)
	if isV2() {
		if accountSaved(name) {
			if err := copyDirFiles(v2Slot(name), v2AuthDir()); err != nil {
				return false, err
			}
			restoreCreds(v2Slot(name))
		} else {
			clearDirFiles(v2AuthDir()) // new account: the launcher asks to sign in
			clearCreds()
		}
	}
	// old launcher's login file (harmless if the old launcher is gone)
	slot := filepath.Join(storeDir, name+".ini")
	if exists(slot) {
		copyFile(slot, iniPath)
	} else if !isV2() {
		os.Remove(iniPath)
	}
	if err := setCurrent(name); err != nil {
		return false, err
	}
	return needsLogin, startEpic()
}

func validName(n string) error {
	if n == "" {
		return errors.New(tr("اسم اکانت رو بنویس", "Type an account name"))
	}
	if strings.HasPrefix(n, "_") || strings.HasPrefix(n, ".") || len([]rune(n)) > 32 || strings.ContainsAny(n, `\/:*?"<>|`) {
		return errors.New(tr(`اسم نباید با _ شروع بشه و نباید این‌ها رو داشته باشه:  \ / : * ? " < > |`, `The name can't start with _ or contain:  \ / : * ? " < > |`))
	}
	return nil
}

// match an existing account name case-insensitively
func canonical(n string) string {
	for _, a := range savedAccounts() {
		if strings.EqualFold(a, n) {
			return a
		}
	}
	if c := currentAccount(); strings.EqualFold(c, n) {
		return c
	}
	return n
}

// ---------------------------------------------------------------- settings
// tr picks the message in the UI language (Persian by default).
func tr(fa, en string) string {
	cfgMu.Lock()
	l := cfg.Lang
	cfgMu.Unlock()
	if l == "en" {
		return en
	}
	return fa
}

type settings struct {
	AutoClose bool     `json:"autoClose"`
	Order     []string `json:"order"`
	Lang      string   `json:"lang"`
	// last update check (update.go)
	UpdateCheck int64       `json:"updateCheck,omitempty"`
	Update      *updateInfo `json:"update,omitempty"`
}

var (
	cfgMu sync.Mutex
	cfg   = settings{AutoClose: true}
)

func settingsPath() string { return filepath.Join(baseDir, "settings.json") }

func loadSettings() {
	if b, err := os.ReadFile(settingsPath()); err == nil {
		json.Unmarshal(b, &cfg)
	}
}

func saveSettings() {
	b, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(settingsPath(), b, 0o644)
}

// ---------------------------------------------------------------- state for the UI
type account struct {
	Name    string `json:"name"`
	Saved   bool   `json:"saved"`
	Current bool   `json:"current"`
	Epic    string `json:"epic"` // display name of the saved login (new launcher)
}

type state struct {
	Accounts    []account `json:"accounts"`
	EpicRunning bool      `json:"epicRunning"`
	EpicFound   bool      `json:"epicFound"`
	AutoClose   bool      `json:"autoClose"`
	Busy        bool      `json:"busy"`
	Lang        string    `json:"lang"`
}

var (
	busyMu sync.Mutex
	busy   bool
)

func getState() state {
	cur := currentAccount()
	names := savedAccounts()
	saved := map[string]bool{}
	for _, n := range names {
		saved[strings.ToLower(n)] = true
	}
	if cur != "" && !saved[strings.ToLower(cur)] {
		names = append(names, cur)
	}

	cfgMu.Lock()
	order := map[string]int{}
	for i, n := range cfg.Order {
		order[strings.ToLower(n)] = i
	}
	auto := cfg.AutoClose
	lang := cfg.Lang
	cfgMu.Unlock()
	sort.SliceStable(names, func(i, j int) bool {
		oi, iok := order[strings.ToLower(names[i])]
		oj, jok := order[strings.ToLower(names[j])]
		switch {
		case iok && jok:
			return oi < oj
		case iok != jok:
			return iok
		}
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})

	st := state{EpicRunning: epicRunning(), EpicFound: epicInstalled(), AutoClose: auto, Lang: lang}
	busyMu.Lock()
	st.Busy = busy
	busyMu.Unlock()
	for _, n := range names {
		a := account{Name: n, Current: strings.EqualFold(n, cur)}
		if isV2() {
			a.Saved = accountSaved(n)
			a.Epic = ""
			if a.Saved {
				a.Epic = epicDisplayName(v2Slot(n))
			}
			if _, live := credRead(mainCredTarget); a.Current && live && hasToken(v2AuthDir()) {
				a.Saved = true
				a.Epic = epicDisplayName(v2AuthDir())
			}
		} else {
			a.Saved = saved[strings.ToLower(n)]
		}
		st.Accounts = append(st.Accounts, a)
	}
	if st.Accounts == nil {
		st.Accounts = []account{}
	}
	return st
}

func remember(name string) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	for _, n := range cfg.Order {
		if strings.EqualFold(n, name) {
			return
		}
	}
	cfg.Order = append(cfg.Order, name)
	saveSettings()
}

// ---------------------------------------------------------------- main
func main() {
	setupPaths()
	loadSettings()
	if !epicRunning() {
		saveCurrent()
	}

	dpi := 96
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d > 0 {
			dpi = int(d)
		}
	}
	px := func(v int) uint { return uint(v * dpi / 96) }

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "EpicAccountSwitcher"),
		WindowOptions: webview2.WindowOptions{
			Title:  appTitle,
			Width:  px(660),
			Height: px(560),
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		msgBox("برای اجرای این برنامه «Microsoft Edge WebView2 Runtime» لازمه.\nاز سایت مایکروسافت نصبش کن و دوباره امتحان کن.\n\nThis app needs the Microsoft Edge WebView2 Runtime. Please install it and try again.")
		return
	}
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	frameless(hwnd)
	if d := windowDPI(hwnd); d > dpi {
		dpi = d
	}
	resize(hwnd, int(px(680)), int(px(330)))
	placeWindow(hwnd, true)

	w.Bind("getState", func() state { return getState() })

	w.Bind("refresh", func() state {
		busyMu.Lock()
		b := busy
		busyMu.Unlock()
		if !b && !epicRunning() {
			saveCurrent()
		}
		return getState()
	})

	w.Bind("switchAccount", func(name string) (string, error) {
		name = strings.TrimSpace(name)
		if err := validName(name); err != nil {
			return "", err
		}
		name = canonical(name)
		busyMu.Lock()
		if busy {
			busyMu.Unlock()
			return "", errors.New(tr("یه لحظه صبر کن، هنوز داره اکانت قبلی رو باز می‌کنه", "Hold on, still opening the previous account"))
		}
		busy = true
		busyMu.Unlock()
		remember(name)

		go func() {
			needsLogin, err := switchTo(name)
			busyMu.Lock()
			busy = false
			busyMu.Unlock()
			res := map[string]any{"name": name, "needsLogin": needsLogin, "error": ""}
			if err != nil {
				res["error"] = err.Error()
			}
			b, _ := json.Marshal(res)
			w.Dispatch(func() { w.Eval("window.onSwitched(" + string(b) + ")") })

			cfgMu.Lock()
			auto := cfg.AutoClose
			cfgMu.Unlock()
			if err == nil && !needsLogin && auto {
				time.Sleep(1200 * time.Millisecond)
				w.Dispatch(func() { w.Terminate() })
			}
		}()
		return name, nil
	})

	w.Bind("removeAccount", func(name string) error {
		if strings.EqualFold(name, currentAccount()) {
			return errors.New(tr("این اکانت الان فعاله؛ اول یه اکانت دیگه رو باز کن", "This account is active right now; open another account first"))
		}
		os.Remove(filepath.Join(storeDir, name+".ini"))
		os.Remove(gfxSlot(name))
		os.RemoveAll(v2Slot(name))
		cfgMu.Lock()
		var keep []string
		for _, n := range cfg.Order {
			if !strings.EqualFold(n, name) {
				keep = append(keep, n)
			}
		}
		cfg.Order = keep
		saveSettings()
		cfgMu.Unlock()
		return nil
	})

	w.Bind("renameAccount", func(oldName, newName string) error {
		newName = strings.TrimSpace(newName)
		if err := validName(newName); err != nil {
			return err
		}
		if strings.EqualFold(oldName, newName) && oldName == newName {
			return nil
		}
		if !strings.EqualFold(oldName, newName) {
			for _, a := range savedAccounts() {
				if strings.EqualFold(a, newName) {
					return errors.New(tr("اکانتی با این اسم از قبل هست", "An account with this name already exists"))
				}
			}
		}
		oldIni := filepath.Join(storeDir, oldName+".ini")
		if exists(oldIni) {
			if err := os.Rename(oldIni, filepath.Join(storeDir, newName+".ini")); err != nil {
				return err
			}
		}
		if exists(gfxSlot(oldName)) {
			os.Rename(gfxSlot(oldName), gfxSlot(newName))
		}
		if exists(v2Slot(oldName)) {
			os.Rename(v2Slot(oldName), v2Slot(newName))
		}
		if strings.EqualFold(currentAccount(), oldName) {
			setCurrent(newName)
		}
		cfgMu.Lock()
		found := false
		for i, n := range cfg.Order {
			if strings.EqualFold(n, oldName) {
				cfg.Order[i] = newName
				found = true
			}
		}
		if !found {
			cfg.Order = append(cfg.Order, newName)
		}
		saveSettings()
		cfgMu.Unlock()
		return nil
	})

	w.Bind("setAutoClose", func(v bool) error {
		cfgMu.Lock()
		cfg.AutoClose = v
		saveSettings()
		cfgMu.Unlock()
		return nil
	})

	firstFit := true
	w.Bind("fitWindow", func(cw, ch int, dpr float64) {
		if dpr < 0.5 || dpr > 5 {
			dpr = float64(windowDPI(hwnd)) / 96
		}
		wa := workArea()
		ww, hh := int(float64(cw)*dpr+0.5), int(float64(ch)*dpr+0.5)
		if maxH := int(wa.B-wa.T) - int(24*dpr); hh > maxH {
			hh = maxH
		}
		resize(hwnd, ww, hh)
		placeWindow(hwnd, firstFit)
		firstFit = false
	})
	// dragging: the page reports pointer movement (WebView2 runs in another process)
	var dragX, dragY int32
	w.Bind("dragStart", func() {
		var r rect
		pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		dragX, dragY = r.L, r.T
	})
	w.Bind("dragMove", func(dx, dy, dpr float64) {
		if dpr < 0.5 || dpr > 5 {
			dpr = 1
		}
		pSetWindowPos.Call(hwnd, 0, uintptr(dragX+int32(dx*dpr)), uintptr(dragY+int32(dy*dpr)), 0, 0, 0x0001|0x0004|0x0010)
	})
	w.Bind("minimize", func() { pShowWindow.Call(hwnd, 6) })
	w.Bind("setLang", func(l string) error {
		if l != "en" {
			l = "fa"
		}
		cfgMu.Lock()
		cfg.Lang = l
		saveSettings()
		cfgMu.Unlock()
		return nil
	})

	w.Bind("closeApp", func() { w.Dispatch(func() { w.Terminate() }) })

	// updates (update.go)
	jsUpdate := func(fn string, v any) {
		b, _ := json.Marshal(v)
		w.Dispatch(func() { w.Eval("window." + fn + "&&window." + fn + "(" + string(b) + ")") })
	}
	w.Bind("appVersion", func() string { return versionLabel() })
	w.Bind("checkUpdate", func() {
		go func() {
			in := checkUpdate()
			if in.Err == "" {
				cfgMu.Lock()
				cfg.UpdateCheck, cfg.Update = time.Now().UnixMilli(), &in
				saveSettings()
				cfgMu.Unlock()
			}
			jsUpdate("onUpdateManual", in)
		}()
	})
	w.Bind("doUpdate", func(url string) {
		go func() {
			if err := selfUpdate(url, func() { w.Dispatch(func() { w.Terminate() }) }); err != nil {
				jsUpdate("onUpdateFail", err.Error())
			}
		}()
	})
	cleanupOld()
	go autoCheck(func(in updateInfo) { jsUpdate("onUpdate", in) })

	fonts := "" +
		"@font-face{font-family:Vazirmatn;font-weight:400;src:url(data:font/woff2;base64," + base64.StdEncoding.EncodeToString(fontRegular) + ") format('woff2')}" +
		"@font-face{font-family:Vazirmatn;font-weight:500;src:url(data:font/woff2;base64," + base64.StdEncoding.EncodeToString(fontMedium) + ") format('woff2')}" +
		"@font-face{font-family:Vazirmatn;font-weight:700;src:url(data:font/woff2;base64," + base64.StdEncoding.EncodeToString(fontBold) + ") format('woff2')}" +
		".logo{background-image:url(data:image/png;base64," + base64.StdEncoding.EncodeToString(logoPNG) + ")}"
	w.SetHtml(strings.Replace(uiHTML, "/*FONTS*/", fonts, 1))
	w.Run()
}
