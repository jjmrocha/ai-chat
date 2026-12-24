# ai-chat

[![Go Reference](https://pkg.go.dev/badge/github.com/jjmrocha/ai-chat.svg)](https://pkg.go.dev/github.com/jjmrocha/ai-chat)
![Go](https://img.shields.io/badge/go-1.27.5%2B-00ADD8?logo=go)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Give your [ai-toolkit](https://github.com/jjmrocha/ai-toolkit) agent a chat in the
terminal, with slash commands, a message queue and a live view of the tools it runs.

![A terminal chat. The agent calls two tools, answers with highlighted Go code, and the list of slash commands is open.](docs/demo.svg)

I built this library for my own agents: [joe](https://github.com/jjmrocha/joe), a coding
agent, and [warren](https://github.com/jjmrocha/warren), a financial analyst. It follows my
own preferences. More mature libraries exist, but if this one fits your needs, use it. It is
still at v0, so a new release can change the API.

## What it is like to use

The conversation is printed into the terminal like the output of any other program, so you
scroll, search and copy it the way you always do. Only the last few rows are redrawn. They
hold the input, the status line and, while the agent works, the name of the running tool and
how long it has taken. When several tools run at the same time, they show how many.

You can write the next message before the agent finishes the current one. It waits in a
queue, and `Esc` stops the running turn and clears that queue. In a program with sub-agents,
the status line shows how many are running and how many tokens they use.

Type `/` and the matching commands appear above the input, as in the picture.

## Quick start

```bash
go get github.com/jjmrocha/ai-chat
ollama pull qwen3:8b
```

You need Go 1.27.5 or newer on Linux or macOS. ai-chat does not compile on Windows, because
ai-toolkit depends on Unix process signals.

This is a complete program. It runs on a local Ollama model and gives it the ai-toolkit tools
for the date, the time and the time zone. The picture above comes from the same program with
a larger model.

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

	core := chat.New("CHAT", agt,
		chat.WithDefaultCommands(),
		chat.WithModelCommand([]string{"qwen3:8b", "llama3.2"}),
	)

	session := agent.SessionConfig{
		Prompt:  "You are a helpful assistant. Answer in Markdown.",
		ToolBox: toolBox,
	}
	agt.StartSession(session)

	return ui.Run(ctx, core)
}
```

Call `chat.New` before `StartSession`, as here. In the other order, a resumed conversation
does not appear in the chat. Use one agent per chat, because `New` replaces the agent's
`agent.Feedback`.

`ui.Run` closes the chat before it returns. It returns nil when the user quits, and an error
when `ctx` is cancelled.

## Slash commands

`/help` and `/exit` are always there. You choose the others with options of `chat.New`.

| Option | Command | What it does |
| --- | --- | --- |
| `WithModelCommand(models)` | `/model [name]` | Lists the models, or switches to one |
| `WithEffortCommand` | `/effort [level]` | Lists the efforts that the model accepts, out of `off`, `low`, `medium` and `max`, or switches to one |
| `WithCompactCommand` | `/compact` | Summarizes the older turns |
| `WithClearCommand` | `/clear` | Starts a new conversation |
| `WithMCP(mgr)` | `/mcp [on\|off] [name]` | Lists the MCP servers, or starts or stops one |
| `WithSkills(coll)` | `/skills` | Lists the skills |
| `WithSkillCommand(name, desc)` | `/name [text]` | Sends the input to the agent as typed, and the agent loads the skill |

`WithDefaultCommands` adds `/effort`, `/compact` and `/clear` together. `WithModelCommand`
also adds the agent's current model when your list does not have it. If only one MCP server is
registered, `/mcp on` and `/mcp off` need no name.

Input that starts with `/` but names no command, such as a file path, goes to the agent as a
normal message.

### Write your own

A command is a type with three methods:

```go
type pingCmd struct{}

func (pingCmd) Name() string { return "ping" }

func (pingCmd) Help() string { return "Reply with pong" }

func (pingCmd) Run(ctx command.Context, args string) error {
	ctx.Info("pong " + args)
	return nil
}
```

Register it with `chat.WithCommand(pingCmd{})`. A command with the name of an existing one
replaces it, and that includes `/help` and `/exit`.

Commands and turns share the queue, so a slow `Run` holds up everything behind it. Pass
`ctx.Context()` to whatever it waits for, and then `Esc` can stop it. When `Run` returns an
error, the chat shows `Error: …`, or `Cancelled.` if the user stopped the command.

Besides `Info`, the context can start a new conversation and compact the current one. If your
command needs anything else, give it to the command when you create it. To show arguments in
`/help`, implement `command.Argumented` too.

## Keys

| Key | What it does |
| --- | --- |
| `Enter` | Sends the input |
| `Shift+Enter`, `Alt+Enter` or `Ctrl+J` | Adds a line |
| `↑` / `↓` | Shows the previous or next input, from the first or last line of the input |
| `Esc` | Stops the running turn or command, and clears the queue |
| `Ctrl+C` | Quits |

While the command list is open, `↑` and `↓` select a command, `Enter` runs it, `Tab` fills it
in and `Esc` closes the list.

Lines that are already printed keep their width when you resize the window. The colors come
from your terminal's theme, and ai-chat has no setting for them.

## Show something while your program starts

Starting a few MCP servers can take some seconds. `StartWaiting` shows a spinner and a
message until the chat is ready:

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

`Println` leaves a line above the spinner. `Stop` erases the spinner, so call it before you
print anything else or call `Run`. Key presses are discarded in the meantime, except `Ctrl+C`,
which interrupts your program as usual. When standard output is not a terminal there is no
spinner, and `Println` writes to standard output.

ai-chat prints the message as you give it, so use one line of text that you trust.

## Run it without a terminal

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

`Next` returns the lines added since a cursor, and the zero `Cursor` is the start of the
transcript. A program that runs for a long time can install an observer with `SetObserver`
and read the new lines when something changes. `Close` cancels the running work and waits for
it to stop.

## Other options

`WithSubagents(manager)` shows the number of running sub-agents in the status line, also when
it is zero. While they run, it shows their tokens too. It replaces the feedback of the
sub-agent manager.

`WithStatusFormatter` changes the status line, and `WithTelemetryFormatter` changes the line
after each turn. To add to the default telemetry line, call `DefaultTelemetryFormatter` from
your formatter.

The full API of the three packages, `chat`, `command` and `ui`, is on
[pkg.go.dev](https://pkg.go.dev/github.com/jjmrocha/ai-chat).

## Security

ai-chat runs the MCP servers and skill scripts that you register, with your program's access
to the filesystem. They get a filtered environment, but they can still read credential files
on disk. Take MCP commands and skill folders from your own configuration, never from
untrusted input.

Escape sequences and control characters are removed from model and tool output, so it cannot
change the clipboard or the window title. A Markdown link in a reply is clickable and can
point anywhere, so the UI also shows its URL.

## License

MIT, see [LICENSE](LICENSE).
