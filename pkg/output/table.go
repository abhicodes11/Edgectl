package output

import (
	"bytes"
	"fmt"
	"io"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
)

var (
	successColor = color.New(color.FgGreen)
	errorColor   = color.New(color.FgRed)
	warnColor    = color.New(color.FgYellow)
)

// Table renders data as an aligned table
func Table(w io.Writer, headers []string, rows [][]string, colorize bool) {
	buf := &bytes.Buffer{}
	table := tablewriter.NewWriter(buf)
	table.SetHeader(headers)
	table.SetBorder(false)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")
	table.SetNoWhiteSpace(true)

	for _, row := range rows {
		if colorize && len(row) >= 2 {
			// Colorize status column (typically index 1)
			status := row[1]
			switch status {
			case "Ready", "Running", "Succeeded":
				row[1] = successColor.Sprint(status)
			case "NotReady", "Failed", "Error", "Pending":
				row[1] = errorColor.Sprint(status)
			}
		}
		table.Append(row)
	}
	table.Render()
	fmt.Fprint(w, buf.String())
}

// Success prints success message in green
func Success(w io.Writer, format string, args ...interface{}) {
	fmt.Fprintln(w, successColor.Sprintf(format, args...))
}

// Error prints error message in red
func Error(w io.Writer, format string, args ...interface{}) {
	fmt.Fprintln(w, errorColor.Sprintf(format, args...))
}

// Warn prints warning message in yellow
func Warn(w io.Writer, format string, args ...interface{}) {
	fmt.Fprintln(w, warnColor.Sprintf(format, args...))
}
