// Command order retrieves a shop order by its string ID using an offline fixture.
package main

import (
	"context"
	"fmt"
	"log"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/examples/internal/offline"
	"github.com/whalesky-labs/doudian-sdk-golang/services/order"
)

func main() {
	client := doudian.NewClient("example", "example", doudian.WithHTTPClient(offline.HTTPClient()))
	result, err := client.Order.Detail(context.Background(), "fixture", &order.DetailParams{
		ShopOrderID: "00042",
	})
	if err != nil {
		log.Fatal(err)
	}
	detail := result.ShopOrderDetail
	if detail == nil {
		log.Fatal("响应缺少订单详情")
	}
	fmt.Printf("订单 %s，状态码 %d\n", detail.OrderID, detail.OrderStatus)
}
