package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvertMap(t *testing.T) {
	testCases := []struct {
		name           string
		input          map[string]int
		keyConverter   func(string) string
		valueConverter func(int) string
		want           map[string]string
	}{
		{
			name:           "String to string keys, int to string values",
			input:          map[string]int{"key1": 1, "key2": 2},
			keyConverter:   func(s string) string { return "prefix_" + s },
			valueConverter: func(i int) string { return string(rune(i + 48)) },
			want:           map[string]string{"prefix_key1": "1", "prefix_key2": "2"},
		},
		{
			name:           "Empty map",
			input:          map[string]int{},
			keyConverter:   func(s string) string { return s },
			valueConverter: func(i int) string { return string(rune(i)) },
			want:           map[string]string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ConvertMap(tc.input, tc.keyConverter, tc.valueConverter)
			assert.Equal(t, tc.want, result)
		})
	}
}

func TestKeysExist(t *testing.T) {
	testCases := []struct {
		name        string
		input       map[string]int
		keys        []string
		wantExist   bool
		wantMissing []string
	}{
		{
			name:        "All keys exist",
			input:       map[string]int{"key1": 1, "key2": 2, "key3": 3},
			keys:        []string{"key1", "key2"},
			wantExist:   true,
			wantMissing: []string{},
		},
		{
			name:        "Some keys missing",
			input:       map[string]int{"key1": 1, "key2": 2},
			keys:        []string{"key1", "key3", "key4"},
			wantExist:   false,
			wantMissing: []string{"key3", "key4"},
		},
		{
			name:        "All keys missing",
			input:       map[string]int{"key1": 1},
			keys:        []string{"key2", "key3"},
			wantExist:   false,
			wantMissing: []string{"key2", "key3"},
		},
		{
			name:        "Empty keys slice",
			input:       map[string]int{"key1": 1},
			keys:        []string{},
			wantExist:   true,
			wantMissing: []string{},
		},
		{
			name:        "Empty map",
			input:       map[string]int{},
			keys:        []string{"key1"},
			wantExist:   false,
			wantMissing: []string{"key1"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			exist, missing := KeysExist(tc.input, tc.keys)
			assert.Equal(t, tc.wantExist, exist)
			assert.Equal(t, tc.wantMissing, missing)
		})
	}
}

func TestKeysNotEmpty(t *testing.T) {
	testCases := []struct {
		name      string
		input     map[string]string
		keys      []string
		wantEmpty bool
		wantKeys  []string
	}{
		{
			name:      "All keys not empty",
			input:     map[string]string{"key1": "value1", "key2": "value2"},
			keys:      []string{"key1", "key2"},
			wantEmpty: true,
			wantKeys:  []string{},
		},
		{
			name:      "Some keys empty",
			input:     map[string]string{"key1": "value1", "key2": "", "key3": "value3"},
			keys:      []string{"key1", "key2", "key3"},
			wantEmpty: false,
			wantKeys:  []string{"key2"},
		},
		{
			name:      "All keys empty",
			input:     map[string]string{"key1": "", "key2": ""},
			keys:      []string{"key1", "key2"},
			wantEmpty: false,
			wantKeys:  []string{"key1", "key2"},
		},
		{
			name:      "Empty keys slice",
			input:     map[string]string{"key1": "value1"},
			keys:      []string{},
			wantEmpty: true,
			wantKeys:  []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			notEmpty, emptyKeys := KeysNotEmpty(tc.input, tc.keys)
			assert.Equal(t, tc.wantEmpty, notEmpty)
			assert.Equal(t, tc.wantKeys, emptyKeys)
		})
	}
}

func TestKeysNotEmpty_IntValues(t *testing.T) {
	input := map[string]int{"key1": 1, "key2": 0, "key3": 42}
	keys := []string{"key1", "key2", "key3"}
	
	notEmpty, emptyKeys := KeysNotEmpty(input, keys)
	assert.False(t, notEmpty)
	assert.Equal(t, []string{"key2"}, emptyKeys)
}

func TestKeysExistAndNotEmpty(t *testing.T) {
	testCases := []struct {
		name            string
		input           map[string]string
		keys            []string
		wantBitmask     int
		wantMissingKeys []string
		wantEmptyKeys   []string
	}{
		{
			name:            "All keys exist and not empty",
			input:           map[string]string{"key1": "value1", "key2": "value2"},
			keys:            []string{"key1", "key2"},
			wantBitmask:     0,
			wantMissingKeys: []string{},
			wantEmptyKeys:   []string{},
		},
		{
			name:            "Keys missing",
			input:           map[string]string{"key1": "value1"},
			keys:            []string{"key1", "key2"},
			wantBitmask:     KeysMissingBitmask | KeysEmptyBitmask,
			wantMissingKeys: []string{"key2"},
			wantEmptyKeys:   []string{"key2"},
		},
		{
			name:            "Keys empty",
			input:           map[string]string{"key1": "value1", "key2": ""},
			keys:            []string{"key1", "key2"},
			wantBitmask:     KeysEmptyBitmask,
			wantMissingKeys: []string{},
			wantEmptyKeys:   []string{"key2"},
		},
		{
			name:            "Keys missing and empty",
			input:           map[string]string{"key1": ""},
			keys:            []string{"key1", "key2"},
			wantBitmask:     KeysMissingBitmask | KeysEmptyBitmask,
			wantMissingKeys: []string{"key2"},
			wantEmptyKeys:   []string{"key1", "key2"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			bitmask, missingKeys, emptyKeys := KeysExistAndNotEmpty(tc.input, tc.keys)
			assert.Equal(t, tc.wantBitmask, bitmask)
			assert.Equal(t, tc.wantMissingKeys, missingKeys)
			assert.Equal(t, tc.wantEmptyKeys, emptyKeys)
		})
	}
}

func TestKeysExistAndNotEmptyOrErr(t *testing.T) {
	testCases := []struct {
		name    string
		input   map[string]string
		keys    []string
		wantErr bool
	}{
		{
			name:    "All keys exist and not empty",
			input:   map[string]string{"key1": "value1", "key2": "value2"},
			keys:    []string{"key1", "key2"},
			wantErr: false,
		},
		{
			name:    "Keys missing",
			input:   map[string]string{"key1": "value1"},
			keys:    []string{"key1", "key2"},
			wantErr: true,
		},
		{
			name:    "Keys empty",
			input:   map[string]string{"key1": "value1", "key2": ""},
			keys:    []string{"key1", "key2"},
			wantErr: true,
		},
		{
			name:    "Keys missing and empty",
			input:   map[string]string{"key1": ""},
			keys:    []string{"key1", "key2"},
			wantErr: true,
		},
		{
			name:    "Empty keys slice",
			input:   map[string]string{"key1": "value1"},
			keys:    []string{},
			wantErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := KeysExistAndNotEmptyOrErr(tc.input, tc.keys)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBitmaskConstants(t *testing.T) {
	assert.Equal(t, 1, KeysMissingBitmask)
	assert.Equal(t, 2, KeysEmptyBitmask)
}
