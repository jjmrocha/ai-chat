package chat

import (
	"testing"
	"time"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

func TestDefaultStatusFormatter(t *testing.T) {
	t.Run("full info", func(t *testing.T) {
		// given
		info := StatusInfo{
			Model:          "gpt-4",
			Provider:       "openai",
			Effort:         llm.EffortMedium,
			ContextPercent: 12.5,
			Tokens:         8400,
		}

		// when
		result := defaultStatusFormatter(info)

		// then
		assert.Equal(t, "gpt-4 (openai) · medium · ctx: 12% · tokens: 8.40K", result)
	})

	t.Run("no name or provider", func(t *testing.T) {
		// given
		info := StatusInfo{Effort: llm.EffortOff}

		// when
		result := defaultStatusFormatter(info)

		// then
		assert.Equal(t, "— · ctx: 0% · tokens: 0", result)
	})

	t.Run("effort off omitted", func(t *testing.T) {
		// given
		info := StatusInfo{
			Model:          "claude-3",
			Effort:         llm.EffortOff,
			ContextPercent: 50,
			Tokens:         500,
		}

		// when
		result := defaultStatusFormatter(info)

		// then
		assert.Equal(t, "claude-3 · ctx: 50% · tokens: 500", result)
	})

	t.Run("unknown provider", func(t *testing.T) {
		// given
		info := StatusInfo{
			Model:  "my-model",
			Effort: llm.EffortLow,
		}

		// when
		result := defaultStatusFormatter(info)

		// then
		assert.Equal(t, "my-model · low · ctx: 0% · tokens: 0", result)
	})
}

func TestStatusUsesModelInfo(t *testing.T) {
	// given
	model := &mockedModelBackend{
		info: llm.ModelInfo{
			Name:        "m1",
			Provider:    llm.ProviderOllama,
			ContextSize: 1000,
		},
		effort: llm.EffortLow,
	}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model)
	agentFeedback{c}.TokensUsed(250, 0)

	// when
	result := c.status()

	// then
	assert.Equal(t, "m1", result.Model)
	assert.Equal(t, llm.ProviderOllama, result.Provider)
	assert.Equal(t, llm.EffortLow, result.Effort)
	assert.Equal(t, 250, result.Tokens)
	assert.InDelta(t, 25.0, result.ContextPercent, 0.001)
}

func TestStatusShowsZeroContextPercentWithoutAContextSize(t *testing.T) {
	// given
	model := &mockedModelBackend{info: llm.ModelInfo{Name: "m1"}}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model)
	agentFeedback{c}.TokensUsed(250, 0)

	// when
	result := c.status()

	// then
	assert.Equal(t, "m1", result.Model)
	assert.Zero(t, result.ContextPercent)
}

func TestStatusShowsTheModelChosenWithTheModelCommand(t *testing.T) {
	// given
	model := &mockedModelBackend{
		info: llm.ModelInfo{Name: "m1"},
	}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model, WithModelCommand([]string{"m1", "other"}))

	// when
	c.Submit("/model other")
	c.Wait()

	// then
	assert.Equal(t, "other", c.status().Model)
}

func TestStatusShowsAModelChangeMadeByAnyCommand(t *testing.T) {
	// given
	model := &mockedModelBackend{
		info: llm.ModelInfo{Name: "m1"},
	}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model, WithCommand(command.Model(model, []string{"m1", "other"})))

	// when
	c.Submit("/model other")
	c.Wait()

	// then
	assert.Equal(t, "other", c.status().Model)
}

func TestStatusShowsTheEffortChosenWithTheEffortCommand(t *testing.T) {
	// given
	model := &mockedModelBackend{
		info:   llm.ModelInfo{Capabilities: llm.Capabilities{Reasoning: true}},
		effort: llm.EffortOff,
	}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model, WithEffortCommand())

	// when
	c.Submit("/effort low")
	c.Wait()

	// then
	assert.Equal(t, llm.EffortLow, c.status().Effort)
}

func TestStatusTextDoesNotWaitForAModelChange(t *testing.T) {
	// given
	model := &mockedModelBackend{
		info:     llm.ModelInfo{Name: "m1"},
		changing: make(chan struct{}),
		release:  make(chan struct{}),
	}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model, WithModelCommand([]string{"m1", "other"}))
	c.Submit("/model other")
	<-model.changing
	defer c.Wait()
	defer close(model.release)

	// when
	result := make(chan string, 1)
	go func() { result <- c.StatusText() }()

	// then
	select {
	case text := <-result:
		assert.Equal(t, "m1 · ctx: 0% · tokens: 0", text)
	case <-time.After(time.Second):
		t.Fatal("StatusText waited for the model change to finish")
	}
}

func TestStatusStripsControlSequencesFromTheModelName(t *testing.T) {
	// given
	model := &mockedModelBackend{info: llm.ModelInfo{Name: "m\x1b]0;pwned\x07one"}}
	c, _ := newTestChatWithModel(t, &mockedAgentBackend{}, model)

	// when
	result := c.status()

	// then
	assert.Equal(t, "mone", result.Model)
}
