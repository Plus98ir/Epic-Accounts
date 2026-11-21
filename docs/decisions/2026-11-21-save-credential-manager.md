# Save Epic's Credential Manager entries per account
**Status:** active
**Why:** every card opened the same Epic account (Sadeq, 2026-11-21). Epic v2 reads the refresh token from Windows Credential Manager
(`credentials.com.epicgames.eglv2.prod`) and re-issues the access token for THAT account at start, so swapping only the auth folder did nothing.
**What:** save/restore those entries DPAPI-encrypted in `<name>.eglv2\keychain\`; old saves without them count as "needs sign-in";
a live login whose account id already belongs to another card is saved into that card instead.
**Alternatives:** separate Windows users (dropped 2026-10-06).
