package output

import (
	"bytes"
	"testing"
)

func TestTable(t *testing.T) {
	headers := []string{"A", "B", "C"}
	rows := [][]string{
		{"1", "2", "3"},
		{"x", "y", "z"},
	}
	buf := &bytes.Buffer{}
	Table(buf, headers, rows, false)
	got := buf.String()
	if got == "" {
		t.Error("Table output is empty")
	}
	if len(got) < 10 {
		t.Errorf("Table output too short: %q", got)
	}
}
