package main

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

func StartWebSocket(cfg Config) {
	header := map[string][]string{
		"Authorization": {"Bearer " + cfg.ApiKey},
	}

	conn, _, err := websocket.DefaultDialer.Dial(cfg.WsURL, header)
	if err != nil {
		return
	}
	defer conn.Close()

	for {
		metrics := CollectMetrics()
		data, _ := json.Marshal(metrics)
		conn.WriteMessage(websocket.TextMessage, data)
		time.Sleep(30 * time.Second)
	}
}