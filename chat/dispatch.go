package chat

import (
	"context"
	"strings"
	"time"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-chat/internal/text"
)

// Submit queues text and returns at once. Turns and commands run one at a time,
// in the order they were submitted.
//
// Submit trims text. It ignores empty text, and all text after [Chat.Close].
//
// If the first word is a registered command, as in "/model gpt", that command
// runs. Everything else goes to the agent as typed. That includes an unknown
// command, a file path and a command added by [WithSkillCommand].
func (c *Chat) Submit(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}

	c.inbox.push(text)
	c.notify()
}

// Wait blocks until all submitted input has finished. It returns at once when
// nothing is running.
func (c *Chat) Wait() { c.inbox.wait() }

// Cancel stops the running turn or command and discards the queued input. The
// transcript then shows "Cancelled.", unless the work still ends without an
// error. A command stops only if it watches [command.Context].Context.
func (c *Chat) Cancel() {
	c.inbox.cancelAll()
	c.notify()
}

func (c *Chat) runItem(ctx context.Context, text string) {
	c.setStageStart(c.now())
	defer c.setStageStart(time.Time{})

	if cmd, args, ok := c.commandFor(text); ok {
		c.runCommand(ctx, cmd, text, args)
		return
	}
	c.turn(ctx, text)
}

func (c *Chat) commandFor(input string) (cmd command.Command, args string, ok bool) {
	word, isCommand := strings.CutPrefix(input, "/")
	if !isCommand {
		return nil, "", false
	}

	name, args := text.CutWord(word)
	cmd, found := c.commands.Get(name)
	if _, isSkill := cmd.(skillCommand); !found || isSkill {
		return nil, "", false
	}
	return cmd, args, true
}

func (c *Chat) runCommand(ctx context.Context, cmd command.Command, input, args string) {
	c.setPendingCommandAndRestartStage(input)
	defer c.setPendingCommandAndRestartStage("")

	if err := cmd.Run(commandContext{c: c, ctx: ctx}, args); err != nil {
		c.reportFailure(ctx, err)
	}
	c.refreshModel()
}

func (c *Chat) commandRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pendingCommand != ""
}

func (c *Chat) setPendingCommandAndRestartStage(input string) {
	c.mutate(func() {
		c.pendingCommand = input
		c.stageStart = c.now()
	})
}

func (c *Chat) setStageStart(start time.Time) {
	c.mu.Lock()
	c.stageStart = start
	c.mu.Unlock()
}
