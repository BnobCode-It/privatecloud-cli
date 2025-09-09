package util

import (
	"bytes"
	"testing"

	"github.com/charmbracelet/log"
	"github.com/stretchr/testify/assert"
)

func TestLogDebugWriter(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "Simple message",
			input: "Hello world\n",
		},
		{
			name:  "Empty input",
			input: "\n",
		},
		{
			name:  "Multiline input",
			input: "Line 1\nLine 2\nLine 3\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := log.New(&buf)
			writer := LogDebugWriter{
				Logger: logger,
			}
			
			n, err := writer.Write([]byte(tc.input))
			assert.NoError(t, err)
			assert.Equal(t, len(tc.input), n)
		})
	}
}

func TestLogErrorWriter(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "Simple error message",
			input: "Error occurred\n",
		},
		{
			name:  "Empty input",
			input: "\n",
		},
		{
			name:  "Multiline error",
			input: "Error line 1\nError line 2\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := log.New(&buf)
			writer := LogErrorWriter{
				Logger: logger,
			}
			
			n, err := writer.Write([]byte(tc.input))
			assert.NoError(t, err)
			assert.Equal(t, len(tc.input), n)
		})
	}
}
