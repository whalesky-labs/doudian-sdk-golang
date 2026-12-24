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

## 变更记录

每次提交前查看 `git diff --cached`，将同一行为的实现、测试和文档归纳为一条用户或维护者能理解的说明，和改动一起提交到 [CHANGELOG.md](CHANGELOG.md) 的 `## [Unreleased]`。补充适用场景、可观察的结果以及需要调用方采取的迁移步骤。提交前移除示例中的真实凭据和订单信息。

使用 `新增`、`优化`、`修复`、`变更`、`安全`、`废弃`、`移除` 中有内容的分类，每个分类只出现一次，每条说明写成一行。例如，以下条目描述了旧调用方需要做的调整。

```markdown
### 变更

- 订单包迁至 `services/order`。更新导入路径后，可继续调用 `client.Order.SearchList`。
```

变更记录工具使用 Python 3.9 及以上版本的标准库。首次提交前或有新版本发布时，使用已登录的 GitHub CLI 和本地标签同步历史。同步命令读取 GitHub Release 的 UTC 发布时间，核对本地标签源码，移走已发布的条目，并保留新写的内容。

```sh
git fetch origin --tags
make changelog-sync
```

暂存本次改动和 `CHANGELOG.md` 后运行 `make changelog-check`。检查以 Git 暂存区为准。分支推送和拉取请求还会逐个检查本次范围内的非合并提交，报告缺少摘要的提交号。单独整理变更记录时只检查内容和格式。

## 发布版本

[CI](.github/workflows/ci.yml) 检查变更记录，并使用 Go 1.24.x 和当前稳定版执行 `make check` 与 `make example`。Go 模块版本取自 Git 标签，`internal/api/version_gen.go` 记录上游 SDK 的版本。

1. 核对上游来源和分发条款。执行 `make changelog-sync`，确认历史版本已归档，所有待发布内容都在 `[Unreleased]`。
2. 使用 `make release-notes TAG=v0.1.1` 预览下个版本的正文。查阅历史版本时，将 `TAG` 设为已经归档的标签。
3. 提交变更并确认 `main` 上的目标提交通过 CI。检出该提交后推送版本标签。以下命令发布 `v0.1.1`。

```sh
git tag v0.1.1 HEAD
git push origin refs/tags/v0.1.1
```

[发布工作流](.github/workflows/release.yml) 校验标签并复用 CI。当前模块路径支持 `v0` 和 `v1`，含预发布后缀的标签（例如 `v1.0.0-rc.1`）会标记为 Pre-release。标签提交中的 `[Unreleased]` 分类与条目直接构成 Release 正文。未发布区为空时，工作流会停止创建 Release。推送标签后，Go 模块代理即可获取该版本。

发布后，工作流通过 `proxy.golang.org` 在独立模块中安装并编译指定版本，检查 pkg.go.dev 文档页。若代理同步延迟，可重跑失败的验证任务。下一次提交前执行 `make changelog-sync` 将本次正文和源码提交归档。已发布的源码需要修复时请递增版本号并创建新标签。
