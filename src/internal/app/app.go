package app

import (
	"context"
	"errors"
)

// Run is the composition root. Implementations are wired here after module contracts are defined.
func Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	<-ctx.Done()
	return nil
}
