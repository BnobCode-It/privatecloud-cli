package util

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnwrapValErr(t *testing.T) {
	testCases := []struct {
		name      string
		input     []any
		inputErr  error
		expected  string
		wantPanic bool
	}{
		{
			name:     "Single string value",
			input:    []any{"hello"},
			inputErr: nil,
			expected: "hello",
		},
		{
			name:     "Single string with error",
			input:    []any{"hello"},
			inputErr: errors.New("test error"),
			expected: "hello",
		},
		{
			name:      "Multiple elements should panic",
			input:     []any{"hello", "world"},
			inputErr:  nil,
			wantPanic: true,
		},
		{
			name:      "Empty slice should panic",
			input:     []any{},
			inputErr:  nil,
			wantPanic: true,
		},
		{
			name:      "Wrong type should panic",
			input:     []any{42},
			inputErr:  nil,
			wantPanic: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				assert.Panics(t, func() {
					_, _ = UnwrapValErr[string](tc.input, tc.inputErr)
				})

				return
			}

			result, err := UnwrapValErr[string](tc.input, tc.inputErr)
			assert.Equal(t, tc.expected, result)
			assert.Equal(t, tc.inputErr, err)
		})
	}
}

func TestConvertSliceErr(t *testing.T) {
	testCases := []struct {
		name      string
		wantPanic bool
	}{
		{
			name:      "Same type conversion should work",
			wantPanic: false,
		},
		{
			name:      "Different type conversion should panic",
			wantPanic: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				assert.Panics(t, func() {
					input := []string{"hello", "world"}
					_, _ = ConvertSliceErr[string, int](input, nil)
				})
			} else {
				input := []int{1, 2, 3}
				result, err := ConvertSliceErr[int, int](input, nil)
				assert.NoError(t, err)
				assert.Equal(t, []int{1, 2, 3}, result)
			}
		})
	}
}

func TestFirstVal(t *testing.T) {
	testCases := []struct {
		name      string
		input     []string
		wantVal   string
		wantPanic bool
	}{
		{
			name:    "Non-empty slice",
			input:   []string{"first", "second", "third"},
			wantVal: "first",
		},
		{
			name:      "Empty slice",
			input:     []string{},
			wantPanic: true,
		},
		{
			name:    "Single element",
			input:   []string{"only"},
			wantVal: "only",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				assert.Panics(t, func() {
					_ = FirstVal(tc.input)
				})

				return
			}

			val := FirstVal(tc.input)
			assert.Equal(t, tc.wantVal, val)
		})
	}
}

func TestFirstValErr(t *testing.T) {
	testCases := []struct {
		name      string
		input     []string
		inputErr  error
		expected  string
		wantPanic bool
	}{
		{
			name:     "Non-empty slice",
			input:    []string{"first", "second", "third"},
			inputErr: nil,
			expected: "first",
		},
		{
			name:     "Single element",
			input:    []string{"only"},
			inputErr: nil,
			expected: "only",
		},
		{
			name:     "With input error",
			input:    []string{"first"},
			inputErr: errors.New("test error"),
			expected: "first",
		},
		{
			name:      "Empty slice should panic",
			input:     []string{},
			inputErr:  nil,
			wantPanic: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				assert.Panics(t, func() {
					_, _ = FirstValErr(tc.input, tc.inputErr)
				})

				return
			}

			result, err := FirstValErr(tc.input, tc.inputErr)
			assert.Equal(t, tc.expected, result)
			assert.Equal(t, tc.inputErr, err)
		})
	}
}

func TestFirstVal_Internal(t *testing.T) {
	t.Run("firstVal with non-empty slice", func(t *testing.T) {
		val := firstVal([]string{"first", "second"})
		assert.Equal(t, "first", val)
	})

	t.Run("firstVal with empty slice should panic", func(t *testing.T) {
		assert.Panics(t, func() {
			firstVal([]string{})
		})
	})
}
