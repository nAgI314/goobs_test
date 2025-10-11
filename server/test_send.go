package main

import (
	"fmt"

	"github.com/gorilla/websocket"
)

func sendWebSocketMessage(url string, message string) error {
	// WebSocketサーバーに接続
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}
	defer conn.Close()

	// メッセージ送信
	err = conn.WriteMessage(websocket.TextMessage, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send message: %v", err)
	}

	fmt.Println("Message sent:", message)

	// サーバーからの返信を1件だけ受信（任意）
	_, reply, err := conn.ReadMessage()
	if err != nil {
		return fmt.Errorf("failed to read reply: %v", err)
	}
	fmt.Println("Reply received:", string(reply))

	return nil
}
