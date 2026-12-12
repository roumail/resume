package cv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cv(t *testing.T, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	var out, errs strings.Builder
	status = Main(args, &out, &errs)
	return status, out.String(), errs.String()
}

func equal(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\ngot:  %q\nwant: %q", what, got, want)
	}
}

func read(t *testing.T, path ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHTMLOfSampleCV(t *testing.T) {
	want := read(t, "testdata/sample.html")
	t.Chdir("../..")
	status, got, stderr := cv(t, "html")
	if status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}
	equal(t, "page", got, want)
}

func TestContactLinkReplacesEmail(t *testing.T) {
	w := newWorld(t)
	w.write("cv-data/data/sidebar/sidebar.json",
		`{"tags": {"email": "alex.example@example.com", "contact": "https://example.com/contact/"}}`)
	status, page, stderr := cv(t, "html")
	if status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}
	if !strings.Contains(page, `<a href="https://example.com/contact/">Contact me</a> |`) {
		t.Error("the page has no contact link")
	}
	if strings.Contains(page, "alex.example@example.com") {
		t.Error("the page shows the email address")
	}
}

func TestMissingDataFileIsNamed(t *testing.T) {
	w := newWorld(t)
	w.git("cv-data", "rm", "-q", "data/og_tags.json")
	status, _, stderr := cv(t, "html")
	if status != 1 || !strings.Contains(stderr, "data/og_tags.json") {
		t.Errorf("exit %d: %s", status, stderr)
	}
}

func TestUnknownCommandShowsUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"build"}, {"build", "a", "b"}, {"publish", "now"}} {
		status, _, stderr := cv(t, args...)
		if status != 1 || !strings.Contains(stderr, "cv build NAME") {
			t.Errorf("%q: exit %d: %s", args, status, stderr)
		}
	}
}
