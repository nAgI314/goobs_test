package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	// 別ゴルーチンで定期的にメッセージ送信
	go func() {
		// count := 1000
		for {

			time.Sleep(2 * time.Second)
			msg := fmt.Sprintf("Server says hello at %s", time.Now().Format("15:04:05"))
			if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
				fmt.Println("Write error:", err)
				return
			}
		}
	}()

	// クライアントからのメッセージ受信
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Read error:", err)
			break
		}
		fmt.Println("Received from client:", string(msg))
	}
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("WebSocket server running on :8080")
	http.ListenAndServe(":8080", nil)
}
