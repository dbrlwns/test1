# exGo.exe를 만든다. 윈도우의 PowerShell에서 실행: powershell -ExecutionPolicy Bypass -File desktop\build.ps1
$ErrorActionPreference = "Stop"
Set-Location "$PSScriptRoot\.."
$env:CGO_ENABLED = "0" # C 컴파일러가 없어도 된다. 기록을 넣을 때는 SQLite 때문에 필요해진다
go build -tags production -trimpath -ldflags "-s -w -H windowsgui" -o desktop\build\exGo.exe .\desktop
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "만들었어요: desktop\build\exGo.exe"
