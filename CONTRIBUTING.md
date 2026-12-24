# 维护抖店 Go SDK

## 开发和验证

需要 Go 1.24 或更高版本。使用 `make example` 运行授权、订单列表、详情和 Webhook 四个离线示例。`make check` 校验模块依赖、格式、编译、静态检查和竞态测试。Windows 环境可使用 Makefile 中的 Go 命令。

- 共享请求和响应逻辑位于 [internal/api](internal/api)。请求只发送一次，调用方按接口的幂等语义决定重试策略。
- [auth/token.go](auth/token.go) 封装授权流程。[webhook](webhook) 处理消息推送，[spi](spi) 处理平台调用服务商的请求。应用负责业务应答、防重和凭据存储。
- [cmd/sdkgen](cmd/sdkgen) 使用 Go AST 解析官方 SDK，生成 [services/](services/) 下的业务包、[auth/](auth/) 和 [spi/](spi/) 的接口、根客户端、上游版本和[接口索引](docs/api.md)。每个接口的参数、结果和方法位于同一个 `*_gen.go` 文件中，例如 [订单列表](services/order/search_list_gen.go)。`service_gen.go` 包含包说明和服务类型。调整命名、类型、路径映射时修改生成器，并增加对应的测试用例。

## 导入新版官方 SDK

从抖店开放平台下载并解压 Go SDK。将 `SDK_SOURCE` 指向同时包含 `api/`、`spi/` 和 `core/constant.go` 的目录。默认路径 `.upstream/` 由 Git 忽略。普通安装、编译和测试使用仓库里的生成结果。

```sh
make generate SDK_SOURCE=../sdk-golang
make check-generated SDK_SOURCE=../sdk-golang
make check
```

生成器会清理带有 sdkgen 标记的过期接口文件。手写扩展放在独立的 `.go` 文件中，例如 [授权辅助方法](auth/token.go)。

生成器按接口路径分组，保留字段注释和 JSON 名称。对照 `git status` 与 `git diff` 检查新增和删除的分组、字段类型、可选性、接口索引及上游版本。接口数量变化时同步更新 `catalog_test.go` 中的基线。`check-generated` 仅比较文件，发现差异时返回非零状态。

## 提交与版本

在 [CHANGELOG.md](CHANGELOG.md) 的 Unreleased 中记录变更和兼容性。为协议修改添加合成样本，覆盖正常响应和失败分支。请勿提交应用凭据、真实订单、原始下载包或本地配置。

GitHub Actions 在推送和拉取请求时验证最低支持版本与当前稳定版。发行前核对上游来源和分发条款、文档、变更记录以及 CI 结果。以 `v主版本.次版本.补丁版本` 格式发布 Git 标签并填写 Release 说明。上游版本来自官方生成包，Go 模块版本由本仓库的标签决定。
