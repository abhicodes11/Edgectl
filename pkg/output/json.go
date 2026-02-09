package output

import (
	"encoding/json"
	"fmt"
	"io"
)

// JSON renders data as pretty-printed JSON
func JSON(w io.Writer, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}
