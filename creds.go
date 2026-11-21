//go:build windows

// The new Epic launcher (v2) keeps the real login (refresh token) in Windows Credential Manager,
// not only in its auth folder. Each account therefore saves these entries too, DPAPI-encrypted,
// in <name>.eglv2\keychain\ (a sub folder, so copyDirFiles never copies it into Epic's auth folder).
package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// epicCredTargets: the launcher's login and Fortnite's own EOS login cache.
var epicCredTargets = []string{
	"credentials.com.epicgames.eglv2.prod",
	"eos-sdk:prod-fn:0",
}

const mainCredTarget = "credentials.com.epicgames.eglv2.prod"

var (
	advapi32      = syscall.NewLazyDLL("advapi32.dll")
	pCredReadW    = advapi32.NewProc("CredReadW")
	pCredWriteW   = advapi32.NewProc("CredWriteW")
	pCredDeleteW  = advapi32.NewProc("CredDeleteW")
	pCredFree     = advapi32.NewProc("CredFree")
	crypt32       = syscall.NewLazyDLL("crypt32.dll")
	pProtect      = crypt32.NewProc("CryptProtectData")
	pUnprotect    = crypt32.NewProc("CryptUnprotectData")
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
	pLocalFree    = kernel32.NewProc("LocalFree")
	credTypeGener = uint32(1) // CRED_TYPE_GENERIC
)

type credentialW struct {
	Flags          uint32
	Type           uint32
	TargetName     *uint16
	Comment        *uint16
	LastWritten    [2]uint32
	BlobSize       uint32
	Blob           *byte
	Persist        uint32
	AttributeCount uint32
	Attributes     uintptr
	TargetAlias    *uint16
	UserName       *uint16
}

type savedCred struct {
	Target  string `json:"target"`
	User    string `json:"user"`
	Comment string `json:"comment"`
	Persist uint32 `json:"persist"`
	Blob    string `json:"blob"` // base64
}

func u16str(p *uint16) string {
	if p == nil {
		return ""
	}
	var s []uint16
	for ptr := unsafe.Pointer(p); ; ptr = unsafe.Add(ptr, 2) {
		c := *(*uint16)(ptr)
		if c == 0 {
			break
		}
		s = append(s, c)
	}
	return syscall.UTF16ToString(s)
}

func credRead(target string) (savedCred, bool) {
	var p *credentialW
	r, _, _ := pCredReadW.Call(uintptr(unsafe.Pointer(u16(target))), uintptr(credTypeGener), 0, uintptr(unsafe.Pointer(&p)))
	if r == 0 || p == nil {
		return savedCred{}, false
	}
	defer pCredFree.Call(uintptr(unsafe.Pointer(p)))
	blob := make([]byte, p.BlobSize)
	if p.BlobSize > 0 {
		copy(blob, unsafe.Slice(p.Blob, p.BlobSize))
	}
	return savedCred{
		Target:  target,
		User:    u16str(p.UserName),
		Comment: u16str(p.Comment),
		Persist: p.Persist,
		Blob:    base64.StdEncoding.EncodeToString(blob),
	}, true
}

func credWrite(c savedCred) bool {
	blob, err := base64.StdEncoding.DecodeString(c.Blob)
	if err != nil {
		return false
	}
	cw := credentialW{Type: credTypeGener, TargetName: u16(c.Target), BlobSize: uint32(len(blob)), Persist: c.Persist}
	if cw.Persist == 0 {
		cw.Persist = 2 // CRED_PERSIST_LOCAL_MACHINE
	}
	if len(blob) > 0 {
		cw.Blob = &blob[0]
	}
	if c.User != "" {
		cw.UserName = u16(c.User)
	}
	if c.Comment != "" {
		cw.Comment = u16(c.Comment)
	}
	r, _, _ := pCredWriteW.Call(uintptr(unsafe.Pointer(&cw)), 0)
	return r != 0
}

func credDelete(target string) {
	pCredDeleteW.Call(uintptr(unsafe.Pointer(u16(target))), uintptr(credTypeGener), 0)
}

type dataBlob struct {
	n uint32
	p *byte
}

func dpapi(data []byte, protect bool) ([]byte, bool) {
	if len(data) == 0 {
		return nil, false
	}
	in := dataBlob{uint32(len(data)), &data[0]}
	var out dataBlob
	proc := pUnprotect
	if protect {
		proc = pProtect
	}
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 0x1, uintptr(unsafe.Pointer(&out))) // CRYPTPROTECT_UI_FORBIDDEN
	if r == 0 || out.p == nil {
		return nil, false
	}
	defer pLocalFree.Call(uintptr(unsafe.Pointer(out.p)))
	return append([]byte(nil), unsafe.Slice(out.p, out.n)...), true
}

func keychainDir(slot string) string  { return filepath.Join(slot, "keychain") }
func keychainFile(slot string) string { return filepath.Join(keychainDir(slot), "creds.dpapi") }

// hasKeychain: this saved login also has the Credential Manager part (logins saved before
// 2026-11-21 don't, and restoring them only brings back whichever account Windows still holds).
func hasKeychain(slot string) bool { return exists(keychainFile(slot)) }

func readSlotCreds(slot string) []savedCred {
	enc, err := os.ReadFile(keychainFile(slot))
	if err != nil {
		return nil
	}
	b, ok := dpapi(enc, false)
	if !ok {
		return nil
	}
	var cs []savedCred
	json.Unmarshal(b, &cs)
	return cs
}

// liveCreds reads Epic's current Credential Manager entries; ok=false when Epic holds no login.
func liveCreds() ([]savedCred, bool) {
	var cs []savedCred
	main := false
	for _, t := range epicCredTargets {
		if c, ok := credRead(t); ok {
			cs = append(cs, c)
			if t == mainCredTarget {
				main = true
			}
		}
	}
	return cs, main
}

func saveSlotCreds(slot string, cs []savedCred) error {
	b, _ := json.Marshal(cs)
	enc, ok := dpapi(b, true)
	if !ok {
		return syscall.EINVAL
	}
	os.MkdirAll(keychainDir(slot), 0o755)
	tmp := keychainFile(slot) + ".tmp"
	if err := os.WriteFile(tmp, enc, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, keychainFile(slot))
}

// restoreCreds puts a saved account's entries back; targets it has no copy of are removed,
// so Epic asks to sign in instead of silently opening another account.
func restoreCreds(slot string) {
	have := map[string]savedCred{}
	for _, c := range readSlotCreds(slot) {
		have[c.Target] = c
	}
	for _, t := range epicCredTargets {
		if c, ok := have[t]; ok && credWrite(c) {
			continue
		}
		credDelete(t)
	}
}

func clearCreds() {
	for _, t := range epicCredTargets {
		credDelete(t)
	}
}

// jwtClaims decodes the middle part of an Epic token ("eg1~header.payload.sig").
func jwtClaims(tok string) (sub, dn string) {
	tok = strings.TrimPrefix(tok, "eg1~")
	parts := strings.Split(tok, ".")
	if len(parts) < 2 {
		return "", ""
	}
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return "", ""
	}
	var c struct {
		Sub string `json:"sub"`
		Dn  string `json:"dn"`
	}
	json.Unmarshal(b, &c)
	return c.Sub, c.Dn
}

// credAccountID: the Epic account id inside the launcher's refresh token.
func credAccountID(cs []savedCred) string {
	for _, c := range cs {
		if c.Target != mainCredTarget {
			continue
		}
		raw, _ := base64.StdEncoding.DecodeString(c.Blob)
		s := string(raw)
		if len(raw) >= 2 && raw[1] == 0 { // UTF-16 JSON
			u := make([]uint16, len(raw)/2)
			for i := range u {
				u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
			}
			s = syscall.UTF16ToString(u)
		}
		var j struct {
			RefreshToken string `json:"refresh_token"`
		}
		json.Unmarshal([]byte(s), &j)
		sub, _ := jwtClaims(j.RefreshToken)
		return sub
	}
	return ""
}

// tokenInfo reads account id + Epic name from the launcher's saved access token.
func tokenInfo(dir string) (sub, dn string) {
	m, _ := filepath.Glob(filepath.Join(dir, "access-token-*.dpapi"))
	if len(m) == 0 {
		return "", ""
	}
	enc, err := os.ReadFile(m[0])
	if err != nil {
		return "", ""
	}
	b, ok := dpapi(enc, false)
	if !ok {
		return "", ""
	}
	var t struct {
		AccessToken string `json:"access_token"`
		AccountID   string `json:"account_id"`
	}
	json.Unmarshal(b, &t)
	sub, dn = jwtClaims(t.AccessToken)
	if t.AccountID != "" {
		sub = t.AccountID
	}
	return sub, dn
}

func slotAccountID(slot string) string {
	b, _ := os.ReadFile(filepath.Join(keychainDir(slot), "account.txt"))
	return strings.TrimSpace(string(b))
}

// accountOwner: the other saved account that already holds this Epic account id.
func accountOwner(id, except string) string {
	if id == "" {
		return ""
	}
	for _, n := range savedAccounts() {
		if strings.EqualFold(n, except) {
			continue
		}
		if slotAccountID(v2Slot(n)) == id {
			return n
		}
	}
	return ""
}

// saveV2Login copies Epic's live login (auth folder + Credential Manager) into slot.
// It refuses when the live login is really another saved account (cards would get mixed up).
func saveV2Login(slot, name string) {
	if !hasToken(v2AuthDir()) {
		return
	}
	cs, ok := liveCreds()
	if !ok {
		return // signed out: keep the old save
	}
	id := credAccountID(cs)
	if id == "" {
		id, _ = tokenInfo(v2AuthDir())
	}
	if owner := accountOwner(id, name); name != "" && owner != "" {
		slot = v2Slot(owner) // Epic is really logged into that account: refresh its save instead
	}
	if err := copyDirFiles(v2AuthDir(), slot); err != nil {
		return
	}
	if saveSlotCreds(slot, cs) == nil {
		os.WriteFile(filepath.Join(keychainDir(slot), "account.txt"), []byte(id), 0o644)
	}
}
