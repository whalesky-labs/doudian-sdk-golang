# 更新记录

## Unreleased

## v0.1.0 - 2026-12-24

首个公开版本，适用于 Go 1.24 及以上。

### SDK 功能

- 基于抖店 Go SDK 1.1.0 的接口定义生成 28 个业务包和 1 个授权包，共 316 个 API 方法。另有 6 个 SPI 验签方法。
- 新增应用级客户端、按次传入的店铺令牌、授权与刷新、请求签名、上下文、超时和分类错误。
- 支持 Webhook 验签、单条和批量消息、长整数标识符及可选参数的显式零值。
- 提供接口索引、离线示例、生成工具、竞态测试和 GitHub Actions 工作流。

### 从早期提交迁移

- **破坏性变更** 28 个业务包的导入路径从 `github.com/whalesky-labs/doudian-sdk-golang/<包名>` 迁至 `github.com/whalesky-labs/doudian-sdk-golang/services/<包名>`。例如 `order`、`aftersale`、`product` 分别改为 `services/order`、`services/aftersale`、`services/product`。更新导入后执行 `go test ./...` 检查调用方。
- 业务包与 `auth` 移除了接收内部客户端的 `NewService`。统一从 `doudian.NewClient` 返回的客户端获取 `client.Order`、`client.Auth` 等服务。`webhook.New` 与 `spi.New` 仍可独立使用。
- 生成器按方法拆分源码，[接口索引](https://github.com/whalesky-labs/doudian-sdk-golang/blob/v0.1.0/docs/api.md)中的参数链接直达对应文件。新增授权、订单详情与 Webhook 离线示例。
