# Epic Accounts — CLAUDE.md

## What it is
Windows launcher that switches between several Epic Games accounts on ONE Windows user, one click per account
(Go + WebView2, frameless dark UI, FA/EN). Also keeps separate Fortnite graphics settings per account.

## Paths
- App (what Sadeq runs): `K:\Desktop Mohem\PSTools\Epic\Bat\Epic Accounts.exe`
- Saved logins: `Accounts\<MachineGuid>\` next to the exe (one folder per Windows install), `current.txt` = active account,
  `Accounts\settings.json` = language, auto-close, card order. NEVER commit `Accounts\` (login tokens).
- Source + these files: `H:\Cloude\Epic-Accounts\`
- WebView2 data: `%LOCALAPPDATA%\EpicAccountSwitcher`

## How switching works
1. Refuse if Fortnite is running (its settings file would be overwritten).
2. Close the Epic launcher (graceful, then `taskkill /f /t`).
3. Save the active account: new launcher (v2) `%LOCALAPPDATA%\com.epicgames.eglv2\auth\*` → `<name>.eglv2\` AND its Credential Manager
   entries (`credentials.com.epicgames.eglv2.prod`, `eos-sdk:prod-fn:0`) DPAPI-encrypted → `<name>.eglv2\keychain\`;
   old launcher `...\EpicGamesLauncher\Saved\Config\WindowsEditor|Windows\GameUserSettings.ini` → `<name>.ini`;
   Fortnite `%LOCALAPPDATA%\FortniteGame\Saved\Config\WindowsClient\GameUserSettings.ini` → `<name>.fortnite-gfx.cfg`.
4. Restore the chosen account's files (no saved login → auth emptied → Epic asks to sign in once), write `current.txt`, start Epic.

## Code map
- `main.go` everything Go: paths, Epic lookup (`findEpicExe`: v2 `%LOCALAPPDATA%\Epic Games\Launcher`, old Program Files, registry), v2 login (`isV2`, `v2Slot`, `copyDirFiles`), switching (`switchTo`, `saveCurrent`), Fortnite gfx, frameless window (`frameless`, `fitWindow`, `dragStart/dragMove`), JS bindings.
- `creds.go` Credential Manager save/restore (`saveV2Login`, `restoreCreds`), DPAPI, token claims (`tokenInfo`, `credAccountID`), one-account-two-cards guard (`accountOwner`).
- `update.go` update check (site `dl/windows.json` first, GitHub API fallback, compares BUILD numbers) + self-update (exe swap, `.old` cleanup), auto check every 12 h cached in settings.json.
- `ui.html` the whole UI (strings in `L.fa` / `L.en`), fonts + logo (`logo.png`) injected at `/*FONTS*/`; version chip bottom right = update button.
- `site/` the public page corenetbase.com/Epic-Accounts/ (GitHub Pages via `.github/workflows/pages.yml`, adds the latest release exe + `windows.json` under `dl/`). `docs/` is internal, never published.
- `rsrc_windows_amd64.syso` icon + manifest (icon group id 2): `~/go/bin/rsrc -manifest app.manifest -ico app.ico -arch amd64 -o rsrc_windows_amd64.syso`.
- Icon: Sadeq's art WITHOUT the Epic Games logo (public). His original with the Epic logo is only in `private/epic-logo-icon/` — never in git/site (trademark).

## Build + release
Windows: `powershell -File build.ps1` → `dist\Epic-Accounts-v<ver>-build<N>.exe` + `dist\Epic-Accounts.exe` (N = commit count, ver = 1.<N/10>; commit FIRST).
Release: `gh release create v<ver>-build<N> dist/Epic-Accounts-v…exe dist/Epic-Accounts.exe --title "v<ver> build <N>" --notes …` → pages.yml publishes it to the site; installed apps see it in their update check. Also copy the exe to Sadeq's `K:\` folder (both names).
Repo: github.com/Plus98ir/Epic-Accounts (public, branch main). Cover `Epic-Accounts.png`, README.md + README.fa.md. Linux sandbox:
```
export GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod GOTOOLCHAIN=local
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o "Epic Accounts.exe" .
```
golang.org/x/sys comes from its GitHub mirror via `replace` in go.mod (golang.org is blocked).

## Gotchas
- Epic v2 (Nov 2026) logs in through the browser and keeps the login DPAPI-encrypted in `com.epicgames.eglv2\auth` — tied to the Windows user, so it only works on the same Windows user it was saved on. `auth.json` holds the display name shown on the cards.
- The REAL v2 login is the refresh token in Windows Credential Manager, not the auth folder (bug 2026-11-21: every card opened the same account). See `memory/epic-v2-login.md`.
- Never "Sign out" inside Epic: it revokes the saved login.
- Bound functions run on the UI thread — slow work in a goroutine, answer via `w.Eval("window.onX(...)")`.
- Never name a JS function like a Go binding (it overwrites `window.<name>`).
- Clicks on re-rendered elements still bubble to the grid handler (Cancel bug, 2026-11-19): check `grid.contains(e.target)`.
- The source was lost twice (temp sandbox); ui.html was recovered from inside the exe. Keep this folder up to date.

## Working rules
- Script/CLI output in English; UI bilingual FA + EN, dark, modern.
- Build smart instead of asking how; ask only before destructive actions.
- No README unless asked.
- Get it right the first time — he is short on time and tokens.
