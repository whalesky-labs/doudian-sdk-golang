// Command webhook verifies a sample batch with a precomputed signature.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http/httptest"
	"strings"

	doudian "github.com/whalesky-labs/doudian-sdk-golang"
)

func main() {
	client := doudian.NewClient("example", "example")
	const body = `[{"event":"verify_webhook"},{"msg_id":"001","tag":101,"data":{"order_id":"00042"}}]`
	req := httptest.NewRequest("POST", "/events", strings.NewReader(body))
	req.Header.Set("App-Id", "example")
	req.Header.Set("Event-Sign", "4e2062f2d08b7eae495099eb9ac09b4a")

	messages, err := client.Webhook.Parse(req)
	if err != nil {
		log.Fatal(err)
	}
	for _, msg := range messages {
		if msg.IsVerification() {
			fmt.Println("收到验证消息")
			continue
		}
		var event struct {
			OrderID doudian.ID `json:"order_id"`
		}
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("消息 %s，订单 %s\n", msg.MessageID, event.OrderID)
	}
}
