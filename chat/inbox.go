package chat

import (
	"context"
	"sync"

	"github.com/jjmrocha/go-algo/queue"
)

type inbox struct {
	run     func(ctx context.Context, text string)
	drained func()

	mu     sync.Mutex
	closed bool
	items  *queue.Queue[string]
	idle   chan struct{}
	ctx    context.Context
	cancel context.CancelCauseFunc
}

func newInbox(run func(ctx context.Context, text string), drained func()) *inbox {
	idle := make(chan struct{})
	close(idle)
	return &inbox{run: run, drained: drained, items: queue.New[string](), idle: idle}
}

func (b *inbox) push(text string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case b.closed:
	case b.busy():
		b.items.Enqueue(text)
	default:
		b.idle = make(chan struct{})
		b.arm()
		go b.work(b.ctx, text, b.idle)
	}
}

func (b *inbox) work(ctx context.Context, text string, idle chan struct{}) {
	defer close(idle)
	for ok := true; ok; text, ctx, ok = b.next() {
		b.run(ctx, text)
	}
	b.drained()
}

func (b *inbox) next() (string, context.Context, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cancel(nil)
	text, ok := b.items.Dequeue()
	if !ok {
		b.ctx = nil
		return "", nil, false
	}
	b.arm()
	return text, b.ctx, true
}

func (b *inbox) arm() {
	b.ctx, b.cancel = context.WithCancelCause(context.Background())
}

func (b *inbox) busy() bool { return b.ctx != nil }

func (b *inbox) cancelAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = queue.New[string]()
	if b.busy() {
		b.cancel(errCancelled)
	}
}

func (b *inbox) close() {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	b.cancelAll()
}

func (b *inbox) wait() {
	b.mu.Lock()
	idle := b.idle
	b.mu.Unlock()
	<-idle
}

func (b *inbox) state() (busy, queued, cancelling bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.busy(), !b.items.Empty(), b.busy() && cancelledByUser(b.ctx)
}
