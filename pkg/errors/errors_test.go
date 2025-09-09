package errors

import (
	"errors"
	"testing"

	"github.com/AlphaSense-Engineering/privatecloud-cli/pkg/cloud"
	"github.com/r3labs/diff/v3"
	"github.com/stretchr/testify/assert"
)

func TestErrWithChangelog_Error(t *testing.T) {
	baseErr := errors.New("base error")
	changelog := diff.Changelog{
		{Type: "create", Path: []string{"test"}},
	}
	
	err := NewErrWithChangelog(baseErr, changelog)
	
	assert.Contains(t, err.Error(), "base error")
	assert.Contains(t, err.Error(), "create")
}

func TestEnvVarIsNotSetOrEmpty_Error(t *testing.T) {
	testCases := []struct {
		name   string
		envVar string
		want   string
	}{
		{
			name:   "Simple environment variable",
			envVar: "TEST_VAR",
			want:   "environment variable TEST_VAR is not set or empty",
		},
		{
			name:   "Empty environment variable name",
			envVar: "",
			want:   "environment variable  is not set or empty",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewEnvVarIsNotSetOrEmpty(tc.envVar)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestKeyExpectedGot_Error(t *testing.T) {
	testCases := []struct {
		name     string
		key      string
		expected string
		got      string
		want     string
	}{
		{
			name:     "String values",
			key:      "testKey",
			expected: "expectedValue",
			got:      "actualValue",
			want:     "expected testKey to be expectedValue, got actualValue",
		},
		{
			name:     "Empty values",
			key:      "key",
			expected: "",
			got:      "",
			want:     "expected key to be , got ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewKeyExpectedGot(tc.key, tc.expected, tc.got)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestKeysEmpty_Error(t *testing.T) {
	testCases := []struct {
		name string
		keys []string
		want string
	}{
		{
			name: "Single key",
			keys: []string{"key1"},
			want: "keys empty: key1",
		},
		{
			name: "Multiple keys",
			keys: []string{"key1", "key2", "key3"},
			want: "keys empty: key1, key2, key3",
		},
		{
			name: "Empty keys slice",
			keys: []string{},
			want: "keys empty: ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewKeysEmpty(tc.keys)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestKeysEmpty_IntKeys(t *testing.T) {
	keys := []int{1, 2, 3}
	err := NewKeysEmpty(keys)
	assert.Equal(t, "keys empty: 1, 2, 3", err.Error())
}

func TestKeysMissing_Error(t *testing.T) {
	testCases := []struct {
		name string
		keys []string
		want string
	}{
		{
			name: "Single key",
			keys: []string{"key1"},
			want: "keys missing: key1",
		},
		{
			name: "Multiple keys",
			keys: []string{"key1", "key2", "key3"},
			want: "keys missing: key1, key2, key3",
		},
		{
			name: "Empty keys slice",
			keys: []string{},
			want: "keys missing: ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewKeysMissing(tc.keys)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestKeysMissing_IntKeys(t *testing.T) {
	keys := []int{1, 2, 3}
	err := NewKeysMissing(keys)
	assert.Equal(t, "keys missing: 1, 2, 3", err.Error())
}

func TestRoleMissingPermissions_Error(t *testing.T) {
	testCases := []struct {
		name        string
		permissions []string
		want        string
	}{
		{
			name:        "Single permission",
			permissions: []string{"read"},
			want:        "role missing permissions: read",
		},
		{
			name:        "Multiple permissions",
			permissions: []string{"read", "write", "execute"},
			want:        "role missing permissions: read, write, execute",
		},
		{
			name:        "Empty permissions",
			permissions: []string{},
			want:        "role missing permissions: ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewRoleMissingPermissions(tc.permissions)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestUnsupportedCloud_Error(t *testing.T) {
	testCases := []struct {
		name  string
		cloud cloud.Cloud
		want  string
	}{
		{
			name:  "AWS cloud",
			cloud: cloud.AWS,
			want:  "unsupported cloud type: aws",
		},
		{
			name:  "Azure cloud",
			cloud: cloud.Azure,
			want:  "unsupported cloud type: azure",
		},
		{
			name:  "GCP cloud",
			cloud: cloud.GCP,
			want:  "unsupported cloud type: gcp",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewUnsupportedCloud(tc.cloud)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestErrorTypes(t *testing.T) {
	t.Run("ErrWithChangelog implements error", func(t *testing.T) {
		var err error = NewErrWithChangelog(errors.New("test"), diff.Changelog{})
		assert.NotNil(t, err)
	})

	t.Run("EnvVarIsNotSetOrEmpty implements error", func(t *testing.T) {
		var err error = NewEnvVarIsNotSetOrEmpty("TEST")
		assert.NotNil(t, err)
	})

	t.Run("KeyExpectedGot implements error", func(t *testing.T) {
		var err error = NewKeyExpectedGot("key", "expected", "got")
		assert.NotNil(t, err)
	})

	t.Run("KeysEmpty implements error", func(t *testing.T) {
		var err error = NewKeysEmpty([]string{"key"})
		assert.NotNil(t, err)
	})

	t.Run("KeysMissing implements error", func(t *testing.T) {
		var err error = NewKeysMissing([]string{"key"})
		assert.NotNil(t, err)
	})

	t.Run("RoleMissingPermissions implements error", func(t *testing.T) {
		var err error = NewRoleMissingPermissions([]string{"permission"})
		assert.NotNil(t, err)
	})

	t.Run("UnsupportedCloud implements error", func(t *testing.T) {
		var err error = NewUnsupportedCloud(cloud.AWS)
		assert.NotNil(t, err)
	})
}
