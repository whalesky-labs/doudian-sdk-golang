// Command quickstart runs a complete authorization and order query using local fixtures.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/services/order"
)

func main() {
	// All calls use the offline transport below. No application credentials are needed.
	client := doudian.NewClient("example", "example", doudian.WithHTTPClient(&http.Client{Transport: offline{}}))
	ctx := context.Background()
	token, err := client.Auth.CreateTokenByShopID(ctx, "42")
	if err != nil {
		log.Fatal(err)
	}
	page, err := client.Order.SearchList(ctx, token.AccessToken, &order.SearchListParams{
		Page: 0, Size: 50, CreateTimeStart: doudian.Ptr(int64(1700000000)), CreateTimeEnd: doudian.Ptr(int64(1700003600)),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("店铺 %s，共 %d 笔示例订单\n", token.ShopID, page.Total)
	for _, item := range page.ShopOrderList {
		fmt.Println(item.OrderID)
	}
}

type offline struct{}

func (offline) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	var body string
	switch req.URL.Path {
	case "/token/create":
		body = `{"code":10000,"data":{"shop_id":42,"access_token":"fixture","expires_in":7200}}`
	case "/order/searchList":
		body = `{"code":10000,"data":{"total":2,"shop_order_list":[{"order_id":987654321098765432109876},{"order_id":"00042"}]}}`
	default:
		return nil, fmt.Errorf("unexpected API path %s", req.URL.Path)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}
