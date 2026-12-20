package db

import (
	"context"
	"strings"
	"time"
)

// retryOnBusy retries a write that lost a short SQLite lock race (background
// enrichment / thumbnail jobs holding the write lock). Busy timeouts surface as
// "database is locked"; a brief backoff clears it in practice.
func retryOnBusy(ctx context.Context, fn func() error) error {
	delay := 100 * time.Millisecond
	var err error
	for i := 0; i < 4; i++ {
		err = fn()
		if err == nil || !strings.Contains(err.Error(), "database is locked") {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(delay):
		}
		delay *= 3
	}
	return err
}
