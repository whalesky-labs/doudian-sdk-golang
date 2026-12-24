# 变更记录

每次提交将影响调用方或维护者的改动归纳到 `[Unreleased]`，说明适用场景、行为变化及必要的迁移步骤。按新增、优化、修复、变更、安全、废弃、移除分类，只保留有内容的分类。

发布时，标签所指提交的 `[Unreleased]` 正文即为 GitHub Release 正文。下一次提交前运行 `make changelog-sync`，按 GitHub 实际发布时间（UTC）归档，并保留后续新增的条目。[维护流程](CONTRIBUTING.md#变更记录)

## [Unreleased]

### 新增

- 贡献者可以在提交前检查暂存的变更说明。分支推送和拉取请求会逐个检查提交，并指出缺少说明的提交号。
- 版本索引提供每次发布的 UTC 日期、GitHub Release 和对应源码，便于定位实际使用的 SDK 版本。

### 变更

- GitHub Release 直接使用标签对应的未发布条目。发布前会检查空分类、重复条目和遗漏的历史归档，避免把上个版本的内容再次发布。

## 已发布版本索引

| 版本 | 发布日期（UTC） | 源码 SHA |
| --- | --- | --- |
| [v0.1.0](https://github.com/whalesky-labs/doudian-sdk-golang/releases/tag/v0.1.0) | 2026-12-24 | [370ce73933bf](https://github.com/whalesky-labs/doudian-sdk-golang/commit/370ce73933bff63ee3aae7b62a05a7c8e3a532f1) |

## [v0.1.0] - 2026-12-24

### 新增

- 首个公开版本支持 Go 1.24 及以上，可用 `go get github.com/whalesky-labs/doudian-sdk-golang@v0.1.0` 安装。
- 基于抖店开放平台 Go SDK 1.1.0 提供 28 个业务包和 1 个授权包，共 316 个 API 方法。开发者可以从[接口索引](https://github.com/whalesky-labs/doudian-sdk-golang/blob/v0.1.0/docs/api.md)直接查看每个接口的请求参数和响应字段。
- 同一应用的多家店铺可以并发复用客户端，按次传入店铺令牌。SDK 支持授权、令牌刷新、请求签名、上下文取消、超时和分类错误。
- 支持单条和批量 Webhook 消息验签，提供 6 个 SPI 验签方法。订单号等标识符能保留超长整数和前导零，可选参数可显式传入零值。
- 提供授权、订单和 Webhook 离线示例。维护者可通过生成器导入上游接口，并使用 GitHub Actions 在 Go 1.24 和稳定版上运行编译、竞态测试及示例。

### 变更

- **从早期提交迁移** 时，在业务包导入路径中增加 `services/`，例如将 `github.com/whalesky-labs/doudian-sdk-golang/order` 改为 `github.com/whalesky-labs/doudian-sdk-golang/services/order`。业务方法仍通过 `client.Order` 等字段调用。

### 移除

- 业务包和 `auth` 移除了依赖内部客户端的 `NewService`。请通过 `doudian.NewClient` 获取各项服务。`webhook.New` 和 `spi.New` 仍可独立使用。
