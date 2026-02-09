package node

import (
	"fmt"
	"strings"
)

// ParseNodeList parses a comma-separated list of node names
func ParseNodeList(s string) ([]string, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("invalid node list: no valid nodes specified")
	}
	return result, nil
}

// ParseSelector parses a key=value selector
func ParseSelector(s string) (key, value string, err error) {
	if s == "" {
		return "", "", nil
	}
	idx := strings.Index(s, "=")
	if idx < 0 {
		return "", "", fmt.Errorf("invalid selector format: expected key=value, got %q", s)
	}
	key = strings.TrimSpace(s[:idx])
	value = strings.TrimSpace(s[idx+1:])
	if key == "" || value == "" {
		return "", "", fmt.Errorf("invalid selector: key and value must be non-empty")
	}
	return key, value, nil
}
