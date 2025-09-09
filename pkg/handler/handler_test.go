package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArgAsType(t *testing.T) {
	testCases := getArgAsTypeTestCases()
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			runArgAsTypeTest(t, tc)
		})
	}
}

func getArgAsTypeTestCases() []argAsTypeTestCase {
	return []argAsTypeTestCase{
		{
			name:     "Valid string conversion",
			args:     []any{"hello", 42, true},
			index:    0,
			expected: "hello",
		},
		{
			name:     "Valid int conversion",
			args:     []any{"hello", 42, true},
			index:    1,
			expected: 42,
		},
		{
			name:     "Valid bool conversion",
			args:     []any{"hello", 42, true},
			index:    2,
			expected: true,
		},
		{
			name:      "Index out of range - negative",
			args:      []any{"hello", 42},
			index:     -1,
			wantPanic: true,
		},
		{
			name:      "Index out of range - too high",
			args:      []any{"hello", 42},
			index:     2,
			wantPanic: true,
		},
		{
			name:      "Type assertion failure",
			args:      []any{"hello", 42},
			index:     0,
			wantPanic: true,
		},
		{
			name:      "Empty args slice",
			args:      []any{},
			index:     0,
			wantPanic: true,
		},
	}
}

type argAsTypeTestCase struct {
	name      string
	args      []any
	index     int
	wantPanic bool
	expected  any
}

func runArgAsTypeTest(t *testing.T, tc argAsTypeTestCase) {
	if tc.wantPanic {
		assert.Panics(t, func() {
			runArgAsTypePanicTest(tc)
		})

		return
	}

	runArgAsTypeSuccessTest(t, tc)
}

func runArgAsTypePanicTest(tc argAsTypeTestCase) {
	switch tc.expected.(type) {
	case string:
		ArgAsType[string](tc.args, tc.index)
	case int:
		ArgAsType[int](tc.args, tc.index)
	case bool:
		ArgAsType[bool](tc.args, tc.index)
	default:
		ArgAsType[int](tc.args, tc.index)
	}
}

func runArgAsTypeSuccessTest(t *testing.T, tc argAsTypeTestCase) {
	switch expected := tc.expected.(type) {
	case string:
		result := ArgAsType[string](tc.args, tc.index)
		assert.Equal(t, expected, result)
	case int:
		result := ArgAsType[int](tc.args, tc.index)
		assert.Equal(t, expected, result)
	case bool:
		result := ArgAsType[bool](tc.args, tc.index)
		assert.Equal(t, expected, result)
	}
}

func TestArgsAsType(t *testing.T) {
	testCases := getArgsAsTypeTestCases()
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			runArgsAsTypeTest(t, tc)
		})
	}
}

func getArgsAsTypeTestCases() []argsAsTypeTestCase {
	return []argsAsTypeTestCase{
		{
			name:     "All strings",
			args:     []any{"hello", "world", "test"},
			expected: []string{"hello", "world", "test"},
		},
		{
			name:     "All ints",
			args:     []any{1, 2, 3, 42},
			expected: []int{1, 2, 3, 42},
		},
		{
			name:     "All bools",
			args:     []any{true, false, true},
			expected: []bool{true, false, true},
		},
		{
			name:     "Empty args",
			args:     []any{},
			expected: []string{},
		},
		{
			name:      "Mixed types - should panic",
			args:      []any{"hello", 42, "world"},
			wantPanic: true,
		},
		{
			name:      "Wrong type assertion",
			args:      []any{"hello", "world"},
			wantPanic: true,
		},
	}
}

type argsAsTypeTestCase struct {
	name      string
	args      []any
	wantPanic bool
	expected  any
}

func runArgsAsTypeTest(t *testing.T, tc argsAsTypeTestCase) {
	if tc.wantPanic {
		assert.Panics(t, func() {
			ArgsAsType[int](tc.args)
		})

		return
	}

	switch expected := tc.expected.(type) {
	case []string:
		result := ArgsAsType[string](tc.args)
		assert.Equal(t, expected, result)
	case []int:
		result := ArgsAsType[int](tc.args)
		assert.Equal(t, expected, result)
	case []bool:
		result := ArgsAsType[bool](tc.args)
		assert.Equal(t, expected, result)
	}
}

func TestArgsAsType_SingleElement(t *testing.T) {
	args := []any{"single"}
	result := ArgsAsType[string](args)
	assert.Equal(t, []string{"single"}, result)
}

func TestArgsAsType_NilValues(t *testing.T) {
	args := []any{(*string)(nil), (*string)(nil)}
	result := ArgsAsType[*string](args)
	assert.Equal(t, []*string{nil, nil}, result)
}
