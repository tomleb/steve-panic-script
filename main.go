package main

import (
	"context"
	"crypto/tls"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	ctx := context.Background()
	for id := range 1000 {
		go func() {
			for {
				runWatcher(ctx, id)
			}
		}()
	}
	<-ctx.Done()
}

func runWatcher(ctx context.Context, id int) {
	var wg sync.WaitGroup

	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	var header http.Header
	if token := os.Getenv("RANCHER_TOKEN"); token != "" {
		header = http.Header{
			"Cookie": []string{"R_SESS=" + token},
		}
	}
	url := "wss://localhost:9443/v1/subscribe"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	c, _, err := dialer.DialContext(ctx, url, header)
	if err != nil {
		log.Print("dial:", err)
		return
	}
	defer c.Close()

	// wg.Add(1)
	// go func() {
	// 	defer wg.Done()
	//
	// 	type Read struct {
	// 		Name string `json:"name"`
	// 	}
	// 	// for {
	// 	// 	var read Read
	// 	// 	err := c.ReadJSON(&read)
	// 	// 	if err != nil {
	// 	// 		log.Printf("[%d] read error: %v\n", id, err)
	// 	// 		return
	// 	// 	}
	// 	// }
	// }()

	type Subscribe struct {
		ResourceType string `json:"resourceType"`
	}
	err = c.WriteJSON(Subscribe{ResourceType: "secrets"})
	if err != nil {
		log.Printf("[%d] error subscribing: %v\n", id, err)
		return
	}
	err = c.WriteJSON(Subscribe{ResourceType: "configmaps"})
	if err != nil {
		log.Printf("[%d] error subscribing: %v\n", id, err)
		return
	}

	// Seed the random number generator
	baseSleep := 500 * time.Millisecond   // Base sleep duration
	jitterRange := 100 * time.Millisecond // Max random jitter
	jitter := time.Duration(rand.Int63n(int64(jitterRange)))
	sleepDuration := baseSleep + jitter
	time.Sleep(sleepDuration)

	wg.Wait()
	log.Printf("[%d] done\n", id)
}
