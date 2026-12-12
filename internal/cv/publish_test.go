package cv

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// world is a directory with clones of cv-data and markdown-cv, where GitHub
// is replaced by bare repositories and a gh that logs its calls, and the
// website by a local server. The test runs in the cv-data clone.
type world struct {
	t   *testing.T
	dir string
}

func newWorld(t *testing.T) world {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := world{t, dir}
	sample, err := filepath.Abs("../../data")
	if err != nil {
		t.Fatal(err)
	}

	w.write("gitconfig", `[user]
	name = Test
	email = test@example.com
[init]
	defaultBranch = main
[url "`+dir+`/github/"]
	insteadOf = git@github.com:roumail/
`)
	t.Setenv("GIT_CONFIG_GLOBAL", w.path("gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	w.git(".", "init", "-q", "--bare", "github/cv-data.git")
	w.git(".", "init", "-q", "--bare", "github/markdown-cv.git")
	w.git(".", "clone", "-q", "git@github.com:roumail/cv-data.git")
	w.git(".", "clone", "-q", "git@github.com:roumail/markdown-cv.git")
	if err := os.CopyFS(w.path("cv-data/data"), os.DirFS(sample)); err != nil {
		t.Fatal(err)
	}
	w.write("markdown-cv/index.html", "old page")
	for _, repo := range []string{"cv-data", "markdown-cv"} {
		w.git(repo, "add", ".")
		w.git(repo, "commit", "-q", "-m", "first")
		w.git(repo, "push", "-q", "origin", "main")
	}

	w.write("website.pdf", "old PDF")
	w.command("wkhtmltopdf", `for last; do in=$out out=$last; done
{ echo PDF of; cat "$in"; } >"$out"`)
	w.command("gh", `echo "$*" | sed "s| /.*/| |" >>"$WORLD/log"
for last; do :; done
case "$*" in
  "release upload"*) cp "$last" "$WORLD/released.pdf" ;;
  "release view --repo roumail/resume"*) echo v2.0.0 ;;
  "release view --repo roumail/roumail.github.io"*) echo v1.2.3 ;;
  "workflow run"*) [ -n "$DEPLOY_FAILS" ] || cp "$WORLD/released.pdf" "$WORLD/website.pdf" ;;
esac`)
	t.Setenv("WORLD", dir)
	t.Setenv("PATH", w.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"))

	site := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		http.ServeFile(rw, r, w.path("website.pdf"))
	}))
	t.Cleanup(site.Close)
	set(t, &websitePDF, site.URL)
	set(t, &deployWait, 200*time.Millisecond)
	set(t, &deployRetry, 10*time.Millisecond)
	set(t, &version, "v2.0.0")
	t.Chdir(w.path("cv-data"))
	return w
}

func set[T any](t *testing.T, p *T, v T) {
	old := *p
	*p = v
	t.Cleanup(func() { *p = old })
}

func (w world) path(name string) string { return filepath.Join(w.dir, name) }

func (w world) write(name, text string) {
	w.t.Helper()
	if err := os.WriteFile(w.path(name), []byte(text), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) command(name, script string) {
	w.t.Helper()
	if err := os.MkdirAll(w.path("bin"), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(w.path("bin/"+name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) git(dir string, args ...string) string {
	w.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = w.path(dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		w.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func (w world) publicPage() string { return w.git("github/markdown-cv.git", "show", "main:index.html") }
func (w world) pushed() string     { return w.git("github/cv-data.git", "log", "--format=%s", "main") }

func (w world) nothingWentOnline() {
	w.t.Helper()
	equal(w.t, "public page", w.publicPage(), "old page")
	equal(w.t, "commits on GitHub", w.pushed(), "first\n")
	if _, err := os.Stat(w.path("released.pdf")); err == nil {
		w.t.Error("a PDF was released")
	}
}

func TestBuildSavesPDFOnThisMachineOnly(t *testing.T) {
	w := newWorld(t)
	w.git("cv-data", "switch", "-q", "-c", "an-application")
	w.write("cv-data/data/main_content_data/summary.json", `{"summary": "Edited for a <em>job</em>"}`)

	status, stdout, stderr := cv(t, "build", "jnj")
	if status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}
	pdf := w.path("export/resume-jnj-" + time.Now().Format(time.DateOnly) + ".pdf")
	equal(t, "stdout", stdout, pdf+"\n")
	if !strings.Contains(read(t, pdf), "<p>Edited for a <em>job</em></p>") {
		t.Error("the PDF lacks the edit")
	}
	w.nothingWentOnline()
}

func TestPublishUpdatesEveryPlace(t *testing.T) {
	w := newWorld(t)
	w.write("cv-data/data/main_content_data/summary.json", `{"summary": "New summary"}`)
	w.git("cv-data", "commit", "-qam", "Update the summary")

	status, stdout, stderr := cv(t, "publish")
	if status != 0 {
		t.Fatalf("exit %d: %s", status, stderr)
	}
	equal(t, "commits on GitHub", w.pushed(), "Update the summary\nfirst\n")
	if !strings.Contains(w.publicPage(), "<p>New summary</p>") {
		t.Error("the public page is old")
	}
	equal(t, "website's PDF", read(t, w.path("website.pdf")), "PDF of\n"+w.publicPage())
	equal(t, "gh calls", read(t, w.path("log")), `release view --repo roumail/resume --json tagName --jq .tagName
release upload cv --repo roumail/markdown-cv --clobber resume.pdf
release view --repo roumail/roumail.github.io --json tagName --jq .tagName
workflow run deploy.yml --repo roumail/roumail.github.io --field tag=v1.2.3
`)
	equal(t, "stdout", stdout, "Live: "+websitePDF+"\n")
}

func TestPublishReportsWebsiteThatStaysOld(t *testing.T) {
	newWorld(t)
	t.Setenv("DEPLOY_FAILS", "1")
	status, _, stderr := cv(t, "publish")
	if status != 1 || !strings.Contains(stderr, "the website still has the old CV") {
		t.Errorf("exit %d: %s", status, stderr)
	}
}

func TestPublishRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		change func(world)
		want   string
	}{
		"another repository": {func(w world) {
			w.git("cv-data", "remote", "set-url", "origin", "git@github.com:roumail/resume.git")
		}, "published from the cv-data repository"},
		"uncommitted changes": {func(w world) { w.write("cv-data/data/new.json", "") }, "commit or stash your changes first"},
		"another branch":      {func(w world) { w.git("cv-data", "switch", "-q", "-c", "an-application") }, "published from main"},
		"an old version":      {func(w world) { set(w.t, &version, "v1.0.0") }, "this is cv v1.0.0, and the latest is v2.0.0"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			c.change(w)
			status, _, stderr := cv(t, "publish")
			if status != 1 || !strings.Contains(stderr, c.want) {
				t.Errorf("exit %d: %s", status, stderr)
			}
			w.nothingWentOnline()
		})
	}
}
