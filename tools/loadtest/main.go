// Package main provides a load testing tool for RelayHub.
//
// Usage:
//
//	go run ./tools/loadtest --server ws://localhost:8080/ws --connections 1000 --duration 60
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

type stats struct {
	connected    atomic.Int64
	disconnected atomic.Int64
	sent         atomic.Int64
	received     atomic.Int64
	errors       atomic.Int64
	latencySum   atomic.Int64
	latencyCount atomic.Int64
}

func main() {
	server := flag.String("server", "ws://localhost:8080/ws", "RelayHub server URL")
	connections := flag.Int("connections", 100, "Number of concurrent connections")
	rampDuration := flag.Int("ramp", 10, "Ramp-up duration in seconds")
	msgRate := flag.Int("rate", 1, "Messages per second per connection")
	duration := flag.Int("duration", 30, "Test duration in seconds")
	group := flag.String("group", "loadtest-room", "Group to join")
	flag.Parse()

	log.Printf("RelayHub Load Test")
	log.Printf("  Server:      %s", *server)
	log.Printf("  Connections: %d", *connections)
	log.Printf("  Ramp:        %ds", *rampDuration)
	log.Printf("  Rate:        %d msg/s/conn", *msgRate)
	log.Printf("  Duration:    %ds", *duration)
	log.Printf("  Group:       %s", *group)
	log.Println()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	s := &stats{}
	var wg sync.WaitGroup

	// Ramp up connections
	rampInterval := time.Duration(float64(*rampDuration) / float64(*connections) * float64(time.Second))

	for i := 0; i < *connections; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			runClient(ctx, *server, *group, id, *msgRate, s)
		}(i)

		select {
		case <-ctx.Done():
			break
		case <-time.After(rampInterval):
		}
	}

	// Wait for test duration
	log.Printf("All connections initiated, running for %ds...", *duration)

	ticker := time.NewTicker(5 * time.Second)
	endTimer := time.After(time.Duration(*duration) * time.Second)

	for {
		select {
		case <-ticker.C:
			printStats(s)
		case <-endTimer:
			log.Println("Test duration reached, shutting down...")
			cancel()
			goto done
		case <-ctx.Done():
			goto done
		}
	}

done:
	ticker.Stop()
	wg.Wait()

	log.Println()
	log.Println("=== Final Results ===")
	printStats(s)

	avgLatency := float64(0)
	if count := s.latencyCount.Load(); count > 0 {
		avgLatency = float64(s.latencySum.Load()) / float64(count) / float64(time.Millisecond)
	}
	log.Printf("  Avg Latency:  %.2f ms", avgLatency)
}

func runClient(ctx context.Context, serverURL, group string, id, msgRate int, s *stats) {
	ws, _, err := websocket.Dial(ctx, serverURL, nil)
	if err != nil {
		s.errors.Add(1)
		return
	}
	defer ws.CloseNow()

	// Read welcome
	_, data, err := ws.Read(ctx)
	if err != nil {
		s.errors.Add(1)
		return
	}

	var welcome map[string]interface{}
	json.Unmarshal(data, &welcome)
	s.connected.Add(1)

	// Join group
	joinFrame := map[string]interface{}{
		"type":  "group.join",
		"hub":   "loadtest",
		"group": group,
	}
	joinData, _ := json.Marshal(joinFrame)
	ws.Write(ctx, websocket.MessageText, joinData)

	// Read goroutine
	go func() {
		for {
			_, _, err := ws.Read(ctx)
			if err != nil {
				return
			}
			s.received.Add(1)
		}
	}()

	// Send messages at the configured rate
	interval := time.Duration(float64(time.Second) / float64(msgRate))
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			ws.Close(websocket.StatusNormalClosure, "test complete")
			s.disconnected.Add(1)
			return
		case <-ticker.C:
			msg := map[string]interface{}{
				"id":    fmt.Sprintf("lt-%d-%d", id, rand.Int()),
				"type":  "group.send",
				"hub":   "loadtest",
				"group": group,
				"data":  map[string]interface{}{"ts": time.Now().UnixNano(), "client": id},
			}
			msgData, _ := json.Marshal(msg)
			if err := ws.Write(ctx, websocket.MessageText, msgData); err != nil {
				s.errors.Add(1)
				return
			}
			s.sent.Add(1)
		}
	}
}

func printStats(s *stats) {
	log.Printf("  Connected: %d | Disconnected: %d | Sent: %d | Received: %d | Errors: %d",
		s.connected.Load(),
		s.disconnected.Load(),
		s.sent.Load(),
		s.received.Load(),
		s.errors.Load(),
	)
}
