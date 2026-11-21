# Epic v2 login (checked 2026-11-21)
- Real login = refresh token in Credential Manager, generic target `credentials.com.epicgames.eglv2.prod`
  (blob = UTF-16 JSON {refresh_token "eg1~<JWT>", via_system_browser, written_at_ms, issued_at_ms}, persist 3).
- Fortnite EOS cache: `eos-sdk:prod-fn:0` (UTF-8 JSON {accessToken}, persist 2).
- `auth\access-token-prod.dpapi` = DPAPI(JSON {access_token, account_id, expires_*}); JWT claims `sub` = account id, `dn` = Epic name.
- `auth\auth.json` account_info is a CACHE — can show the wrong name; trust the token's `dn`.
- At start the launcher: reads refresh token from keychain → uses cached access token → writes the keychain again.
- Logs: `%LOCALAPPDATA%\com.epicgames.eglv2\logs\*.log`, grep `session_restore` → `account_id=`.
- Sign-in goes through the system browser: if the browser is already signed in to epicgames.com as another account it may log that one in.
- Inspect: `cmdkey /list`; DPAPI decrypt with PowerShell `[Security.Cryptography.ProtectedData]::Unprotect(..,'CurrentUser')`.
