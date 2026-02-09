package output

import (
	"bytes"
	"testing"
)

func TestYAML(t *testing.T) {
	type sample struct {
		Name string `yaml:"name"`
	}
	v := sample{Name: "test"}
	buf := &bytes.Buffer{}
	err := YAML(buf, v)
	if err != nil {
		t.Fatalf("YAML failed: %v", err)
	}
	got := buf.String()
	if got == "" {
		t.Error("YAML output is empty")
	}
	if len(got) < 5 {
		t.Errorf("YAML output too short: %q", got)
	}
}
