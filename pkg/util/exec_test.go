package util

import (
	"bytes"
	"testing"

	"github.com/charmbracelet/log"
	"github.com/stretchr/testify/assert"
)

func TestExec(t *testing.T) {
	testCases := []struct {
		name    string
		command string
		args    []string
		wantErr bool
	}{
		{
			name:    "Simple echo command",
			command: "echo",
			args:    []string{"hello"},
			wantErr: false,
		},
		{
			name:    "Command that should fail",
			command: "false",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "Non-existent command",
			command: "nonexistentcommand12345",
			args:    []string{},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			logger := log.New(bytes.NewBuffer(nil))
			var buf bytes.Buffer
			
			err := Exec(logger, &buf, tc.command, tc.args...)
			
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
