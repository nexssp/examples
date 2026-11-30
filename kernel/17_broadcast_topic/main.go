package main

import (
	"fmt"

	"github.com/nexssp/kernel/broadcast"
)

// broadcast.Topic is a multi-consumer ring buffer for state snapshots.
// Every consumer owns a private Cursor and reads independently; a consumer
// that falls behind by more than the ring capacity is fast-forwarded to the
// oldest surviving snapshot. Slow readers never block writers, and readers
// never unblock into stale or torn data. Publish is safe for concurrent
// callers -- the topic serializes writers -- but a single publisher keeps
// this example's output deterministic.

type Quote struct {
	Symbol string
	Price  float64
}

func main() {
	const (
		publishes = 20
		capacity  = 8
	)

	topic := broadcast.NewTopic[Quote](capacity) // power-of-two capacity
	if topic == nil {
		panic("topic allocation rejected")
	}

	for i := 0; i < publishes; i++ {
		topic.Publish(Quote{Symbol: "USD/EUR", Price: float64(10000+i) / 10000})
	}
	fmt.Printf("📡 published %d quotes into a capacity-%d snapshot ring\n", publishes, capacity)

	// A consumer that starts from a zero-value Cursor after 20 publishes
	// lapped the ring: it is fast-forwarded to the oldest surviving 8.
	var consumer broadcast.Cursor
	buf := make([]Quote, capacity)
	caught := 0
	for {
		n := topic.Read(&consumer, buf)
		if n == 0 {
			break
		}
		caught += n
	}

	fmt.Printf("🐢 consumer caught %d quotes -- the %d freshest snapshots:\n", caught, caught)
	for _, q := range buf[:caught] {
		fmt.Printf("   %s %.4f\n", q.Symbol, q.Price)
	}
	fmt.Println("🛡️  12 stale publishes skipped: fast-forwarded, not replayed, never torn")
}
