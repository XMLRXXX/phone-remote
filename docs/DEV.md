# PhoneRemote 开发与构建

写给要改代码、自己编译或发版的人；普通使用看仓库根目录的 [README](../README.md)。界面硬指标、发版流程与 SHA256SUMS 说明另见 [dev-notes.md](dev-notes.md)。

## 自己编译

Windows 上双击 `build.bat` 就出包，版本号从 `VERSION` 读。手动敲是这两步：

```bash
goversioninfo -64 -o cmd/phoneremote/rsrc_windows_amd64.syso \
  -icon build/icon.ico -manifest build/app.manifest build/versioninfo.json

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=$(cat VERSION)" \
  -o PhoneRemote.exe ./cmd/phoneremote
```

`rsrc_windows_amd64.syso` 必须和 `main.go` 同目录（也就是 `cmd/phoneremote/`）——Go 只会自动链接
包目录下的 `.syso`，放到仓库根目录不会生效，exe 会没有图标和版本信息。

- 依赖只有 `github.com/skip2/go-qrcode`（二维码，纯 Go 生成位图），其余用 Go 标准库和 Windows 系统调用。
- `-H=windowsgui` 必须加，不然会多一个控制台黑窗；`-manifest build/app.manifest` 也必须加，
  里面声明了 per-monitor DPI，不加的话 125%/150% 缩放下窗口只有一半宽、右边全裁掉。
- `build/icon.ico` 的图标组 ID 是 **1**（窗口类 `LoadImage` 和托盘取图标都按 1 取），换图标别改 ID。

注意：**不要加 `-s -w`**。剥掉符号表之后的 Go 程序（自带一段嵌入资源）很容易被国产杀软按
「代码混淆器 / HEUR:VirTool/Obfuscator」判成加壳木马，火绒实测会当场删文件。留着符号表体积大 2.6MB，
但不会被误杀。

## 目录结构

```
cmd/phoneremote/
  main.go        可执行入口，十几行，只做 app.Run(version)
  rsrc_*.syso    图标 / 清单 / 版本资源，必须和 main 包同目录
internal/app/
  main.go        Run()、HTTP 服务、配对、各接口（/shot /clip /api /ping /pair /bench）
  state.go       运行状态、日志文件、数据目录
  qr.go          二维码生成
  ui_native.go   窗口创建、消息循环、点击命中判定、外观切换
  theme.go       浅/深色 token 与主题解析（与 MusicSorter 2.7 同源）
  theme_native.go 读取/保存 theme.txt、DWM 标题栏同步
  ui_paint.go    双缓冲绘制：二维码、地址、配对码、连接状态、运行日志
  w32.go         user32/gdi32 的 DLL 与常量表
  win_util.go    目录、单实例、日志
  screen_*.go    抓屏、缩放（面积平均）、JPEG 编码
  input_*.go     模拟键鼠（SendInput）
  tray_*.go      托盘图标与右键菜单
  console_*.go   控制台隐藏
  firewall_*.go  首次运行加防火墙规则
  web/page.html  手机端整页，编译时内嵌，改完必须重新 go build
build/           app.manifest、icon.ico、versioninfo.json（goversioninfo 的输入）
docs/            截图、开发笔记、界面规范
```

根目录只放项目元数据，代码全在 `cmd/` 和 `internal/` 下。这么排是因为 Go 的 `main` 包必须平铺在
一个目录里，直接用根目录当包会摊出二十个 `.go` 文件。

`internal/` 是 Go 的硬约束：这个目录及其子包只能被本模块内的代码 import，外人拿不到，等于天然的封装。

带 `_windows.go` / `_other.go` 后缀的是同名成对文件：前者只在 Windows 编、后者在别的平台编出空实现，
好让 `go vet` 在 Linux 上也能跑。这是 Go 的惯例，不是冗余。

`rsrc_*.syso` 只能放在 `cmd/phoneremote/` 里。放别处不报错，但 exe 会没有图标、没有版本信息、
也没有 per-monitor DPI 声明——125%/150% 缩放下窗口只有一半宽。这个问题排查起来很费时间，记住就行。

1.7.0 的 WebView2 旧实现已挪到存档库，不在本仓库。

## 开发与发版

只做维护时才需要看：界面硬指标（触控 44px、对比度、状态不只靠颜色）、发版流程与版本号规则、SHA256SUMS 的用法，都整理在 [docs/dev-notes.md](docs/dev-notes.md)。

## 组成与引用

- **自身实现**：原生 Win32 电脑端窗口、托盘与菜单、手机端内嵌网页（`internal/app/web/page.html`，编译时内嵌）、鼠标键盘模拟、屏幕抓取、配对码与防火墙规则。
- **引用的同系列代码**：无。不引用 FrameGrab / FrameToolbox / ChatClean 的代码，同系列仅 README 互链。
- **历史实现**：1.7.0 及更早的 WebView2 旧实现已移到 XMLRXXX 存档库，不在本仓库；1.8.0 起电脑端为纯原生 Win32 自绘。
- **第三方组件**：`github.com/skip2/go-qrcode`（MIT，纯 Go 生成二维码位图）；其余为 Go 标准库与 Windows 系统 API。

