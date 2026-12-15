@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"

rem 版本号从 VERSION 读，保证页面 chip、exe 属性、git tag 三处一致
set /p VER=<VERSION

echo [1/3] 生成资源与版本信息
goversioninfo -64 -o rsrc_windows_amd64.syso -icon build\icon.ico -manifest build\app.manifest build\versioninfo.json
if errorlevel 1 goto :fail

echo [2/3] 编译 1.8.7
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-H=windowsgui -X main.version=%VER%" -o PhoneRemote.exe .
if errorlevel 1 goto :fail

echo [3/3] 完成
echo   PhoneRemote.exe  %VER%
exit /b 0

:fail
echo 构建失败
exit /b 1
