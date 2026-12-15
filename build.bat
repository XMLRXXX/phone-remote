@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"

rem syso 必须和 main 包同目录，所以放 cmd\phoneremote\；放别处不报错但图标和清单会丢
rem 版本号从 VERSION 读，保证页面 chip、exe 属性、git tag 三处一致
set /p VER=<VERSION

echo [1/3] 生成资源与版本信息
goversioninfo -64 -o cmd\phoneremote\rsrc_windows_amd64.syso -icon build\icon.ico -manifest build\app.manifest build\versioninfo.json
if errorlevel 1 goto :fail

echo [2/3] 编译 %VER%
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-H=windowsgui -X main.version=%VER%" -o PhoneRemote.exe .\cmd\phoneremote
if errorlevel 1 goto :fail

echo [3/3] 完成
echo   PhoneRemote.exe  %VER%
exit /b 0

:fail
echo 构建失败
exit /b 1
