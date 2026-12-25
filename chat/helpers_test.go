package chat

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
)

type mockedAgentBackend struct {
	mu                 sync.Mutex
	processFunc        func(ctx context.Context, input string) (*agent.Response, error)
	compactContextFunc func(ctx context.Context) (bool, error)
	resetSessionFunc   func() error
	messages           []llm.Message
	info               llm.ModelInfo
	effort             llm.Effort

	changing chan struct{}
	release  chan struct{}

	processed []string
}

func (m *mockedAgentBackend) Process(ctx context.Context, input string) (*agent.Response, error) {
	m.mu.Lock()
	m.processed = append(m.processed, input)
	fn := m.processFunc
	m.mu.Unlock()
	if fn == nil {
		return &agent.Response{Content: "reply"}, nil
	}
	return fn(ctx, input)
}

func (m *mockedAgentBackend) CompactContext(ctx context.Context) (bool, error) {
	if m.compactContextFunc == nil {
		return true, nil
	}
	return m.compactContextFunc(ctx)
}

func (m *mockedAgentBackend) ResetSession() error {
	if m.resetSessionFunc == nil {
		return nil
	}
	return m.resetSessionFunc()
}

func (m *mockedAgentBackend) Messages() []llm.Message {
	return m.messages
}

func (m *mockedAgentBackend) inputs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.processed...)
}

func (m *mockedAgentBackend) ModelInfo() *llm.ModelInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	info := m.info
	return &info
}

func (m *mockedAgentBackend) Effort() llm.Effort {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.effort
}

func (m *mockedAgentBackend) ChangeModel(ctx context.Context, model string) (*llm.ModelInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.changing != nil {
		m.changing <- struct{}{}
		select {
		case <-m.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	m.info.Name = model
	info := m.info
	return &info, nil
}

func (m *mockedAgentBackend) ChangeEffort(e llm.Effort) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.effort = e
	return nil
}

func blockedBackend() (backend *mockedAgentBackend, started <-chan bool, release chan struct{}) {
	running := make(chan bool, 1)
	release = make(chan struct{})
	backend = &mockedAgentBackend{
		processFunc: func(ctx context.Context, _ string) (*agent.Response, error) {
			running <- true
			<-release
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return &agent.Response{Content: "reply"}, nil
		},
	}
	return backend, running, release
}

type blockingCommand struct {
	started chan bool
	release chan struct{}
}

func newBlockingCommand() blockingCommand {
	return blockingCommand{started: make(chan bool, 1), release: make(chan struct{})}
}

func (blockingCommand) Name() string { return "hold" }
func (blockingCommand) Help() string { return "block" }
func (b blockingCommand) Run(ctx command.Context, _ string) error {
	b.started <- true
	select {
	case <-b.release:
		return nil
	case <-ctx.Context().Done():
		return ctx.Context().Err()
	}
}

type mockedObserver struct {
	mu          sync.Mutex
	changes     int
	quits       int
	changedFunc func()
	quitFunc    func()
}

func (m *mockedObserver) Changed() {
	m.mu.Lock()
	m.changes++
	fn := m.changedFunc
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (m *mockedObserver) Quit() {
	m.mu.Lock()
	m.quits++
	fn := m.quitFunc
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (m *mockedObserver) quitCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.quits
}

func newTestChat(t *testing.T, backend *mockedAgentBackend, opts ...Option) (*Chat, *mockedObserver) {
	t.Helper()
	c := newChat("TEST", backend, opts...)
	c.now = newFakeClock().current
	obs := &mockedObserver{}
	c.SetObserver(obs)
	return c, obs
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
}

func (f *fakeClock) current() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	f.mu.Unlock()
}

func transcript(c *Chat) []Line {
	lines, _ := c.Next(Cursor{})
	return lines
}
