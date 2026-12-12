// Package cv builds a CV from JSON files, as HTML and PDF, and publishes it.
package cv

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const usage = `Usage:
  cv build NAME    save a PDF for one application in the export folder next to
                   this repository; nothing goes online
  cv publish       push main, then update the public CV: its page, its
                   released PDF and the website
  cv html          print the CV's HTML page
  cv version       print the version

Run it in the cv-data repository; the CV's content comes from its data folder.
`

// version is the release's tag, set by tools/release.sh.
var version = "dev"

// Main runs the cv command and returns its exit status.
func Main(args []string, stdout, stderr io.Writer) int {
	if err := run(args, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "cv:", err)
		return 1
	}
	return 0
}

func run(args []string, stdout, stderr io.Writer) error {
	switch command := strings.Join(args, " "); {
	case command == "-h" || command == "--help" || command == "help":
		fmt.Fprint(stdout, usage)
		return nil
	case command == "version":
		fmt.Fprintln(stdout, version)
		return nil
	case command == "html":
		root, err := repository()
		if err != nil {
			return err
		}
		page, err := render(filepath.Join(root, "data"))
		if err != nil {
			return err
		}
		_, err = io.WriteString(stdout, page)
		return err
	case len(args) == 2 && args[0] == "build":
		return build(args[1], stdout)
	case command == "publish":
		return publish(stdout, stderr)
	}
	fmt.Fprint(stderr, usage)
	return errors.New("unknown command")
}

func repository() (string, error) {
	return output("git", "rev-parse", "--show-toplevel")
}

func build(name string, stdout io.Writer) error {
	root, err := repository()
	if err != nil {
		return err
	}
	_, pdf, err := makeCV(root)
	if err != nil {
		return err
	}
	export := filepath.Join(filepath.Dir(root), "export")
	if err := os.MkdirAll(export, 0o755); err != nil {
		return err
	}
	path := filepath.Join(export, "resume-"+name+"-"+time.Now().Format(time.DateOnly)+".pdf")
	if err := os.WriteFile(path, pdf, 0o644); err != nil {
		return err
	}
	fmt.Fprintln(stdout, path)
	return nil
}

// makeCV returns the CV's page and its PDF.
func makeCV(root string) (page string, pdf []byte, err error) {
	page, err = render(filepath.Join(root, "data"))
	if err != nil {
		return "", nil, err
	}
	dir, err := os.MkdirTemp("", "cv-")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "index.html"), filepath.Join(dir, "resume.pdf")
	if err := os.WriteFile(in, []byte(page), 0o644); err != nil {
		return "", nil, err
	}
	if _, err := output("wkhtmltopdf", "--quiet", "--encoding", "utf-8", in, out); err != nil {
		return "", nil, err
	}
	pdf, err = os.ReadFile(out)
	return page, pdf, err
}

// output runs a command and returns what it prints, without the last newline.
// Its error includes what the command wrote to stderr.
func output(name string, args ...string) (string, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w\n%s", strings.Join(cmd.Args, " "), err, stderr.String())
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}
