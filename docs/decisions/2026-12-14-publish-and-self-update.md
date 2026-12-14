# Publish on corenetbase.com + self-update
**Status:** active

**Decision:** public repo Plus98ir/Epic-Accounts, releases built locally (`build.ps1`, build = commit count, version 1.<build/10>), page `site/` on GitHub Pages with the exe mirrored under `dl/` (GitHub downloads are blocked in Iran). The app checks `dl/windows.json` (then the GitHub API) and updates itself.
**Why:** Sadeq asked (2026-12-14) to put it on the site like the other projects and to add an update check; a friend already uses it.
**Alternatives:** CI build on GitHub Actions (not needed: Go builds here in seconds; same as SSH-Servers).
**Who asked:** Sadeq.
