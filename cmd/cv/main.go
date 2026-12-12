// cv builds a CV from JSON files; see package cv.
package main

import (
	"os"

	"github.com/roumail/resume/internal/cv"
)

func main() {
	os.Exit(cv.Main(os.Args[1:], os.Stdout, os.Stderr))
}
