// Command phoneremote 是可执行入口。
// 业务逻辑全在 internal/app，这里只把版本号递进去，
// 所以 -ldflags "-X main.version=x.y.z" 永远只作用于这一个文件。
package main

import "remotepc/internal/app"

// version 由构建时 -ldflags 注入，源码里留个兜底值方便 go run。
var version = "dev"

func main() {
	app.Run(version)
}
