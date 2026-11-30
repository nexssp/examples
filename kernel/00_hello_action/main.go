package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/nexssp/kernel/action"
	"github.com/nexssp/kernel/xerr"
)

// The smallest possible Nexss program: register one typed action, call it.
// Everything else in kernel/ is this same shape with more middleware added.

func main() {
	greet := action.New("greet.hello", func(_ context.Context, name string) (string, error) {
		if name == "" {
			// Typed errors carry a kind; middleware and callers branch on it.
			return "", xerr.BadRequest("name is required")
		}
		return fmt.Sprintf("Hello, %s!", name), nil
	}).Build()

	res, err := greet.Do(context.Background(), "Nexss")
	if err != nil {
		panic(err)
	}
	fmt.Println(res)

	// The typed error path: names are validated by the action itself,
	// and the error is returned, never panicked over.
	if _, err := greet.Do(context.Background(), ""); err != nil {
		var badRequest *xerr.AppError
		if errors.As(err, &badRequest) {
			fmt.Printf("rejected with kind %q: %s\n", badRequest.Kind, badRequest)
		}
	}
}
