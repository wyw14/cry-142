基于 Go 实现的 OnAirMux 直播播出联控项目，一款连接信号接入、编解码、主备切换和播出保护的本地 HTTP 服务。

运行 `go run ./cmd/onairmux -addr 127.0.0.1:21242 -data ./runtime-data` 后访问 `/operations.html`、`/equipment.html`、`/interlocks.html` 和 `/incidents.html`。

服务将事件日志持久化到 `-data` 指定目录，所有运行依赖均已纳入 vendor，可使用 `go build -mod=vendor ./...` 离线构建。
