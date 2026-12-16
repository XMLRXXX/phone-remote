# 安全说明

本仓库是 TinyTools 系列的本地 Windows 工具：文件只在本机处理，不上传、不联网。

## 报告安全问题

如果发现可能导致本机文件被越权读写、命令注入、隐私泄露或发布包被替换的问题，请不要开公开 Issue。

请通过 GitHub 仓库页的 **Security → Report a vulnerability** 私下提交，写清影响版本、复现方式和修复建议。如果该入口不可用，先开一个不含利用细节的 Issue，标题写「安全联系」，我看到后会单独联系。

## 普通问题

界面报错、杀软误报、处理结果不对等不属于安全漏洞，请按 Issue 模板反馈；记得附上版本号和 `%LOCALAPPDATA%\TinyTools\<程序名>\run.log` 里相关的几行（先打码文件路径等隐私）。

## 发布包

发布包只从本仓库的 GitHub Releases 下载。第三方组件及其许可证见仓库内的 README / THIRDPARTY.md。