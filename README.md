# PhoneRemote 手机遥控

躺床上刷抖音用的。手机当电脑的键盘鼠标，不用起身。

Windows 单文件 exe，5.5MB。手机不装 App，浏览器打开一个地址就行。

[![release](https://img.shields.io/github/v/release/XMLRXXX/phone-remote?label=release)](https://github.com/XMLRXXX/phone-remote/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/phone-remote/total?label=downloads)](https://github.com/XMLRXXX/phone-remote/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/phone-remote/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/phone-remote?label=license)](LICENSE)

<img src="docs/screenshot.png" width="320" alt="手机端界面">

## 能干什么

- **上下滑** → 滚轮。刷抖音切视频、滚网页、看长文
- **左右滑** → `←` `→`，视频后退 / 前进 5 秒
- **轻点** → 鼠标左键单击
- **底部八个键**，按住连发：上一条 / 下一条 / 退 5 秒 / 进 5 秒 / 暂停 / 全屏 / 上一页 / 下一页
- **看屏幕** → 手机上实时显示电脑画面，点哪儿打哪儿。抖音的倍速按钮这种没有快捷键的东西，直接点
- **打字** → 右上角「打字」，手机输入法里打中文，直接落到电脑上正在输入的窗口，不用切输入法
- **指针模式下手指就是鼠标**：滑动只移光标，轻点单击、双击双击；要拖窗口先点顶部「按住」
- **剪贴板互通**：手机里的文字一键发到电脑剪贴板（电脑 Ctrl+V 直接用），也能把电脑剪贴板拉回手机
- **音量 / 播放**：底部一排音量−、静音、音量＋、播放暂停
- 灵敏度六档，记在本地；指针模式下整块区域变触控板

## 安装

1. 下载 [PhoneRemote.exe](https://github.com/XMLRXXX/phone-remote/releases/latest/download/PhoneRemote.exe)
2. 右键 → **以管理员身份运行**
3. 窗口里会打印一个地址和一个 6 位配对码
4. 手机浏览器打开那个地址，把 6 位数字填进去

配对码每次启动都不一样。绑一次记 7 天，不用每次都输。

手机要和电脑连同一个 Wi-Fi（状态栏得有 Wi-Fi 图标，只有 4G/5G 是连不上的）。

不加管理员也能跑，但防火墙会拦手机的连接，页面会一直转圈。加管理员是为了自动添加放行规则。

第一次运行 Windows 会弹「已保护你的电脑」，点「更多信息 → 仍要运行」。没买代码签名证书，被拦是正常的。

## 用法

刷抖音：鼠标先挪到抖音窗口上，手机按住 `↓ 下一条` 不放。

看小说：上下滑慢慢滚，到页底左右滑翻页。

改倍速 / 点全屏：右上角点「看屏幕」，等画面出来，直接点那个按钮。点完再点「退出画面」。

## 打不开的时候

| 现象 | 原因 |
| --- | --- |
| `ERR_CONNECTION_REFUSED` | 手机没连 Wi-Fi / 地址抄错 / exe 没在跑 |
| 页面一直转圈 | 防火墙拦了。右键「以管理员身份运行」重开 |
| 配对码输了也进不去 | 连的是访客网络，和主机不在一个网段，换主 Wi-Fi |
| 按键没反应 | 目标窗口没有焦点，先在电脑上点一下那个窗口 |
| 地址对了还是不行 | 窗口里如果列了第二个地址，换那个试 |

自检：手机浏览器访问 `http://地址:端口/ping`，显示 `ok 1.5.0` 说明网通了，问题在页面（或配对码没输）。

## 自己编译

```bash
go mod tidy
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -ldflags "-X main.version=1.5.1" -o PhoneRemote.exe .
```

没有任何第三方依赖，全部直接调 `user32.dll` / `gdi32.dll`，不需要 CGO。

注意：**不要加 `-s -w`**。剥掉符号表之后的 Go 程序（自带一段嵌入资源）很容易被国产杀软按
「代码混淆器 / HEUR:VirTool/Obfuscator」判成加壳木马，火绒实测会当场删文件。留着符号表体积大 2.6MB，
但不会被误杀。

## 几点说明

- 只支持 Windows 10/11 64 位，抓屏走 GDI，抓的是主显示器
- **微信 / QQ 控制不了**：它们有输入风控，模拟键鼠会被判定环境异常，要求"确保安全重新登录"。这是微信那边的检测，工具侧绕不过去，只建议控浏览器、播放器这类普通窗口
- **有配对码**：每次启动随机生成 6 位；同一个 Wi-Fi 下别人不知道码就控制不了你的鼠标
- 关掉黑窗口就停了，不写注册表、不装服务，删掉 exe 就是卸载

## License

[MIT](LICENSE)