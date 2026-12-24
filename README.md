<p align="center">
  <a href="https://github.com/whalesky-labs">
    <img src="https://avatars.githubusercontent.com/u/277389313?s=200&amp;v=4" width="128" height="128" alt="whalesky-labs">
  </a>
</p>

<h1 align="center">抖店开放平台 Go SDK</h1>

<p align="center">
  由 <a href="https://github.com/whalesky-labs">whalesky-labs</a> 维护
</p>

<p align="center">
  支持多店铺授权、业务接口调用、Webhook 消息接收与 SPI 回调验签
</p>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.24 及以上"></a>
  <a href="docs/api.md"><img src="https://img.shields.io/badge/OpenAPI-v2-111827" alt="抖店 OpenAPI v2"></a>
  <a href="webhook/webhook.go"><img src="https://img.shields.io/badge/Webhook-Supported-0F766E" alt="Webhook 消息验签"></a>
  <a href="docs/api.md#spi"><img src="https://img.shields.io/badge/SPI-Supported-4B5563" alt="SPI 请求验签"></a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#店铺授权">店铺授权</a> ·
  <a href="docs/api.md">接口索引</a> ·
  <a href="#错误处理">错误处理</a> ·
  <a href="#接收回调">接收回调</a>
</p>

`doudian-sdk-golang` 为[订单](docs/api.md#order)、[商品](docs/api.md#product)、[售后](docs/api.md#aftersale)和[物流](docs/api.md#logistics)等接口提供了 Go 请求和响应类型。SDK 自动完成请求签名与响应解析，同一应用的多个店铺可以并发复用一个客户端。

## 安装

需要 Go 1.24.0 或更高版本。在已有的 Go 模块中执行以下命令。

```sh
go get github.com/whalesky-labs/doudian-sdk-golang
```

如果使用本地源码，在示例项目中先将模块路径指向 SDK 根目录。以下命令假设示例项目与 SDK 目录同级。

```sh
go mod init example.com/doudian-demo
go mod edit -replace github.com/whalesky-labs/doudian-sdk-golang=../doudian-sdk-golang
go get github.com/whalesky-labs/doudian-sdk-golang
```

## 快速开始

在 SDK 仓库根目录执行 `go run ./examples/quickstart`，即可用本地模拟数据体验店铺授权和订单查询。[离线示例源码](examples/quickstart/main.go)

将应用的 App Key、App Secret 和已授权店铺的 Access Token 分别写入环境变量 `DOUDIAN_APP_KEY`、`DOUDIAN_APP_SECRET` 和 `DOUDIAN_ACCESS_TOKEN`。首次接入可通过[店铺授权](#店铺授权)获取令牌。

将下面的代码保存为 `main.go`，执行 `go run .` 即可查询最近一小时创建的订单，输出订单总数和第一页的订单号。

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
	client := doudian.NewClient(os.Getenv("DOUDIAN_APP_KEY"), os.Getenv("DOUDIAN_APP_SECRET"))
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
			log.Fatalf("查询订单失败 code=%d sub_code=%s log_id=%s", apiErr.Code, apiErr.SubCode, apiErr.LogID)
		}
		log.Fatal(err)
	}

	fmt.Printf("共 %d 笔订单\n", result.Total)
	for _, item := range result.ShopOrderList {
		fmt.Println(item.OrderID)
	}
}
```

`Order.SearchList` 的页码从 `0` 开始，每页最多 100 条。翻页时保持查询时间范围一致，逐页递增 `Page`。

## 店铺授权

每个应用创建一个 `Client`，可供多个 goroutine 并发复用。调用业务接口时，按次传入目标店铺的 `AccessToken`。

| 场景 | 调用方式 | 返回值 |
| --- | --- | --- |
| 自用型应用通过店铺 ID 授权 | `client.Auth.CreateTokenByShopID(ctx, shopID)`，店铺 ID 用十进制字符串表示 | `*auth.CreateResult, error` |
| 使用授权回调中的授权码 | `client.Auth.CreateTokenByCode(ctx, code)` | `*auth.CreateResult, error` |
| 刷新店铺令牌 | `client.Auth.RefreshToken(ctx, refreshToken)` | `*auth.RefreshResult, error` |

应用负责按店铺保存 `AccessToken`、`RefreshToken` 和 `ExpiresIn`，并在需要时刷新。刷新成功后用返回值更新记录。若平台省略新的 `RefreshToken`，SDK 会在结果中保留本次传入的刷新令牌。

## 请求参数与响应

- **可选字段** 指针字段设为 `nil` 时会省略该字段。要显式传入零值，可使用 `doudian.Ptr(false)`、`doudian.Ptr(int64(0))` 或 `doudian.Ptr("")`。
- **订单号等标识符** 响应中的 `doudian.ID` 以字符串保存，能保留超长整数和字符串中的前导零。查询详情时可将 `string(item.OrderID)` 赋给 `order.DetailParams.ShopOrderID`。
- **超时** 默认请求超时为 12 秒，包含读取响应体的时间。创建客户端时可传入 `doudian.WithTimeout(5 * time.Second)`，或通过 `doudian.WithHTTPClient(httpClient)` 复用已有的 HTTP 传输配置。

## 错误处理

使用 `errors.As` 判断错误类型。对于请求取消和超时，还可以用 `errors.Is` 匹配 `context.Canceled` 和 `context.DeadlineExceeded`。

| 错误类型 | 排查方式 |
| --- | --- |
| `*doudian.ValidationError` | 查看 `Field`，检查客户端配置、令牌或请求参数。配置错误会在调用接口时返回。 |
| `*doudian.TransportError` | 检查网络连接、上下文和超时设置。 |
| `*doudian.HTTPError` | 查看 `StatusCode`。SDK 将非 200 状态视为错误，包括重定向。 |
| `*doudian.APIError` | 通过 `Code`、`SubCode` 判断平台拒绝原因，使用 `LogID` 追踪请求。 |
| `*doudian.DecodeError` | 查看 `Field`，定位格式异常或类型不匹配的响应字段。 |

## 接收回调

在 HTTP 处理函数中，将原始的 `*http.Request` 传给对应方法。验签需要原始请求内容，请在读取请求体前调用。

- **Webhook** `client.Webhook.Parse(r)` 验签后返回 `[]webhook.Message`。用 `msg.IsVerification()` 识别验证消息，按事件类型解析 `msg.Data`。应用负责消息去重和应答。[消息结构](webhook/webhook.go)
- **SPI** 根据[接口索引](docs/api.md#spi)选择方法，例如 `client.SPI.TopupQuery(r)`。验签成功后会返回对应的参数指针，业务处理结果可用 `spi.Response[T]` 封装。[响应结构](spi/service.go)

## 维护与许可

导入新版接口、重新生成代码和运行测试的步骤见[贡献指南](CONTRIBUTING.md)。版本变化见[更新记录](CHANGELOG.md)。

本项目原创代码采用 [MIT 许可证](LICENSE)。接口定义及字段说明的来源见 [NOTICE](NOTICE)。
