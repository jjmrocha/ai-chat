package chat

import (
	"context"
	"errors"
)

var errCancelled = errors.New("cancelled by user")

func cancelledByUser(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errCancelled)
}

// A cancelled HTTP/1 request fails with the cancel cause. An HTTP/2 request, or
// the wait before a retry, fails with context.Canceled.
func isCancellation(err error) bool {
	return errors.Is(err, errCancelled) || errors.Is(err, context.Canceled)
}
