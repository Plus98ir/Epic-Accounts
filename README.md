<h1 align="center">Epic Accounts</h1>

<p align="center"><a href="https://hits.sh/github.com/Plus98ir/Epic-Accounts/"><img src="https://hits.sh/github.com/Plus98ir/Epic-Accounts.svg?style=for-the-badge&label=views&color=2563eb" alt="Views"></a> <a href="https://corenetbase.com/#support"><img src="https://img.shields.io/badge/support-buy%20me%20a%20coffee-e11d2a?style=for-the-badge&logo=buymeacoffee&logoColor=white" alt="Support"></a> <a href="https://corenetbase.com/Epic-Accounts/"><img src="https://img.shields.io/badge/website-corenetbase.com-9d5cff?style=for-the-badge" alt="Website"></a> <a href="https://github.com/Plus98ir/Epic-Accounts/releases/latest"><img src="https://img.shields.io/github/v/release/Plus98ir/Epic-Accounts?style=for-the-badge&label=release&color=5b8cff" alt="Release"></a></p>

<div align="center">

[<img src="https://flagcdn.com/w40/us.png" width="20" alt=""> &nbsp;**English**](README.md) &nbsp;&nbsp;|&nbsp;&nbsp; [<img src="https://flagcdn.com/w40/ir.png" width="20" alt=""> &nbsp;**فارسی**](README.fa.md)

</div>

<details>
<summary><b>☕ Support · حمایت</b> — USDT (TRC20) / TRX</summary>
<br>
<p align="center"><img src="https://raw.githubusercontent.com/Plus98ir/.github/main/tron-qr.png" width="200" alt="TRON address QR"></p>

```
TA53aFyGNfSAcrCaJi9QmA9x5W47nPJcf7
```

> [!WARNING]
> **TRON network only.** Sending from ERC20 / BEP20 will lose the funds.<br>
> **فقط شبکه‌ی TRON.** ارسال از ERC20 یا BEP20 پول را از بین می‌برد.

</details>

<div align="center">

Several Epic Games accounts on one Windows user. Click a card and the Epic launcher opens already signed in with that account.

<img src="Epic-Accounts.png" alt="Epic Accounts" width="860">

</div>

## Download

- **Windows:** [`Epic-Accounts.exe`](https://corenetbase.com/Epic-Accounts/dl/Epic-Accounts.exe). It's one file with nothing to install. It needs the WebView2 Runtime, which Windows 10/11 already has.
- **Website:** https://corenetbase.com/Epic-Accounts/

> Windows may show "Windows protected your PC" because the exe isn't signed. Press **More info → Run anyway**.

## What it does

- **One click per account:** click a card (or press `1`–`9`). The app closes Epic, puts that account's login in place and opens Epic again, signed in.
- **Sign in once:** add an account, sign in to Epic once and tick "Remember me". The login is saved and comes back with one click.
- **Fortnite graphics per account:** each account keeps its own Fortnite graphics settings.
- **Your password never touches the app.** You sign in inside Epic itself. The saved login stays on your PC, encrypted by Windows (DPAPI), and only works on the same Windows user.
- Works with the new (2026) and the old Epic launcher. Rename and delete cards, close the window after Epic opens, drag it from anywhere, FA / EN.
- **Updates itself:** click the version at the bottom of the window to check. One click downloads and installs the new version.

## Good to know

- **Don't press "Sign out" inside Epic.** It cancels the saved login. Just switch from the app.
- **Close Fortnite before you switch.** The app refuses while the game is running.
- Saved logins live in the `Accounts` folder next to the exe. They can't be moved to another PC or Windows user; sign in once there instead.
- **"Too many attempts" / "limit" when signing in** comes from Epic, not from this app: Epic briefly blocks sign-ins after many tries from one IP (common on shared VPN servers). Wait about an hour or change the VPN server.

## Build

```
powershell -File build.ps1
```

Go 1.24+ and Windows (WebView2 via [go-webview2](https://github.com/jchv/go-webview2)). The output is `dist\Epic-Accounts-v<version>-build<N>.exe`. The website is [`site/`](site/), published by GitHub Pages with the latest release under `dl/`.

---

Unofficial. Not affiliated with, endorsed or sponsored by Epic Games, Inc. "Epic Games", "Epic Games Launcher" and "Fortnite" are trademarks of Epic Games, Inc. Icons in the site from [Iconoir](https://iconoir.com) (MIT).
