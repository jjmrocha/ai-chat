package chat

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCancelRightAfterSubmitStopsTheTurn(t *testing.T) {
	// given
	backend := &mockedAgentBackend{
		processFunc: func(ctx context.Context, _ string) (*agent.Response, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return &agent.Response{Content: "answer"}, nil
		},
	}
	c, _ := newTestChat(t, backend)

	// when
	c.Submit("hello")
	c.Cancel()

	// then
	c.Wait()
	lines := transcript(c)
	require.NotEmpty(t, lines)
	assert.Equal(t, "Cancelled.", lines[len(lines)-1].Text)
}

func TestCancelStopsTheRunningCommand(t *testing.T) {
	// given
	hold := newBlockingCommand()
	c, _ := newTestChat(t, &mockedAgentBackend{}, WithCommand(hold))
	c.Submit("/hold")
	<-hold.started

	// when
	c.Cancel()

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Info, Text: "Cancelled."}}, transcript(c))
}

func TestCancelledModelChangeReportsCancelledAndKeepsTheModel(t *testing.T) {
	// given
	backend := &mockedAgentBackend{
		info:     llm.ModelInfo{Name: "m1"},
		changing: make(chan struct{}),
	}
	c, _ := newTestChat(t, backend, WithModelCommand([]string{"m1", "other"}))
	c.Submit("/model other")
	<-backend.changing

	// when
	c.Cancel()

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Info, Text: "Cancelled."}}, transcript(c))
	assert.Equal(t, "m1", c.status().Model)
}

func TestFailedCommandIsReportedAsAnError(t *testing.T) {
	// given
	backend := &mockedAgentBackend{info: llm.ModelInfo{Capabilities: llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff}}}}
	c, _ := newTestChat(t, backend, WithEffortCommand())

	// when
	c.Submit("/effort max")

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Error, Text: "Error: effort must be: off"}}, transcript(c))
}

func TestCancelledCompactReportsCancelledInsteadOfFailure(t *testing.T) {
	// given
	started := make(chan bool, 1)
	var c *Chat
	backend := &mockedAgentBackend{
		compactContextFunc: func(ctx context.Context) (bool, error) {
			started <- true
			<-ctx.Done()
			agentFeedback{c}.ContextCompactionFailed(ctx.Err())
			return false, ctx.Err()
		},
	}
	c, _ = newTestChat(t, backend, WithCompactCommand())
	c.Submit("/compact")
	<-started

	// when
	c.Cancel()

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Info, Text: "Cancelled."}}, transcript(c))
}

func TestFailedCompactIsReportedOnceWithItsReason(t *testing.T) {
	// given
	var c *Chat
	backend := &mockedAgentBackend{
		compactContextFunc: func(context.Context) (bool, error) {
			err := errors.New("invalid api key")
			agentFeedback{c}.ContextCompactionFailed(err)
			return false, err
		},
	}
	c, _ = newTestChat(t, backend, WithCompactCommand())

	// when
	c.Submit("/compact")

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Error, Text: "Error: invalid api key"}}, transcript(c))
}

func TestCompactWithNothingToSummarizeSaysSo(t *testing.T) {
	// given
	backend := &mockedAgentBackend{
		compactContextFunc: func(context.Context) (bool, error) { return false, nil },
	}
	c, _ := newTestChat(t, backend, WithCompactCommand())

	// when
	c.Submit("/compact")

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Info, Text: "Nothing to compact."}}, transcript(c))
}

func TestCompactionThatFailsDuringATurnIsReported(t *testing.T) {
	// given
	var c *Chat
	backend := &mockedAgentBackend{
		processFunc: func(context.Context, string) (*agent.Response, error) {
			agentFeedback{c}.ContextCompactionFailed(errors.New("invalid api key"))
			return &agent.Response{Content: "answer"}, nil
		},
	}
	c, _ = newTestChat(t, backend)

	// when
	c.Submit("hello")

	// then
	c.Wait()
	assert.Equal(t, []Line{
		{Kind: User, Text: "hello"},
		{Kind: Error, Text: "Context compaction failed, will retry at the next turn: invalid api key"},
		{Kind: Reply, Text: "answer"},
	}, transcript(c))
}

func TestObserverIsToldWhenTheWorkEnds(t *testing.T) {
	// given
	backend, started, release := blockedBackend()
	c, obs := newTestChat(t, backend)
	c.Submit("hello")
	<-started
	var stages []Stage
	obs.mu.Lock()
	obs.changedFunc = func() { stages = append(stages, c.Progress().Stage) }
	obs.mu.Unlock()

	// when
	close(release)

	// then
	c.Wait()
	require.NotEmpty(t, stages)
	assert.Equal(t, Idle, stages[len(stages)-1])
}

func TestCloseCancelsWorkAndWaitsForIt(t *testing.T) {
	// given
	started := make(chan bool, 1)
	backend := &mockedAgentBackend{processFunc: blockingUntilCancelled(started)}
	c, _ := newTestChat(t, backend)
	c.Submit("first")
	<-started
	c.Submit("second")

	// when
	c.Close()

	// then
	assert.Equal(t, Idle, c.Progress().Stage)
	assert.Equal(t, []string{"first"}, backend.inputs())
}

func TestSubmitAfterCloseIsIgnored(t *testing.T) {
	// given
	backend := &mockedAgentBackend{}
	c, _ := newTestChat(t, backend)
	c.Close()

	// when
	c.Submit("hello")

	// then
	assert.Equal(t, Idle, c.Progress().Stage)
	assert.Empty(t, backend.inputs())
	assert.Empty(t, transcript(c))
}

func TestCloseSilencesTheObserver(t *testing.T) {
	// given
	c, obs := newTestChat(t, &mockedAgentBackend{})
	c.Close()

	// when
	c.append(Info, "late")

	// then
	obs.mu.Lock()
	defer obs.mu.Unlock()
	assert.Zero(t, obs.changes)
}

func TestCloseTwiceIsSafe(t *testing.T) {
	// given
	c, _ := newTestChat(t, &mockedAgentBackend{})
	c.Close()

	// when / then
	assert.NotPanics(t, c.Close)
}

func TestConcurrentCloseAlsoWaitsForTheWork(t *testing.T) {
	// given
	backend, started, release := blockedBackend()
	c, _ := newTestChat(t, backend)
	c.Submit("hello")
	<-started
	go c.Close()
	require.Eventually(t, func() bool { return c.Progress().Stage == Cancelling }, time.Second, time.Millisecond)
	returned := make(chan struct{})

	// when
	go func() {
		c.Close()
		close(returned)
	}()

	// then
	select {
	case <-returned:
		t.Fatal("the second Close returned while the turn was running")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	<-returned
	assert.Equal(t, Idle, c.Progress().Stage)
}

func TestWaitReturnsOnceQueuedWorkHasFinished(t *testing.T) {
	// given
	release := make(chan struct{})
	backend := &mockedAgentBackend{
		processFunc: func(_ context.Context, input string) (*agent.Response, error) {
			<-release
			return &agent.Response{Content: input + " done"}, nil
		},
	}
	c, _ := newTestChat(t, backend)
	c.Submit("first")
	c.Submit("second")
	close(release)

	// when
	c.Wait()

	// then
	lines, _ := c.Next(Cursor{})
	assert.Equal(t, []Line{
		{Kind: User, Text: "first"},
		{Kind: Reply, Text: "first done"},
		{Kind: User, Text: "second"},
		{Kind: Reply, Text: "second done"},
	}, lines)
	assert.Equal(t, Idle, c.Progress().Stage)
}

func TestWaitReturnsAtOnceWhenIdle(t *testing.T) {
	// given
	c, _ := newTestChat(t, &mockedAgentBackend{})

	// when / then
	c.Wait()
}

func TestCompactThatSucceedsIsNotReportedAsCancelled(t *testing.T) {
	// given
	var c *Chat
	backend := &mockedAgentBackend{
		compactContextFunc: func(context.Context) (bool, error) {
			c.Cancel()
			agentFeedback{c}.ContextCompacted()
			return true, nil
		},
	}
	c, _ = newTestChat(t, backend, WithCompactCommand())

	// when
	c.Submit("/compact")

	// then
	c.Wait()
	assert.Equal(t, []Line{{Kind: Info, Text: "Context compacted."}}, transcript(c))
}
