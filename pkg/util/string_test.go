package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestByteSliceToString(t *testing.T) {
	testCases := []struct {
		name  string
		input []byte
		want  string
	}{
		{
			name:  "Normal string",
			input: []byte("hello world"),
			want:  "hello world",
		},
		{
			name:  "Empty byte slice",
			input: []byte{},
			want:  "",
		},
		{
			name:  "Byte slice with special characters",
			input: []byte("hello\nworld\t!"),
			want:  "hello\nworld\t!",
		},
		{
			name:  "Byte slice with unicode",
			input: []byte("hello 世界"),
			want:  "hello 世界",
		},
		{
			name:  "Nil byte slice",
			input: nil,
			want:  "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ByteSliceToString(tc.input)
			assert.Equal(t, tc.want, result)
		})
	}
}
