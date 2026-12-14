# Builds dist\Epic-Accounts-v<ver>-build<N>.exe + dist\Epic-Accounts.exe
# build N = commit count, version = 1.<N/10> (goes up by itself every 10 builds).
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$b = [int](git rev-list --count HEAD)
$v = "1.$([math]::Floor($b / 10))"
New-Item -ItemType Directory -Force dist | Out-Null
$out = "dist\Epic-Accounts-v$v-build$b.exe"
go build -trimpath -ldflags "-H windowsgui -s -w -X main.appVersion=$v -X main.appBuild=$b" -o $out .
if ($LASTEXITCODE -ne 0) { exit 1 }
Copy-Item $out dist\Epic-Accounts.exe -Force
Write-Output "built $out (v$v build $b)"
