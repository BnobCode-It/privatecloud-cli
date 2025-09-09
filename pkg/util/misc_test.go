package util

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIdentity(t *testing.T) {
	testCases := []struct {
		name  string
		input any
	}{
		{
			name:  "String value",
			input: "test string",
		},
		{
			name:  "Integer value",
			input: 42,
		},
		{
			name:  "Boolean value",
			input: true,
		},
		{
			name:  "Nil value",
			input: nil,
		},
		{
			name:  "Slice value",
			input: []string{"a", "b", "c"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Identity(tc.input)
			assert.Equal(t, tc.input, result)
		})
	}
}

func TestDiscardErr(t *testing.T) {
	testCases := []struct {
		name  string
		value any
		err   error
		want  any
	}{
		{
			name:  "No error",
			value: "test value",
			err:   nil,
			want:  "test value",
		},
		{
			name:  "With error",
			value: "test value",
			err:   errors.New("test error"),
			want:  "test value",
		},
		{
			name:  "Nil value with error",
			value: nil,
			err:   errors.New("test error"),
			want:  nil,
		},
		{
			name:  "Integer value",
			value: 42,
			err:   nil,
			want:  42,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := DiscardErr(tc.value, tc.err)
			assert.Equal(t, tc.want, result)
		})
	}
}
