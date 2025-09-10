package main

import (
	"context"
	"crypto/tls"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	ctx := context.Background()
	for range 1000 {
		go func() {
			for {
				runWatcher(ctx)
			}
		}()
	}
	<-ctx.Done()
}

func runWatcher(ctx context.Context) {
	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	c, _, err := dialer.Dial("wss://localhost:9443/v1/subscribe", nil)
	if err != nil {
		log.Print("dial:", err)
		return
	}
	defer c.Close()

	type Subscribe struct {
		ResourceType string `json:"resourceType"`
	}
	msg := Subscribe{
		ResourceType: "configmaps",
	}

	err = c.WriteJSON(msg)
	if err != nil {
		log.Println("error subscribing", err)
		return
	}

	timer := time.NewTimer(time.Millisecond * 100)
	<-timer.C
}
