// Command quickstart runs a complete authorization and order query using local fixtures.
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
	// All calls use the offline transport. No application credentials are needed.
	client := doudian.NewClient("example", "example", doudian.WithHTTPClient(offline.HTTPClient()))
	ctx := context.Background()
	token, err := client.Auth.CreateTokenByShopID(ctx, "42")
	if err != nil {
		log.Fatal(err)
	}
	page, err := client.Order.SearchList(ctx, token.AccessToken, &order.SearchListParams{
		Page:            0,
		Size:            50,
		CreateTimeStart: doudian.Ptr(int64(1700000000)),
		CreateTimeEnd:   doudian.Ptr(int64(1700003600)),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("店铺 %s，共 %d 笔示例订单\n", token.ShopID, page.Total)
	for _, item := range page.ShopOrderList {
		fmt.Println(item.OrderID)
	}
}
