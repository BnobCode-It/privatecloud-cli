package util

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRef(t *testing.T) {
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ptr := Ref(tc.input)
			assert.NotNil(t, ptr)
			assert.Equal(t, tc.input, *ptr)
		})
	}
}

func TestRefErr(t *testing.T) {
	testCases := []struct {
		name    string
		input   any
		err     error
		wantPtr bool
	}{
		{
			name:    "No error",
			input:   "test string",
			err:     nil,
			wantPtr: true,
		},
		{
			name:    "With error",
			input:   "test string",
			err:     errors.New("test error"),
			wantPtr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ptr, err := RefErr(tc.input, tc.err)

			if tc.wantPtr {
				assert.NoError(t, err)
				assert.NotNil(t, ptr)
				assert.Equal(t, tc.input, *ptr)
			} else {
				assert.Error(t, err)
				assert.Nil(t, ptr)
				assert.Equal(t, tc.err, err)
			}
		})
	}
}

func TestDeref(t *testing.T) {
	testCases := []struct {
		name     string
		input    any
		expected any
	}{
		{
			name:     "Valid pointer to string",
			input:    Ref("test string"),
			expected: "test string",
		},
		{
			name:     "Valid pointer to int",
			input:    Ref(42),
			expected: 42,
		},
		{
			name:     "Valid pointer to bool",
			input:    Ref(true),
			expected: true,
		},
		{
			name:     "Nil string pointer returns zero value",
			input:    (*string)(nil),
			expected: "",
		},
		{
			name:     "Nil int pointer returns zero value",
			input:    (*int)(nil),
			expected: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			switch ptr := tc.input.(type) {
			case *string:
				val := Deref(ptr)
				assert.Equal(t, tc.expected, val)
			case *int:
				val := Deref(ptr)
				assert.Equal(t, tc.expected, val)
			case *bool:
				val := Deref(ptr)
				assert.Equal(t, tc.expected, val)
			}
		})
	}
}

func TestDerefErr(t *testing.T) {
	testCases := []struct {
		name      string
		input     any
		inputErr  error
		expected  any
		wantPanic bool
	}{
		{
			name:     "Valid pointer to string",
			input:    Ref("test string"),
			inputErr: nil,
			expected: "test string",
		},
		{
			name:     "Valid pointer to int",
			input:    Ref(42),
			inputErr: nil,
			expected: 42,
		},
		{
			name:     "Valid pointer with input error",
			input:    Ref("test"),
			inputErr: errors.New("input error"),
			expected: "",
		},
		{
			name:      "Nil pointer should panic",
			input:     (*string)(nil),
			inputErr:  nil,
			wantPanic: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				assert.Panics(t, func() {
					switch ptr := tc.input.(type) {
					case *string:
						_, _ = DerefErr(ptr, tc.inputErr)
					case *int:
						_, _ = DerefErr(ptr, tc.inputErr)
					}
				})

				return
			}

			switch ptr := tc.input.(type) {
			case *string:
				val, err := DerefErr(ptr, tc.inputErr)
				assert.Equal(t, tc.inputErr, err)
				assert.Equal(t, tc.expected, val)
			case *int:
				val, err := DerefErr(ptr, tc.inputErr)
				assert.Equal(t, tc.inputErr, err)
				assert.Equal(t, tc.expected, val)
			}
		})
	}
}
