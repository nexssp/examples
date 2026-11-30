package main

import (
	"fmt"
	"sync"

	"github.com/nexssp/kernel/ringbuf"
)

// ringbuf.Ring is a cache-line-aligned, lock-free MPMC queue:
//   - every Slot occupies exactly one 64-byte cache line (no false sharing),
//   - Push/Pop/BatchDrain perform zero allocations in steady state,
//   - capacity is always rounded to a power of two and validated against
//     an explicit per-ring memory budget.
//
// Fixed-size slots are the point: 8-byte Payloads, handles, and IDs move
// through hot paths without touching the allocator.

func main() {
	const producers, itemsEach = 4, 250

	ring := ringbuf.New(1024)
	if ring == nil {
		panic("ring allocation rejected")
	}
	fmt.Printf("📡 ring capacity=%d (rounded to power of two), slot=64B\n", ring.Cap())

	var wg sync.WaitGroup
	for p := 0; p < producers; p++ {
		wg.Add(1)
		go func(producerID int) {
			defer wg.Done()
			for i := 0; i < itemsEach; i++ {
				s := ringbuf.Slot{
					Timestamp: int64(producerID),
					A:         int64(i),
				}
				copy(s.ID[:], fmt.Sprintf("p%d-%d", producerID, i))
				s.Status = uint16(i % 100)
				for !ring.Push(&s) {
					// Full ring: spin until the consumer makes room.
					// A real service would block, drop, or shed load here.
				}
			}
		}(p)
	}

	// Single consumer drains in batches: one syscall-shaped pass,
	// one lock-free sweep, zero locks.
	drained := 0
	batch := make([]ringbuf.Slot, 256)
	seen := map[string]bool{}
	for drained < producers*itemsEach {
		n := ring.BatchDrain(batch)
		for i := 0; i < n; i++ {
			key := string(batch[i].ID[:])
			if seen[key] {
				fmt.Println("❌ duplicate delivery:", key)
			}
			seen[key] = true
		}
		drained += n
	}
	wg.Wait()

	fmt.Printf("✅ delivered=%d unique=%d ring empty=%v (exactly-once under MPMC pressure)\n",
		drained, len(seen), ring.Len() == 0)

	// The memory budget guard: refuse instead of clamp.
	if _, err := ringbuf.NewWithOptions(ringbuf.Options{
		Capacity:          1 << 20, // 1,048,576 slots × 64 B ≈ 64 MiB
		MemoryBudgetBytes: 1 << 20, // ...but only 1 MiB allowed
	}); err != nil {
		fmt.Printf("🛡️  budget guard: 64MiB ring rejected against a 1MiB budget (error, not a clamp)\n")
	}
}
