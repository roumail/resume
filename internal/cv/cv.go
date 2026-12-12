// Package cv builds a CV from JSON files.
package cv

import (
	"fmt"
	"io"
)

const usage = `Usage:
  cv html    print the CV's HTML page

Run it in the cv-data repository; the CV's content comes from its data folder.
`

// Main runs the cv command and returns its exit status.
func Main(args []string, stdout, stderr io.Writer) int {
	if err := run(args, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "cv:", err)
		return 1
	}
	return 0
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 1 && args[0] == "html" {
		page, err := render("data")
		if err != nil {
			return err
		}
		_, err = io.WriteString(stdout, page)
		return err
	}
	fmt.Fprint(stderr, usage)
	return fmt.Errorf("unknown command")
}
