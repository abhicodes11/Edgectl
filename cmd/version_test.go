package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCmd(t *testing.T) {
	rootCmd.SetArgs([]string{"version"})
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("version failed: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "edgectl") {
		t.Errorf("version output missing 'edgectl': %s", got)
	}
	if !strings.Contains(got, "version") {
		t.Errorf("version output missing 'version': %s", got)
	}
}
