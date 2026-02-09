package node

import (
	"testing"
)

func TestParseNodeList(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{"empty", "", nil, false},
		{"single", "node1", []string{"node1"}, false},
		{"multiple", "n1,n2,n3", []string{"n1", "n2", "n3"}, false},
		{"with spaces", " n1 , n2 ", []string{"n1", "n2"}, false},
		{"trailing comma", "n1,n2,", []string{"n1", "n2"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseNodeList(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseNodeList() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("ParseNodeList() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("ParseNodeList()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestParseNodeList_Invalid(t *testing.T) {
	// Only spaces and commas
	_, err := ParseNodeList("  , , ")
	if err == nil {
		t.Error("expected error for invalid node list")
	}
}

func TestParseSelector(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantKey   string
		wantValue string
		wantErr   bool
	}{
		{"empty", "", "", "", false},
		{"simple", "key=value", "key", "value", false},
		{"with spaces", " key = value ", "key", "value", false},
		{"no equals", "keyvalue", "", "", true},
		{"empty key", "=value", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, value, err := ParseSelector(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSelector() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if key != tt.wantKey || value != tt.wantValue {
				t.Errorf("ParseSelector() = %q, %q, want %q, %q", key, value, tt.wantKey, tt.wantValue)
			}
		})
	}
}
