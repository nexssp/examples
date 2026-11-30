package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/nexssp/kernel/action"
	"github.com/nexssp/kernel/xerr"
)

// Guarded transitions: an action that may only run from allowed states.
// The state machine wrapper checks the entity's current state against the
// Allow(...) graph before the handler runs, and rejects invalid moves with
// a conflict error -- the entity is never silently mutated.

type Order struct {
	ID    string
	State string
}

func (o *Order) GetState() string  { return o.State }
func (o *Order) SetState(s string) { o.State = s }

func main() {
	// "pending" or "failed" orders may be paid; "shipped" may not.
	charge := action.NewStateMachine("order.pay", func(_ context.Context, o *Order) (*Order, error) {
		o.SetState("paid")
		return o, nil
	}).
		Allow("pending", "paid").
		Allow("failed", "paid").
		Build()

	// 1. A legal transition: pending -> paid.
	o1 := &Order{ID: "ord-101", State: "pending"}
	if _, err := charge.Do(context.Background(), o1); err != nil {
		panic(err)
	}
	fmt.Printf("✅ %s: pending -> %s\n", o1.ID, o1.State)

	// 2. An illegal transition: shipped -> paid is not in the Allow graph.
	o2 := &Order{ID: "ord-102", State: "shipped"}
	_, err := charge.Do(context.Background(), o2)

	var conflict *xerr.AppError
	switch {
	case err == nil:
		panic("expected a conflict error")
	case errors.As(err, &conflict) && conflict.Kind == xerr.KindConflict:
		fmt.Printf("⛔ %s: rejected, state still %q (entity untouched)\n", o2.ID, o2.State)
	default:
		panic(err)
	}
}
