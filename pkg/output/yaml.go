package output

import (
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// YAML renders data as YAML
func YAML(w io.Writer, v interface{}) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(w, string(data))
	return err
}
