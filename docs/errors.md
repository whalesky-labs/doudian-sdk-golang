# 请求错误排查

SDK 在调用接口时检查客户端配置和参数。使用 `errors.As` 获取具体错误，使用 `errors.Is` 识别上下文取消和超时。下例处理业务接口返回的 `err`。

```go
var apiErr *doudian.APIError
var httpErr *doudian.HTTPError
var validationErr *doudian.ValidationError
var decodeErr *doudian.DecodeError
switch {
case err == nil:
    return
case errors.Is(err, context.Canceled):
    log.Print("调用方取消了请求")
case errors.Is(err, context.DeadlineExceeded):
    log.Print("请求超时")
case errors.As(err, &apiErr):
    log.Printf("平台错误 code=%d sub_code=%s log_id=%s", apiErr.Code, apiErr.SubCode, apiErr.LogID)
case errors.As(err, &httpErr):
    log.Printf("HTTP 状态码 %d", httpErr.StatusCode)
case errors.As(err, &validationErr):
    log.Printf("检查配置或参数 %s", validationErr.Field)
case errors.As(err, &decodeErr):
    log.Printf("检查响应字段 %s", decodeErr.Field)
default:
    log.Print(err)
}
```

`APIError.Message` 和 `SubMessage` 可能包含请求中的业务数据。记录平台错误时优先使用错误码和 `LogID`。

遇到 `TransportError` 时，写操作可能已在平台生效。先查询业务状态，再根据接口的幂等规则决定是否重试。客户端默认超时为 12 秒，可通过 `doudian.WithTimeout` 调整。[错误类型](../errors.go) · [客户端选项](../options.go)
