# Webhook 与 SPI 回调

将收到的 `*http.Request` 直接交给 SDK。Webhook 验签使用原始字节，包括空格与换行。若中间件提前读取请求体，需要用原始字节恢复 `r.Body`。回调体和 SPI 的 `param_json` 大小上限为 2 MiB。

## 批量接收 Webhook 消息

1. 调用 `messages, err := client.Webhook.Parse(r)`。SDK 读取 `App-Id` 和 `Event-Sign`，完成验签后将单条或批量消息统一返回为 `[]webhook.Message`。
2. 先检查 `err`。可通过 `errors.Is` 匹配 `webhook.ErrSignature` 或 `webhook.ErrMessage`，分别定位验签和消息格式问题。
3. 遍历消息，使用 `msg.IsVerification()` 识别平台验证请求。业务消息根据 `Event`、`Tag` 或 `ServiceLabel` 选择数据结构，再用 `json.Unmarshal(msg.Data, &event)` 解码。
4. 应用负责按平台约定应答。对于有消息 ID 的通知，可结合应用标识和 `MessageID` 去重，避免重复投递导致业务重复执行。

运行 `go run ./examples/webhook` 可查看预签名的模拟请求如何通过验签并解析出订单号。[示例源码](../examples/webhook/main.go) · [消息类型](../webhook/webhook.go)

## 响应 SPI 请求

根据[接口索引](api.md#spi)选择验签方法。例如 `client.SPI.TopupQuery(r)` 读取查询参数中的 `param_json` 或请求体，验签后返回 `*spi.TopupQueryParams`。通过 `errors.Is` 匹配 `spi.ErrSignature` 和 `spi.ErrParams`。

业务处理成功后，使用 `spi.Response[spi.TopupQueryResult]` 封装结果，`Code` 为 `0` 表示成功，`Data` 指向实际业务结果。由 HTTP 处理函数将响应编码为 JSON。[查询参数与结果](../spi/topup_query_gen.go) · [响应结构](../spi/service.go)
