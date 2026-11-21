# Epic Accounts — design

Go + WebView2 (jchv/go-webview2), single exe, data in `Accounts\<MachineGuid>\` next to the exe.

## What one saved account is (Epic launcher v2)
- `<name>.eglv2\` = copy of `%LOCALAPPDATA%\com.epicgames.eglv2\auth\*` (access-token-prod.dpapi, auth.json)
- `<name>.eglv2\keychain\creds.dpapi` = DPAPI-encrypted copy of the Credential Manager entries
  `credentials.com.epicgames.eglv2.prod` (refresh token — the real login) and `eos-sdk:prod-fn:0` (Fortnite EOS cache)
- `<name>.eglv2\keychain\account.txt` = Epic account id (from the refresh token), used to refuse saving one Epic account under two cards
- `<name>.ini` old launcher login, `<name>.fortnite-gfx.cfg` Fortnite graphics
A login counts as saved only with both the token file and the keychain file (`accountSaved`).
