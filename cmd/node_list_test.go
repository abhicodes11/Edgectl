package cmd

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
)

func TestNodeListCmd(t *testing.T) {
	rootCmd.SetArgs([]string{"node", "list"})
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("node list failed: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("node list produced no output")
	}
}

func TestNodeListCmd_JSON(t *testing.T) {
	rootCmd.SetArgs([]string{"node", "list", "--output", "json"})
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("node list --output json failed: %v", err)
	}
	got := buf.String()
	if got == "" || (len(got) > 0 && got[0] != '[') {
		preview := got
		if len(preview) > 50 {
			preview = preview[:50] + "..."
		}
		t.Errorf("expected JSON array, got: %s", preview)
	}
}

func TestNodeListCmd_Selector(t *testing.T) {
	rootCmd.SetArgs([]string{"node", "list", "--selector", "region=us-west"})
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("node list --selector failed: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("node list with selector produced no output")
	}
}
