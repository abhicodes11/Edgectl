package output

import (
	"bytes"
	"testing"
)

func TestJSON(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}
	v := sample{Name: "test"}
	buf := &bytes.Buffer{}
	err := JSON(buf, v)
	if err != nil {
		t.Fatalf("JSON failed: %v", err)
	}
	got := buf.String()
	if got == "" {
		t.Error("JSON output is empty")
	}
	if len(got) < 10 {
		t.Errorf("JSON output too short: %q", got)
	}
}
