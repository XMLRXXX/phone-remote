<div align="center">
  <img src="build/icon.png" width="112" alt="PhoneRemote 图标">
  <h1>PhoneRemote 手机遥控</h1>
  <p>手机当电脑的无线键鼠：手机不装 App，扫个码就能用。</p>
  <p>Windows 原生单文件 exe，手机与电脑连同一个 Wi-Fi 即可控制。</p>
  <p>
    <a href="https://github.com/XMLRXXX/phone-remote/releases/latest"><img src="https://img.shields.io/github/v/release/XMLRXXX/phone-remote?label=release" alt="release"></a>
    <a href="https://github.com/XMLRXXX/phone-remote/releases"><img src="https://img.shields.io/github/downloads/XMLRXXX/phone-remote/total?label=downloads" alt="downloads"></a>
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6" alt="platform">
    <a href="LICENSE"><img src="https://img.shields.io/github/license/XMLRXXX/phone-remote?label=license" alt="license"></a>
    <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="Go 1.23">
    <a href="https://github.com/XMLRXXX/phone-remote/actions/workflows/ci.yml"><img src="https://github.com/XMLRXXX/phone-remote/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  </p>
  <p><a href="https://github.com/XMLRXXX/phone-remote/releases/latest/download/PhoneRemote.exe"><b>下载最新版 PhoneRemote.exe</b></a></p>
</div>

> **TinyTools 系列**：[MusicSorter 歌单整理（桌面 / 安卓）](https://github.com/XMLRXXX/music-playlist-sorter) · [FrameToolbox 本地工具箱](https://github.com/XMLRXXX/frame-toolbox) · [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote) · [旧版存档](https://github.com/XMLRXXX/tinytools-archive)

> **相关项目**：[QuantPivot 枢机](https://github.com/XMLRXXX/quant-pivot) · [工具主页](https://xmlrxxx.github.io/)

---

## 应用截图

<p align="center">
  <img src="docs/screenshot-desktop.png" width="560" alt="电脑端窗口">
  <img src="docs/screenshot.png" width="230" alt="手机端界面">
</p>
<p align="center">
  <img src="docs/screenshot-view.png" width="240" alt="看屏幕界面">
  <img src="docs/screenshot-keys.png" width="240" alt="指针模式界面">
</p>

## 核心特性

- **手机不装 App**：扫描电脑窗口里的二维码即可连接，二维码自带配对码；也可以用微信「扫一扫」。
- **三种操作模式**：指针模式移动光标（1.0×–4.0× 灵敏度可调）、手势模式上下滑滚轮 / 左右滑进退 10 秒、刷抖音模式保留四个大键。
- **看屏幕点哪打哪**：手机实时显示电脑画面，支持流畅 / 均衡 / 高清三档画质；双屏时可选择屏 1 / 屏 2。
- **底部快捷键**：上一条 / 下一条 / 退 10 秒 / 进 10 秒 / 暂停 / 最大化 / 确认 / 返回 / 音量− / 静音 / 音量＋ / 播放，按住可连发。
- **组合键与文字输入**：复制 / 粘贴 / 剪切 / 全选 / 撤销 / 切窗口 / 显示桌面 / 刷新；「文字」支持直接打字、发到剪贴板、读电脑剪贴板三种送法。
- **局域网直连**：电脑端是 Go + Win32 GDI 原生窗口，内置 HTTP 服务与手机单页；不上传云端，关掉窗口即停止服务。
- **配对与重连**：每次启动生成 6 位配对码，绑定一次记 7 天；手机页面每 3 秒自动检查连接状态。
- **换网不用重启**：电脑切换 Wi-Fi 或热点后自动刷新地址与二维码，手机连到同一新 Wi-Fi 后重新扫码即可。

## 快速开始

| 平台 | 文件 | 系统要求 |
|---|---|---|
| Windows 桌面端 | Release 附件 [`PhoneRemote.exe`](https://github.com/XMLRXXX/phone-remote/releases/latest/download/PhoneRemote.exe)（约 8.9MB，单文件） | Windows 10 / 11 64 位 |
| 手机端 | 无需安装，使用手机浏览器 / 微信扫码打开 | 与电脑连接同一 Wi-Fi |

下载时可同时下载 [`SHA256SUMS.txt`](https://github.com/XMLRXXX/phone-remote/releases/latest/download/SHA256SUMS.txt) 核对文件。

1. 下载 `PhoneRemote.exe`，右键 → **以管理员身份运行**（用于自动添加防火墙放行规则）。
2. 桌面弹出 PhoneRemote 窗口：左边二维码，右边地址和 6 位配对码。
3. 手机连接与电脑相同的 Wi-Fi，用微信「扫一扫」扫描二维码，扫完即可连接；也可以手动输入地址和 6 位配对码。

没买代码签名证书，第一次运行 Windows 可能弹「已保护你的电脑」，点「更多信息 → 仍要运行」。关掉窗口 = 停止服务；想继续使用请最小化或缩到托盘。手机只有 4G/5G 时无法连接，需要与电脑处于同一局域网。

## 使用说明

1. 电脑端启动后确认窗口右上角「运行中」为绿点，手机扫描二维码或输入地址与配对码。
2. 在手机触控板下方切换「指针 / 手势 / 刷抖音」模式；指针模式移动光标，手势模式上下滑滚动、左右滑进退 10 秒。
3. 需要点击播放器小按钮时点「看屏幕」，直接点手机画面上的位置；点「退出画面」返回。
4. 需要输入文字时点「文字」，选择直接打字、发到剪贴板或读电脑；顶栏「说明」可查看全部按键。

完整的桌面窗口说明、按场景用法、操作大全、打不开时的排查、屏幕适配、已知限制与旧版回退见 **[docs/USAGE.md](docs/USAGE.md)**。

## 技术栈

- **电脑端**：Go 1.23 + Win32 GDI 原生自绘窗口
- **手机端**：局域网 HTTP 服务 + 内嵌单页 HTML / CSS / JavaScript（无需安装 App）
- **其他**：`github.com/skip2/go-qrcode` 生成二维码；单文件 exe，约 8.9MB

## 开发与构建

自己编译、项目结构、组成与引用、发版流程整理在 [docs/DEV.md](docs/DEV.md)；界面硬指标与发版细节见 [docs/dev-notes.md](docs/dev-notes.md)。每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本与下载在 [Releases](https://github.com/XMLRXXX/phone-remote/releases)。

欢迎提 Issue 或 PR，提交前请看 [CONTRIBUTING.md](CONTRIBUTING.md)；遇到安全问题请按 [SECURITY.md](SECURITY.md) 私下反馈。

## 免责声明

- 本项目为个人开发的非官方工具，与相关系统或软件厂商无关联。
- 仅限在可信 Wi-Fi / 局域网内控制自己的设备；请妥善保管配对码与二维码，不要暴露在公网或让他人未经授权连接。
- 软件按「现状」提供，不保证在所有系统、网络或软件上可用；模拟键鼠可能触发部分软件（如微信 / QQ）的风控或账号安全验证，相关风险请自行评估。
- 因使用或无法使用本工具造成的数据丢失、账号限制、设备异常或其他损失，作者不承担责任；严禁用于未经授权的设备控制或任何违法用途。

## License

[MIT](LICENSE)