# ai-chat

[![Go Reference](https://pkg.go.dev/badge/github.com/jjmrocha/ai-chat.svg)](https://pkg.go.dev/github.com/jjmrocha/ai-chat)
![Go](https://img.shields.io/badge/go-1.27.1%2B-00ADD8?logo=go)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

ai-chat turns an [ai-toolkit](https://github.com/jjmrocha/ai-toolkit) agent into a
terminal chat program with slash commands.

I built this library for my own agents, and it follows my own preferences.
More mature libraries exist. If this one fits your needs, use it.

```bash
go get github.com/jjmrocha/ai-chat
```

## Highlights

- The UI draws inline, so the conversation goes into the terminal's own scrollback.
- Built-in slash commands switch the model and the effort, compact the context, and manage MCP servers and skills. You can add your own commands.
- Messages that you send while the agent works wait in a queue, and `Esc` stops the running turn and clears that queue.
- While a sub-agent runs, a row under the thinking line shows its tool calls, its token count and how many tokens came from cache.
- A waiting line shows a spinner and a message while your program starts.
- The core has no terminal dependency, so a test or a script can drive it.
- Model and tool output cannot send escape sequences to your terminal.

## Quick start

A terminal chat agent on a local Ollama model:

```go
func run(ctx context.Context) error {
	modelCfg := llm.Config{
		Provider: llm.ProviderOllama,
	}

	model, err := llm.New(modelCfg)
	if err != nil {
		return err
	}

	agentCfg := agent.Config{
		Model:         "qwen3:8b",
		MaxIterations: 10,
	}

	agt, err := agent.New(ctx, agentCfg, model)
	if err != nil {
		return err
	}
	defer agt.Close()

	core := chat.New("CHAT", agt,
		chat.WithDefaultCommands(),
		chat.WithModelCommand([]string{"qwen3:8b", "llama3.2"}),
	)

	session := agent.SessionConfig{Prompt: "You are a helpful assistant."}
	agt.StartSession(session)

	return ui.Run(ctx, core)
}
```

The agent holds the model and the effort, so `/model`, `/effort` and the status line work
on the agent. Call `chat.New` before `StartSession`: the agent reports a resumed session
only to the chat that exists when the session starts.

[joe](https://github.com/jjmrocha/joe), a coding agent, and
[warren](https://github.com/jjmrocha/warren), a financial analyst, are built this way.

## Packages

| Package | What it does |
| --- | --- |
| [`chat`](#chat) | The headless core: transcript, input queue, commands and progress |
| [`command`](#command) | The slash-command interface and the built-in commands |
| [`ui`](#ui) | The terminal UI that shows a `chat.Chat`, and a waiting line for slow work before it |

The full API reference is on
[pkg.go.dev](https://pkg.go.dev/github.com/jjmrocha/ai-chat).

### `chat`

```go
core := chat.New("CHAT", agt,
	chat.WithDefaultCommands(),
	chat.WithModelCommand(models),
	chat.WithMCP(mcpManager),
	chat.WithSkills(collection),
	chat.WithSkillCommand("git-release", "Draft release notes"),
	chat.WithSubagents(subagentManager),
)
```

`New` installs the chat as the agent's `agent.Feedback`, so give each chat its own agent.
`WithSubagents` does the same on the sub-agent manager and replaces any feedback that
was set there.

`Submit` returns at once. Turns and commands then run one at a time, in the order they
arrived. `Cancel` stops the one that is running and drops everything still in the queue.

The status line comes from a copy of the model details that the core keeps and
refreshes after every command. Because of that copy, the status line keeps drawing
while `/model` waits for the provider. `WithStatusFormatter` changes how the status line
looks, and `WithTelemetryFormatter` changes the line printed after each turn. A nil
formatter keeps the default. To add to the default line instead of replacing it, call
`DefaultTelemetryFormatter` from your formatter.

Before the core stores any text, it removes escape sequences and control characters,
except newlines and tabs.

To use the chat without a terminal, submit the input, wait for it to finish and read the
transcript:

```go
core := chat.New("CHAT", agt)
agt.StartSession(session)

core.Submit("hello")
core.Wait()

lines, _ := core.Next(chat.Cursor{})
for _, line := range lines {
	fmt.Println(line.Text)
}
```

`Wait` returns once every turn and command submitted so far has finished. `Next` returns
the lines added since a cursor, and the zero `Cursor` is the start of the transcript. A
long-running program can install an `Observer` with `SetObserver` to hear about each new
line instead. Call `Close` at the end: it cancels the running work and waits for it to
stop.

### `command`

| Option | Command | What it does |
| --- | --- | --- |
| *(always)* | `/help` | Lists every registered command |
| *(always)* | `/exit` | Quits |
| `WithModelCommand(models)` | `/model [name]` | Lists the models, or changes to one of them |
| `WithDefaultCommands` | `/effort [level]` | Lists the effort levels (`off`, `low`, `medium`, `max`), or changes to one. A model that cannot stop reasoning has no `off` |
| `WithDefaultCommands` | `/compact` | Summarizes the older turns now |
| `WithDefaultCommands` | `/clear` | Starts a new conversation |
| `WithMCP(mgr)` | `/mcp [on\|off] [name]` | Lists the MCP servers, or starts or stops one |
| `WithSkills(coll)` | `/skills` | Lists the skills |
| `WithSkillCommand(name, desc)` | `/name [text]` | Sends the input, as typed, to the agent |

`WithDefaultCommands` adds `/effort`, `/compact` and `/clear`. To add only one of them,
use `WithEffortCommand`, `WithCompactCommand` or `WithClearCommand`. `WithModelCommand`
takes the models that `/model` offers. It adds the agent's model first when the list does
not have it. With only one MCP server registered, `/mcp on` and `/mcp off` need no
server name.

A skill command runs no code of its own. The agent gets the input as typed, for example
`/git-release v1.2`, and loads the skill itself.

To add your own command, implement `command.Command`:

```go
type pingCmd struct{}

func (pingCmd) Name() string { return "ping" }

func (pingCmd) Help() string { return "Reply with pong" }

func (pingCmd) Run(ctx command.Context, args string) {
	ctx.Info("pong " + args)
}
```

```go
core := chat.New("CHAT", agt, chat.WithCommand(pingCmd{}))
```

`Help` returns only the description, and `/help` adds the name and aligns the columns.
To show arguments in `/help`, also implement `command.Argumented`, and declare `Args` on
the same receiver type that you register.

Through `command.Context`, a command can write to the transcript, reset the session,
compact the context and get a cancellation context. If it needs anything else, pass it
in when you create the command, as `/model`, `/effort`, `/mcp` and `/skills` do. `Run`
holds up the queue until it returns, so pass `ctx.Context()` to everything it waits on
to let `Esc` stop it.

A command registered under an existing name replaces the earlier one, and that includes
`/help` and `/exit`. Input that starts with `/` but names no command goes to the agent
as a normal message.

### `ui`

```go
if err := ui.Run(ctx, core); err != nil {
	return err
}
```

| Key | What it does |
| --- | --- |
| `Enter` | Sends the input |
| `Shift+Enter`, `Alt+Enter` or `Ctrl+J` | Adds a line |
| `↑` / `↓` | Shows the previous or next input, from the first or last line of the input |
| `Esc` | Stops the running turn or command, and clears the queue |
| `Ctrl+C` | Quits |

The UI draws inline and keeps only a few rows at the bottom of the terminal. Finished
lines go into the terminal's scrollback, so you select, copy and scroll them as usual.
Those lines are never drawn again, which means earlier markdown keeps its old width
after you resize the window.

Type `/` at the start of the input to see the matching commands, three at a time. `↑`
and `↓` move the selection, `Enter` runs the selected command, `Tab` fills it in, and
`Esc` closes the list.

The colors are ANSI color indexes, so your terminal's theme decides what they look like.
The palette cannot be changed. Code blocks in replies use the 16 basic ANSI colors, and
code inside bold text or a link loses the outer style.

`Run` installs itself as the core's observer, and it closes the core before it returns,
which happens when the user quits or `ctx` is cancelled.

To show progress before the chat opens, for example while your program starts, use a
waiting line:

```go
wait := ui.StartWaiting(ctx, "Starting the MCP servers…")
defer wait.Stop()

if err := startServers(ctx); err != nil {
	wait.Println("starting the MCP servers: " + err.Error())
}

wait.SetText("Starting the tools…")

// more slow work

wait.Stop()
return ui.Run(ctx, core)
```

The line shows the same spinner as the thinking row, followed by your text, and
`SetText` replaces the text. Text wider than the terminal is cut and ends with `…`. Do
not put a newline in it: ai-chat does not remove escape sequences or control characters
from this text.

`Println` prints a line that stays above the spinner. After `Stop`, or when standard
output is not a terminal, it writes to standard output instead. When standard output is
not a terminal, the waiting line is not drawn at all.

`Stop` erases the line and returns once it is gone. You can call it more than once, and
cancelling `ctx` has the same effect. Call it before you print anything else or call
`Run`. While the line shows, key presses are discarded, except `Ctrl+C`, which erases
the line and then interrupts your program as usual.

## Security

ai-chat runs the MCP servers and skill scripts that you register, with your program's
access to the whole filesystem. `/mcp` starts an MCP server's `Command` without a shell,
and a skill's `skill_execute_file` tool runs the files in the skill folder. Both get a
filtered environment, but they can still read credential files on disk. Take MCP commands
and skill folders from your own configuration, never from untrusted input.

Model and tool output cannot change the clipboard, the window title or the target of a
link, because the core removes escape sequences and control characters from it.

## License

MIT, see [LICENSE](LICENSE).
