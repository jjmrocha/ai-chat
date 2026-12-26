package chat

import (
	"slices"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/subagent"
)

// Option configures a [Chat]. Pass options to [New].
type Option func(*Chat)

// WithCommand registers cmd. It replaces a command with the same name, including
// /help and /exit.
func WithCommand(cmd command.Command) Option {
	return func(c *Chat) { c.register(cmd) }
}

// WithModelCommand registers /model, which lists models or switches to one of
// them. If models does not contain the agent's current model, that model is added
// at the start of the list.
func WithModelCommand(models []string) Option {
	return func(c *Chat) {
		c.register(command.Model(c.agent, withModel(models, c.agent.ModelInfo().Name)))
	}
}

func withModel(models []string, model string) []string {
	if slices.Contains(models, model) {
		return slices.Clone(models)
	}

	return append([]string{model}, models...)
}

// WithEffortCommand registers /effort, which lists the reasoning efforts that the
// current model accepts, or switches to one of them.
func WithEffortCommand() Option {
	return func(c *Chat) { c.register(command.Effort(c.agent)) }
}

// WithCompactCommand registers /compact, which summarizes the older turns.
func WithCompactCommand() Option { return WithCommand(command.Compact()) }

// WithClearCommand registers /clear, which starts a new conversation.
func WithClearCommand() Option { return WithCommand(command.Clear()) }

// WithMCP registers /mcp, which lists, starts and stops the MCP servers of mgr.
// mgr must not be nil.
func WithMCP(mgr command.MCPController) Option {
	return WithCommand(command.MCP(mgr))
}

// WithSkills registers /skills, which lists the skills in coll. coll must not be
// nil.
func WithSkills(coll command.SkillCatalog) Option {
	return WithCommand(command.Skills(coll))
}

// WithSkillCommand registers /name for a skill. The input goes to the agent as
// typed, and the agent loads the skill. /help shows description.
func WithSkillCommand(name, description string) Option {
	return WithCommand(skillCommand{name: name, description: description})
}

// WithSubagents shows the number of running sub-agents of mgr in the status line,
// also when it is zero. A formatter set with [WithStatusFormatter] gets this text
// in [StatusInfo].Subagents.
//
// WithSubagents replaces the [subagent.Feedback] of mgr. If mgr is nil, it does
// nothing.
func WithSubagents(mgr *subagent.Manager) Option {
	return func(c *Chat) {
		if mgr == nil {
			return
		}
		c.subagents = make(subagentRuns)
		mgr.SetFeedback(subagentFeedback{c})
	}
}

// WithDefaultCommands registers /effort, /compact and /clear.
func WithDefaultCommands() Option {
	return func(c *Chat) {
		WithEffortCommand()(c)
		WithCompactCommand()(c)
		WithClearCommand()(c)
	}
}

// WithTelemetryFormatter sets the formatter of the line shown after each turn. A
// nil f keeps [DefaultTelemetryFormatter].
func WithTelemetryFormatter(f TelemetryFormatter) Option {
	return func(c *Chat) {
		if f != nil {
			c.telemetryFmt = f
		}
	}
}

// WithStatusFormatter sets the formatter of the status line. A nil f keeps the
// default.
func WithStatusFormatter(f StatusFormatter) Option {
	return func(c *Chat) {
		if f != nil {
			c.statusFmt = f
		}
	}
}
