package util

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestFlag(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("test-flag", "", "test flag")
	
	flag := Flag(cmd, "test-flag")
	assert.NotNil(t, flag)
}

func TestPersistentFlag(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.PersistentFlags().String("persistent-flag", "", "persistent flag")
	
	flag := PersistentFlag(cmd, "persistent-flag")
	assert.NotNil(t, flag)
}

func TestFlagBool(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().Bool("bool-flag", false, "bool flag")
	
	flag := FlagBool(cmd, "bool-flag")
	assert.NotNil(t, flag)
}

func TestFlagInt(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().Int("int-flag", 0, "int flag")
	
	flag := FlagInt(cmd, "int-flag")
	assert.NotNil(t, flag)
}

func TestFlagVal(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("test-flag", "default-value", "test flag")
	
	flag := cmd.Flags().Lookup("test-flag")
	assert.NotNil(t, flag)
	
	value := flagVal(flag)
	assert.NotEmpty(t, value)
}
