package chat

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/jjmrocha/ai-chat/command"
)

// Submit queues text as the next input and returns immediately; the work runs
// on its own goroutine.
//
// Text is trimmed, and empty input is ignored, as is anything submitted after
// [Chat.Close]. Input whose first word is a registered command, such as
// "/model gpt", runs that command; anything else is an agent turn. Input that
// starts with "/" but names no registered command, such as a file path, and
// input for a command registered with [WithSkillCommand] are sent to the agent
// exactly as typed. Commands and turns share one queue and run strictly in
// submission order, so a command never overlaps a turn or another command.
func (c *Chat) Submit(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	ctx, started := c.inbox.push(text)
	if started {
		c.work.Add(1)
	}
	c.mu.Unlock()

	c.notify()
	if started {
		go c.process(ctx, text)
	}
}

// Busy reports whether a turn or command is currently running.
func (c *Chat) Busy() bool { return c.inbox.running() }

// Wait blocks until every turn and command submitted so far has finished. It
// returns at once when the core is idle. After [Chat.Cancel] or [Chat.Close] it
// returns once the cancelled work has stopped.
func (c *Chat) Wait() { <-c.inbox.drained() }

// Cancel stops the running turn or command and discards all queued input. A
// turn ends with a "Cancelled." line unless its reply had already arrived; a
// command stops once it notices its context was cancelled. Cancel
// does nothing when idle.
func (c *Chat) Cancel() {
	c.inbox.drop()
	c.notify()
}

func (c *Chat) process(ctx context.Context, text string) {
	defer c.work.Done()

	c.runItem(ctx, text)
	for {
		queued, queuedCtx, ok := c.inbox.next()
		if !ok {
			return
		}
		c.runItem(queuedCtx, queued)
	}
}

func (c *Chat) runItem(ctx context.Context, text string) {
	c.agentMu.Lock()
	defer c.agentMu.Unlock()

	c.setStageStart(c.now())
	defer c.setStageStart(time.Time{})

	if cmd, args, ok := c.commandFor(text); ok {
		c.runCommand(ctx, cmd, text, args)
		return
	}
	c.turn(ctx, text)
}

func (c *Chat) commandFor(text string) (cmd command.Command, args string, ok bool) {
	word, isCommand := strings.CutPrefix(text, "/")
	if !isCommand {
		return nil, "", false
	}

	name, args := splitCommand(word)
	cmd, found := c.commands.Get(name)
	if _, isSkill := cmd.(skillCommand); !found || isSkill {
		return nil, "", false
	}
	return cmd, strings.TrimSpace(args), true
}

func (c *Chat) runCommand(ctx context.Context, cmd command.Command, input, args string) {
	c.setPendingCommand(input)
	defer c.setPendingCommand("")

	cmd.Run(commandContext{c: c, ctx: ctx}, args)
	c.refreshModel()
}

func splitCommand(s string) (name, args string) {
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i:]
}

func (c *Chat) setPendingCommand(input string) {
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
