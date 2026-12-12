package chat

import (
	"slices"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/subagent"
)

// Option configures a [Chat] at construction. Options are applied in order, so
// a later one may replace what an earlier one registered.
type Option func(*Chat)

// WithCommand registers a slash command, replacing any command already
// registered under the same name — including the built-in /help and /exit.
func WithCommand(cmd command.Command) Option {
	return func(c *Chat) { c.register(cmd) }
}

// WithModelCommand registers /model, which lists models or switches the agent
// to one of them. The agent's model when the option is applied is added first
// when models does not list it, so an empty models offers only that model.
func WithModelCommand(models []string) Option {
	return func(c *Chat) {
		c.register(command.Model(c.model, withModel(models, c.model.ModelInfo().Name)))
	}
}

func withModel(models []string, model string) []string {
	if slices.Contains(models, model) {
		return slices.Clone(models)
	}

	return append([]string{model}, models...)
}

// WithEffortCommand registers /effort, which lists the reasoning effort levels
// the current model accepts or switches to one.
func WithEffortCommand() Option {
	return func(c *Chat) { c.register(command.Effort(c.model)) }
}

// WithCompactCommand registers /compact, which forces context compaction.
func WithCompactCommand() Option { return WithCommand(command.Compact()) }

// WithClearCommand registers /clear, which resets the conversation.
func WithClearCommand() Option { return WithCommand(command.Clear()) }

// WithMCP registers /mcp, which lists the MCP servers mgr knows about and
// toggles them at runtime.
func WithMCP(mgr command.MCPController) Option {
	return WithCommand(command.MCP(mgr))
}

// WithSkills registers /skills, which lists the skills in coll.
func WithSkills(coll command.SkillCatalog) Option {
	return WithCommand(command.Skills(coll))
}

// WithSkillCommand registers /name, which sends its input to the agent as a
// user turn, exactly as typed, so the agent can pick up the skill. /help and
// completion show description.
func WithSkillCommand(name, description string) Option {
	return WithCommand(skillCommand{name: name, description: description})
}

// WithSubagents shows the work of mgr's running sub-agent in
// [Progress].Subagent. It replaces the [subagent.Feedback] set on mgr. A nil
// mgr does nothing.
func WithSubagents(mgr *subagent.Manager) Option {
	return func(c *Chat) {
		if mgr == nil {
			return
		}
		mgr.SetFeedback(subagentFeedback{c})
	}
}

// WithDefaultCommands registers every built-in command that needs no external
// dependency: /effort, /compact and /clear. /model takes its list of models, and
// /mcp and /skills take a collaborator, so they have their own options.
func WithDefaultCommands() Option {
	return func(c *Chat) {
		for _, opt := range []Option{
			WithEffortCommand(),
			WithCompactCommand(),
			WithClearCommand(),
		} {
			opt(c)
		}
	}
}

// WithTelemetryFormatter replaces the formatter that renders the per-turn
// telemetry line. Returning an empty string suppresses the line. A nil f keeps
// the default formatter.
func WithTelemetryFormatter(f TelemetryFormatter) Option {
	return func(c *Chat) {
		if f != nil {
			c.telemetryFmt = f
		}
	}
}

// WithStatusFormatter replaces the formatter that renders the status line a
// front-end shows below the input. A nil f keeps the default formatter.
func WithStatusFormatter(f StatusFormatter) Option {
	return func(c *Chat) {
		if f != nil {
			c.statusFmt = f
		}
	}
}
