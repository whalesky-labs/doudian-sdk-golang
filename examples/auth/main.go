// Command auth demonstrates exchanging a code and refreshing a shop token offline.
package main

import (
	"context"
	"fmt"
	"log"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
	"github.com/whalesky-labs/doudian-sdk-golang/examples/internal/offline"
)

func main() {
	ctx := context.Background()
	client := doudian.NewClient("example", "example", doudian.WithHTTPClient(offline.HTTPClient()))
	grant, err := client.Auth.CreateTokenByCode(ctx, "example-code")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("店铺 %s 授权成功\n", grant.ShopID)

	// In production, save the grant and refresh when the token is near expiry.
	refreshed, err := client.Auth.RefreshToken(ctx, grant.RefreshToken)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("刷新成功，刷新令牌已轮换：%t\n", refreshed.RefreshToken != grant.RefreshToken)
}
