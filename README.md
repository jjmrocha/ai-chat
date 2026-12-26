# ai-chat

[![Go Reference](https://pkg.go.dev/badge/github.com/jjmrocha/ai-chat.svg)](https://pkg.go.dev/github.com/jjmrocha/ai-chat)
![Go](https://img.shields.io/badge/go-1.27.5%2B-00ADD8?logo=go)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

ai-chat is a Go library that puts your agent in a terminal chat, with slash commands, a
message queue and a live view of the tools it runs. You build the agent with
[ai-toolkit](https://github.com/jjmrocha/ai-toolkit), on a model from OpenRouter, Anthropic,
Ollama or llama.cpp.

![A terminal chat. The agent calls two tools, answers with highlighted Go code, and the list of slash commands is open.](docs/demo.svg)

I built it for my own agents: [joe](https://github.com/jjmrocha/joe), a coding agent, and
[warren](https://github.com/jjmrocha/warren), a financial analyst. It follows my own
preferences, so choose a more mature library if you need Windows, your own colors or a stable
API. ai-chat is still at v0, and a new release can change the API.

## What it is like to use

The conversation is printed into the terminal like the output of any other program. You
scroll, search and copy it as usual, and it is still there after you quit. Only the last few
rows are redrawn, for the input, the status line and the tool that is running.

Each tool call stays in the conversation with its arguments, its result and the time it took.
A long result appears as its size. A line after each turn sums up the work: in the picture, the
agent made 2 tool calls, the model worked for 5 seconds, and 86% of the last prompt came from
the cache.

You can send the next message while the agent still works on the current one. It waits in a
queue, and `Esc` stops the running turn and clears that queue. Type `/` and the matching
commands appear above the input.

## Quick start

If you already have an ai-toolkit agent, the chat takes three calls:

```go
core := chat.New("CHAT", agt, chat.WithDefaultCommands())
agt.StartSession(session)

return ui.Run(ctx, core)
```

Keep them in this order. If the session starts before `chat.New`, a resumed conversation does
not appear in the chat. Use one agent per chat, because `New` replaces the agent's
`agent.Feedback`.

To start from an empty folder, you need [Ollama](https://ollama.com) and Go 1.27.5 or newer,
on Linux or macOS. Save this program as `main.go`. It gives a local model the ai-toolkit tools
for the date, the time and the time zone.

```go
package main

import (
	"context"
	"log"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/ui"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/tools"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	model, err := llm.New(llm.Config{Provider: llm.ProviderOllama})
	if err != nil {
		return err
	}

	toolBox := tools.NewToolBox()

	datePack, err := packs.DateTools(toolBox)
	if err != nil {
		return err
	}
	defer datePack.Close()

	agentCfg := agent.Config{
		Model:         "qwen3:8b",
		MaxIterations: 10,
	}

	agt, err := agent.New(ctx, agentCfg, model)
	if err != nil {
		return err
	}
	defer agt.Close()

	core := chat.New("CHAT", agt, chat.WithDefaultCommands())

	session := agent.SessionConfig{
		Prompt:  "You are a helpful assistant. Answer in Markdown.",
		ToolBox: toolBox,
	}
	agt.StartSession(session)

	return ui.Run(ctx, core)
}
```

Then run it, and ask what time it is:

```bash
ollama pull qwen3:8b
go mod init mychat
go get github.com/jjmrocha/ai-chat
go mod tidy
go run .
```

The picture at the top shows the same tools with a larger model. On Windows, the program does
not compile, because ai-toolkit depends on Unix process signals.

`ui.Run` closes the chat before it returns. It returns nil when the user quits, and an error
when `ctx` is cancelled or the terminal fails.

## Slash commands

`/help` and `/exit` are always there. You choose the others with options of `chat.New`.

| Option | Command | What it does |
| --- | --- | --- |
| `WithModelCommand(models)` | `/model [name]` | Lists the models, or switches to one |
| `WithEffortCommand()` | `/effort [level]` | Lists the reasoning efforts that the model accepts, or switches to one |
| `WithCompactCommand()` | `/compact` | Summarizes the older turns |
| `WithClearCommand()` | `/clear` | Starts a new conversation |
| `WithMCP(mgr)` | `/mcp [on\|off] [name]` | Lists the MCP servers, or starts or stops one |
| `WithSkills(coll)` | `/skills` | Lists the skills |
| `WithSkillCommand(name, desc)` | `/name [text]` | Sends the input to the agent as typed, and the agent loads the skill |

`WithDefaultCommands()` adds `/effort`, `/compact` and `/clear` together. If only one MCP
server is registered, `/mcp on` and `/mcp off` need no name.

Input that starts with `/` but names no command, such as a file path, goes to the agent as a
normal message.

### Write your own command

A command is a type with three methods. This one adds `/log`, which shows the last five
commits:

```go
type logCmd struct{}

func (logCmd) Name() string { return "log" }

func (logCmd) Help() string { return "Show the last commits" }

func (logCmd) Run(ctx command.Context, args string) error {
	out, err := exec.CommandContext(ctx.Context(), "git", "log", "--oneline", "-5").Output()
	if err != nil {
		return err
	}

	ctx.Info(string(out))
	return nil
}
```

Register it with `chat.WithCommand(logCmd{})`. A command with the name of an existing one
replaces it, and that includes `/help` and `/exit`.

Commands and turns share the queue, so a slow `Run` delays everything behind it. Pass
`ctx.Context()` to everything that `Run` waits for, as `/log` does, so that `Esc` can stop it.
When `Run` returns an error, the chat shows `Error: …`, or `Cancelled.` if the user stopped
the command.

`ctx.Clear` starts a new conversation, and `ctx.Compact` summarizes the older turns. If your
command needs anything else, pass it when you create the command. To show arguments in
`/help`, also implement `command.Argumented`.

## Keys

| Key | What it does |
| --- | --- |
| `Enter` | Sends the input |
| `Shift+Enter`, `Alt+Enter` or `Ctrl+J` | Adds a line |
| `↑` / `↓` | Shows the previous or next input, from the first or last row of the input |
| `Esc` | Stops the running turn or command, and clears the queue |
| `Ctrl+C` | Quits |

While the command list is open, `↑` and `↓` select a command, `Enter` runs it, `Tab` fills it
in and `Esc` closes the list.

Lines that are already printed keep their width when you resize the window. The colors come
from your terminal's theme, and ai-chat has no setting for them.

## A spinner while your program starts

Starting a few MCP servers can take some seconds. `StartWaiting` shows a spinner and a
message until you call `Stop`:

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

`Println` prints a line above the spinner. `Stop` erases the spinner, so call it before you
print anything else or call `Run`. While the spinner is visible, key presses are discarded,
except `Ctrl+C`, which interrupts your program as usual. When standard output is not a
terminal, there is no spinner, and `Println` writes to standard output.

The message is printed as you give it, so use one line of text that you trust.

## Use it without a terminal

The `chat` package does not depend on the UI. A script or a test can send input and read the
transcript:

```go
core := chat.New("CHAT", agt)
defer core.Close()

agt.StartSession(session)

core.Submit("hello")
core.Wait()

lines, _ := core.Next(chat.Cursor{})
for _, line := range lines {
	fmt.Println(line.Text)
}
```

`Next` returns the lines added since a cursor, and the cursor for the next call. The zero
`Cursor` starts at the first line after the last `/clear`. A program that runs for a long
time can set an observer with `SetObserver`, and read the new lines when something changes.
`Close` cancels the running work and waits for it to stop.

## Change the status line

By default, the status line shows the model, the context use and the token count, and also the
effort when it is not `off`. `WithStatusFormatter` replaces all of it with your own text:

```go
chat.WithStatusFormatter(func(info chat.StatusInfo) string {
	return fmt.Sprintf("%s, %.0f%% of the context", info.Model, info.ContextPercent)
})
```

`WithSubagents(manager)` adds the number of running sub-agents, also when it is zero, and their
token count while they run. It replaces the `subagent.Feedback` of the manager.

`WithTelemetryFormatter` changes the line after each turn. To add to the default line, call
`DefaultTelemetryFormatter` from your formatter.

The full API of the three packages, `chat`, `command` and `ui`, is on
[pkg.go.dev](https://pkg.go.dev/github.com/jjmrocha/ai-chat).

## Security

The MCP servers and skill scripts that you register run with your program's access to the
filesystem. They get a filtered environment, but they can still read credential files on
disk. Take MCP commands and skill folders from your own configuration, never from untrusted
input.

ai-chat removes escape sequences and control characters from model and tool output, so that
output cannot change the clipboard or the window title. A Markdown link in a reply is
clickable and can point anywhere, so the UI also shows its URL.

## License

MIT, see [LICENSE](LICENSE).
