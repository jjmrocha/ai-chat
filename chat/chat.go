package chat

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/treemap"
)

type agentBackend interface {
	command.ModelSwitcher
	command.EffortSwitcher
	Effort() llm.Effort
	Process(ctx context.Context, input string) (*agent.Response, error)
	CompactContext(ctx context.Context) error
	ResetSession() error
	Messages() []llm.Message
}

// Chat is one conversation with an agent. Create it with [New] and show it with
// ui.Run.
//
// All methods are safe for concurrent use. Commands must not call [Chat.Wait] or
// [Chat.Close], because both wait for the running command.
type Chat struct {
	name  string
	agent agentBackend

	commands     *treemap.Map[string, command.Command]
	telemetryFmt TelemetryFormatter
	statusFmt    StatusFormatter
	now          func() time.Time

	inbox *inbox

	mu             sync.Mutex
	closed         bool
	transcript     []Line
	epoch          uint64
	observer       Observer
	runningTools   []toolCall
	pendingCommand string
	stageStart     time.Time
	subagents      subagentRuns
	lastTokens     int
	modelInfo      llm.ModelInfo
	effort         llm.Effort
}

// New creates a Chat that drives ag and applies opts in order. The front-end
// shows name in its title bar; name may be empty.
//
// /help and /exit are always registered. Options such as [WithDefaultCommands]
// and [WithCommand] add the other commands.
//
// New replaces the [agent.Feedback] of ag, so use one agent per Chat. Call New
// before you start the agent's session: otherwise a resumed conversation does not
// appear in the transcript.
func New(name string, ag *agent.Agent, opts ...Option) *Chat {
	c := newChat(name, ag, opts...)
	ag.SetFeedback(agentFeedback{c})
	return c
}

func newChat(name string, ag agentBackend, opts ...Option) *Chat {
	c := &Chat{
		name:         name,
		agent:        ag,
		commands:     treemap.New[string, command.Command](strings.Compare),
		telemetryFmt: DefaultTelemetryFormatter,
		statusFmt:    defaultStatusFormatter,
		now:          time.Now,
		inbox:        newInbox(),
		subagents:    make(subagentRuns),
	}
	c.refreshModel()
	c.register(command.Help(c))
	c.register(command.Exit(commandContext{c: c}))
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Close cancels the running turn or command, discards queued input, removes the
// observer and waits for the work to stop. After Close, the transcript stays
// readable and [Chat.Submit] does nothing. You can call Close more than once.
// ui.Run calls it before it returns.
func (c *Chat) Close() {
	c.mu.Lock()
	c.closed = true
	c.observer = nil
	c.mu.Unlock()

	c.inbox.cancelAll()
	c.Wait()
}

func (c *Chat) register(cmd command.Command) {
	c.commands.Put(cmd.Name(), cmd)
}

// Name returns the name given to [New].
func (c *Chat) Name() string { return c.name }

// Commands returns every registered command, sorted by name.
func (c *Chat) Commands() []command.Command {
	return c.commands.ToList()
}
