package main

import (
	"context"
	"fmt"
	"github.com/jaryf/whatsapp-api/client"
	"github.com/jaryf/whatsapp-api/config"
	"github.com/jaryf/whatsapp-api/types"
	"log"
	"os"
)

func main() {
	// 从环境变量获取配置
	cfg := config.Default()
	cfg.AccessToken = os.Getenv("WAAPI_TOKEN")
	cfg.PhoneNumberID = os.Getenv("WAAPI_PHONE_ID")

	// 创建客户端
	waClient, err := client.New(cfg)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
		return
	}

	ctx := context.Background()
	to := "+85264872658" // 目标号码

	// 示例1：发送文本消息
	/*fmt.Println("发送文本消息...")
	resp, err := waClient.SendText(ctx, to, "Hello from waapi!")
	if err != nil {
		log.Printf("发送文本消息失败: %v", err)
		return
	} else {
		fmt.Printf("文本消息发送成功! ID: %s\n", resp.Messages[0].ID)
	}*/

	// 示例2：发送模板消息
	fmt.Println("发送模板消息...")
	templateResp, err := waClient.SendTemplate(ctx, to, "hello_world", "en_US")
	if err != nil {
		log.Printf("发送模板消息失败: %v", err)
		return
	} else {
		fmt.Printf("模板消息发送成功! ID: %s\n", templateResp.Messages[0].ID)
	}

	// 示例3：使用完整请求结构发送消息
	fmt.Println("使用完整请求发送消息...")
	fullReq := &types.SendMessageRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "text",
		Text: &types.Text{
			Body:       "This is a full request message",
			PreviewURL: false,
		},
	}

	fullResp, err := waClient.SendMessage(ctx, fullReq)
	if err != nil {
		log.Printf("发送完整请求消息失败: %v", err)
	} else {
		fmt.Printf("完整请求消息发送成功! ID: %s\n", fullResp.Messages[0].ID)
	}
}
