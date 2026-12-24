<p align="center">
  <a href="https://github.com/whalesky-labs">
    <img src="https://avatars.githubusercontent.com/u/277389313?s=200&amp;v=4" width="128" height="128" alt="whalesky-labs">
  </a>
</p>

<h1 align="center">抖店开放平台 Go SDK</h1>

<p align="center">
  由 <a href="https://github.com/whalesky-labs">whalesky-labs</a> 维护 · 多店铺授权、业务接口、Webhook 与 SPI 回调
</p>

<p align="center">
  <a href="https://github.com/whalesky-labs/doudian-sdk-golang/actions/workflows/ci.yml"><img src="https://github.com/whalesky-labs/doudian-sdk-golang/actions/workflows/ci.yml/badge.svg?branch=main" alt="main 分支构建与测试"></a>
  <a href="https://github.com/whalesky-labs/doudian-sdk-golang/releases/latest"><img src="https://img.shields.io/github/v/release/whalesky-labs/doudian-sdk-golang" alt="最新版本"></a>
  <a href="https://pkg.go.dev/github.com/whalesky-labs/doudian-sdk-golang"><img src="https://pkg.go.dev/badge/github.com/whalesky-labs/doudian-sdk-golang.svg" alt="Go Reference"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.24 及以上"></a>
  <a href="docs/api.md"><img src="https://img.shields.io/badge/OpenAPI-v2-111827" alt="抖店 OpenAPI v2"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-0F766E" alt="MIT 许可证"></a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#安装">安装</a> ·
  <a href="docs/api.md">接口索引</a> ·
  <a href="#接入指南">接入指南</a> ·
  <a href="#从旧目录升级">迁移说明</a> ·
  <a href="CHANGELOG.md">变更记录</a> ·
  <a href="#参与贡献">参与贡献</a>
</p>

`doudian-sdk-golang` 提供 **28 个业务包、316 个 API 方法和 6 个 SPI 验签方法**，覆盖订单、商品、库存、售后和物流等场景。SDK 只依赖 Go 标准库，负责请求签名、发送和响应解析。

同一应用的多家店铺可以并发复用一个 `Client`，每次调用传入目标店铺的令牌。请求参数和响应结果都有对应的 Go 类型，编辑器可以直接补全字段。

## 快速开始

使用 **Go 1.24 或更高版本**，在仓库根目录运行离线示例。示例使用模拟店铺和本地 HTTP 响应，无需申请应用凭据。

```sh
go run ./examples/quickstart
```

示例先通过店铺 ID 获取令牌，再按时间范围查询订单。输出保留了超长订单号和前导零。[查看源码](examples/quickstart/main.go)

```text
店铺 42，共 2 笔示例订单
987654321098765432109876
00042
```

| 示例源码 | 运行命令 | 演示内容 |
| --- | --- | --- |
| [授权与刷新](examples/auth/main.go) | `go run ./examples/auth` | 兑换授权码，识别刷新令牌轮换 |
| [订单详情](examples/order/main.go) | `go run ./examples/order` | 用字符串订单号查询订单状态 |
| [Webhook](examples/webhook/main.go) | `go run ./examples/webhook` | 对批量消息验签，识别验证消息并解析业务数据 |

## 安装

在使用 Go Modules 的应用项目中安装最新版本。

```sh
go get github.com/whalesky-labs/doudian-sdk-golang@latest
```

如需固定版本，可执行 `go get github.com/whalesky-labs/doudian-sdk-golang@v0.1.0`。下方示例使用 `v0.1.0` 引入的 `services/order` 导入路径。[版本发布记录](https://github.com/whalesky-labs/doudian-sdk-golang/releases) · [Go API 文档](https://pkg.go.dev/github.com/whalesky-labs/doudian-sdk-golang)

<details>
<summary>从本地源码创建示例项目</summary>

在 SDK 仓库的同级目录新建示例项目，使用 `replace` 指向本地副本。以下命令从 SDK 仓库根目录开始执行。

```sh
mkdir ../doudian-demo
cd ../doudian-demo
go mod init example.com/doudian-demo
go mod edit -replace github.com/whalesky-labs/doudian-sdk-golang=../doudian-sdk-golang
go get github.com/whalesky-labs/doudian-sdk-golang
```

</details>

### 查询店铺订单

为应用配置以下环境变量。首次接入时，按应用类型获取店铺令牌。[店铺授权与令牌刷新](docs/authentication.md)

| 环境变量 | 用途 |
| --- | --- |
| `DOUDIAN_APP_KEY` | 标识抖店开放平台应用 |
| `DOUDIAN_APP_SECRET` | 为该应用的请求签名 |
| `DOUDIAN_ACCESS_TOKEN` | 授权访问目标店铺的订单 |

将下面的代码保存为示例项目的 `main.go`，执行 `go run .` 查询最近一小时创建的订单。程序会输出匹配的订单总数和第一页的订单号。

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/services/order"
)

func main() {
	client := doudian.NewClient(
		os.Getenv("DOUDIAN_APP_KEY"),
		os.Getenv("DOUDIAN_APP_SECRET"),
	)
	token := os.Getenv("DOUDIAN_ACCESS_TOKEN")
	now := time.Now()
	result, err := client.Order.SearchList(context.Background(), token, &order.SearchListParams{
		Page:            0,
		Size:            50,
		CreateTimeStart: doudian.Ptr(now.Add(-time.Hour).Unix()),
		CreateTimeEnd:   doudian.Ptr(now.Unix()),
	})
	if err != nil {
		var apiErr *doudian.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("查询订单失败 code=%d sub_code=%s log_id=%s",
				apiErr.Code, apiErr.SubCode, apiErr.LogID)
		}
		log.Fatal(err)
	}

	fmt.Printf("共 %d 笔订单\n", result.Total)
	for _, item := range result.ShopOrderList {
		fmt.Println(item.OrderID)
	}
}
```

## 常用接口

从平台文档中的路径定位 Go 方法。点击参数类型即可查看该接口的请求字段、响应结构和方法实现。[完整接口索引](docs/api.md)

| 业务场景 | 平台路径 | Go 方法 | 参数类型 |
| --- | --- | --- | --- |
| 查询订单列表 | `/order/searchList` | `client.Order.SearchList` | [order.SearchListParams](services/order/search_list_gen.go) |
| 查看订单详情 | `/order/orderDetail` | `client.Order.Detail` | [order.DetailParams](services/order/detail_gen.go) |
| 筛选商品 | `/product/listV2` | `client.Product.ListV2` | [product.ListV2Params](services/product/list_v2_gen.go) |
| 查询 SKU 库存 | `/sku/stockNum` | `client.SKU.StockNum` | [sku.StockNumParams](services/sku/stock_num_gen.go) |
| 查看售后详情 | `/afterSale/Detail` | `client.AfterSale.Detail` | [aftersale.DetailParams](services/aftersale/detail_gen.go) |
| 跟踪包裹 | `/logistics/queryPackageRoute` | `client.Logistics.QueryPackageRoute` | [logistics.QueryPackageRouteParams](services/logistics/query_package_route_gen.go) |

也可以在项目目录中使用 `go doc` 查看某个方法的参数和字段注释。

```sh
go doc github.com/whalesky-labs/doudian-sdk-golang/services/order.SearchListParams
```

## 接入指南

### 店铺授权

| 场景 | 调用方式 |
| --- | --- |
| 自用型应用通过店铺 ID 授权 | `client.Auth.CreateTokenByShopID(ctx, shopID)` |
| 用授权码获取店铺令牌 | `client.Auth.CreateTokenByCode(ctx, code)` |
| 刷新店铺令牌 | `client.Auth.RefreshToken(ctx, refreshToken)` |

`shopID` 使用十进制字符串。应用按店铺保存 `AccessToken`、`RefreshToken` 和 `ExpiresIn`。刷新成功后，使用返回值更新该店铺的记录。若平台省略新的刷新令牌，SDK 会保留本次传入的值。[授权与刷新指南](docs/authentication.md)

### 请求参数与响应

- **分页**　`Order.SearchList` 从第 `0` 页开始，`Product.ListV2` 从第 `1` 页开始，每页均最多 100 条。翻页时固定时间范围和筛选条件。
- **可选字段**　指针字段为 `nil` 时省略该字段。要筛选在线商品，使用 `Status: doudian.Ptr(int64(0))` 显式发送状态值 `0`。布尔值和空字符串同样可用 `doudian.Ptr(false)` 和 `doudian.Ptr("")` 表示。
- **订单号**　`doudian.ID` 以字符串保存标识符。查询订单详情时，可将 `string(item.OrderID)` 赋给 `order.DetailParams.ShopOrderID`。
- **超时**　默认请求超时为 12 秒，包含读取响应体的时间。创建客户端时可传入 `doudian.WithTimeout(5 * time.Second)` 或 `doudian.WithHTTPClient(httpClient)`。[客户端选项](options.go)

### 错误处理

用 `errors.As` 区分参数校验、网络传输、HTTP 状态、平台业务和响应解析错误。平台返回 `*doudian.APIError` 时，可记录 `Code`、`SubCode` 和 `LogID` 追踪请求。用 `errors.Is` 判断 `context.Canceled` 和 `context.DeadlineExceeded`。[分类处理示例](docs/errors.md)

SDK 对每次业务调用发送一次请求。写操作超时后，先查询业务状态，再根据接口的幂等规则决定是否重试。

### 接收回调

在 HTTP 处理函数读取请求体之前，将原始的 `*http.Request` 交给 SDK。[回调接入指南](docs/webhook.md)

- **Webhook**　`client.Webhook.Parse(r)` 验签并返回 `[]webhook.Message`。用 `msg.IsVerification()` 识别验证消息，按事件类型解析 `msg.Data`。应用负责去重和应答。
- **SPI**　按接口调用对应的验签方法，例如 `client.SPI.TopupQuery(r)`。验签成功后可读取类型化参数，用 `spi.Response[T]` 封装业务结果。[SPI 方法列表](docs/api.md#spi)

## 从旧目录升级

业务包统一移到 `services/` 下。以订单包为例，更新导入路径后即可继续使用 `client.Order.SearchList` 和 `order.SearchListParams`。

```diff
- "github.com/whalesky-labs/doudian-sdk-golang/order"
+ "github.com/whalesky-labs/doudian-sdk-golang/services/order"
```

`auth`、`webhook`、`spi` 和 `types` 仍位于模块根目录。如果曾直接调用 `NewService`，请改用 `doudian.NewClient` 创建客户端，再通过 `client.Order`、`client.Auth` 等字段访问服务。[更新记录](CHANGELOG.md)

## 参与贡献

欢迎通过 Issue 报告问题、提出接口需求，或提交 Pull Request。报告问题时请附上 Go 版本、SDK 版本或提交号、平台接口路径、预期结果和脱敏后的最小复现代码。[GitHub Issues](https://github.com/whalesky-labs/doudian-sdk-golang/issues) · [贡献指南](CONTRIBUTING.md)

提交时将改动归纳到 `CHANGELOG.md` 的 `[Unreleased]`，与代码一起暂存后运行 `make changelog-check`。发布工作流会将这些条目作为 GitHub Release 正文。[变更记录维护流程](CONTRIBUTING.md#变更记录)

在仓库根目录执行 SDK 检查。

```sh
make check    # 依赖、格式、编译、静态检查和竞态测试
make example  # 运行全部离线示例
```

`cmd/sdkgen` 为每个接口生成一个 `*_gen.go` 文件，包含参数、结果和方法。调整字段映射或命名时，请修改生成器并补充测试，再重新生成源码。[生成器](cmd/sdkgen/) · [导入新版官方 SDK](CONTRIBUTING.md#导入新版官方-sdk)

## 许可证与来源

本项目的原创代码采用 MIT 许可证。API 与 SPI 的接口定义、字段说明和路径来自抖店开放平台 Go SDK，第三方内容适用上游条款。[LICENSE](LICENSE) · [NOTICE](NOTICE) · [上游版本](internal/api/version_gen.go)
