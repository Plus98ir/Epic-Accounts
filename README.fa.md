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

<div dir="rtl">

<div align="center">

چند اکانت Epic Games روی یک یوزر ویندوز. روی کارت اکانت کلیک کن تا لانچر Epic با همان اکانت وارد‌شده باز شود.

<img src="Epic-Accounts.png" alt="Epic Accounts" width="860">

</div>

## دانلود

- **ویندوز:** [`Epic-Accounts.exe`](https://corenetbase.com/Epic-Accounts/dl/Epic-Accounts.exe). فقط یک فایل است و نصب لازم ندارد. به WebView2 Runtime نیاز دارد که ویندوز ۱۰ و ۱۱ خودشان دارند.
- **سایت:** https://corenetbase.com/Epic-Accounts/

> ممکن است ویندوز پیغام «Windows protected your PC» بدهد، چون فایل امضای دیجیتال ندارد. **More info** و بعد **Run anyway** را بزن.

## چه کار می‌کند

- **هر اکانت یک کلیک:** روی کارت کلیک کن (یا `۱` تا `۹` را بزن). برنامه Epic را می‌بندد، لاگین همان اکانت را سر جایش می‌گذارد و Epic را وارد‌شده باز می‌کند.
- **فقط یک بار لاگین:** اکانت را اضافه کن، یک بار در Epic وارد شو و تیک «Remember me» را بزن. لاگین ذخیره می‌شود و با یک کلیک برمی‌گردد.
- **گرافیک Fortnite جدا برای هر اکانت:** هر اکانت تنظیمات گرافیک Fortnite خودش را نگه می‌دارد.
- **رمزت هیچ‌وقت به برنامه نمی‌رسد.** ورود داخل خود Epic انجام می‌شود. لاگین ذخیره‌شده روی کامپیوتر خودت می‌ماند، با رمزنگاری ویندوز (DPAPI)، و فقط روی همان یوزر ویندوز کار می‌کند.
- با لانچر جدید (۲۰۲۶) و قدیمی Epic کار می‌کند. تغییر اسم و حذف کارت، بستن پنجره بعد از باز شدن Epic، جابه‌جا کردن پنجره از هر جایش، فارسی و انگلیسی.
- **آپدیت خودکار:** روی شماره‌ی نسخه پایین پنجره بزن تا بررسی شود. با یک کلیک نسخه‌ی جدید دانلود و نصب می‌شود.

## چند نکته

- **داخل Epic دکمه‌ی «Sign out» را نزن.** لاگین ذخیره‌شده را باطل می‌کند. فقط از خود برنامه عوض کن.
- **قبل از عوض کردن، Fortnite را ببند.** تا بازی باز است برنامه اکانت را عوض نمی‌کند.
- لاگین‌ها در پوشه‌ی `Accounts` کنار exe ذخیره می‌شوند و به کامپیوتر یا یوزر ویندوز دیگری منتقل نمی‌شوند؛ آنجا یک بار وارد شو.
- **پیغام «too many attempts» یا «limit» موقع ورود** از خود Epic است، نه از این برنامه: Epic بعد از چند بار تلاش از یک IP ورود را مدتی می‌بندد (روی VPNهای مشترک زیاد پیش می‌آید). حدود یک ساعت صبر کن یا سرور VPN را عوض کن.

## ساخت

```
powershell -File build.ps1
```

Go 1.24 به بالا و ویندوز (WebView2 با [go-webview2](https://github.com/jchv/go-webview2)). خروجی: `dist\Epic-Accounts-v<version>-build<N>.exe`. سایت در پوشه‌ی [`site/`](site/) است و GitHub Pages آن را همراه آخرین نسخه در `dl/` منتشر می‌کند.

---

غیررسمی. این برنامه هیچ ارتباطی با Epic Games, Inc. ندارد و از طرف آن تأیید یا حمایت نشده است. «Epic Games»، «Epic Games Launcher» و «Fortnite» علامت‌های تجاری Epic Games, Inc. هستند.

</div>
