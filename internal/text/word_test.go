package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCutWord(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedWord string
		expectedRest string
	}{
		{name: "empty", input: "", expectedWord: "", expectedRest: ""},
		{name: "single word", input: "on", expectedWord: "on", expectedRest: ""},
		{name: "space", input: "on my server", expectedWord: "on", expectedRest: "my server"},
		{name: "newline", input: "on\nserver", expectedWord: "on", expectedRest: "server"},
		{name: "run of mixed whitespace", input: "on \t server ", expectedWord: "on", expectedRest: "server"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			word, rest := CutWord(tc.input)

			// then
			assert.Equal(t, tc.expectedWord, word)
			assert.Equal(t, tc.expectedRest, rest)
		})
	}
}
