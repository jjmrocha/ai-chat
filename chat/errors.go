package chat

import (
	"context"
	"errors"
)

var errCancelled = errors.New("cancelled by user")

func cancelledByUser(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errCancelled)
}

// HTTP/1 requests fail with the cancel cause. HTTP/2 requests and retries fail
// with context.Canceled.
func isCancellation(err error) bool {
	return errors.Is(err, errCancelled) || errors.Is(err, context.Canceled)
}
