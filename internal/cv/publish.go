package cv

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"time"
)

const (
	toolRepo = "roumail/resume"
	pageRepo = "roumail/markdown-cv"
	siteRepo = "roumail/roumail.github.io"
)

var (
	websitePDF  = "https://www.rohailtaimour.com/uploads/resume.pdf"
	deployWait  = 5 * time.Minute
	deployRetry = 10 * time.Second
)

// Other repositories can have a data folder too: this one's is a made-up CV.
var dataRepo = regexp.MustCompile(`[:/]roumail/cv-data(\.git)?$`)

func publish(stdout, stderr io.Writer) error {
	root, err := repository()
	if err != nil {
		return err
	}
	if err := checkPublishable(root); err != nil {
		return err
	}
	page, pdf, err := makeCV(root)
	if err != nil {
		return err
	}
	if _, err := output("git", "-C", root, "push", "origin", "main"); err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "cv-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := publishPage(page, filepath.Join(dir, "page")); err != nil {
		return err
	}
	asset := filepath.Join(dir, "resume.pdf")
	if err := os.WriteFile(asset, pdf, 0o644); err != nil {
		return err
	}
	if _, err := output("gh", "release", "upload", "cv", "--repo", pageRepo, "--clobber", asset); err != nil {
		return err
	}
	return publishOnWebsite(pdf, stdout, stderr)
}

func checkPublishable(root string) error {
	// The URL as configured: git remote get-url applies insteadOf
	origin, err := output("git", "-C", root, "config", "--get", "remote.origin.url")
	if err != nil || !dataRepo.MatchString(origin) {
		return errors.New("the public CV is published from the cv-data repository")
	}
	changes, err := output("git", "-C", root, "status", "--porcelain")
	if err != nil {
		return err
	}
	if changes != "" {
		return errors.New("commit or stash your changes first")
	}
	branch, err := output("git", "-C", root, "branch", "--show-current")
	if err != nil {
		return err
	}
	if branch != "main" {
		return errors.New("the public CV is published from main")
	}

	// The templates are in this binary: an old one would publish an old design
	latest, err := latestRelease(toolRepo)
	if err != nil {
		return err
	}
	if version != latest {
		return fmt.Errorf("this is cv %s, and the latest is %s. Install it with:\n%s", version, latest, installCommand())
	}
	return nil
}

// installCommand moves the new binary into place: macOS kills a signed binary
// that was overwritten.
func installCommand() string {
	path, err := os.Executable()
	if err != nil {
		path = "cv"
	}
	return fmt.Sprintf("  gh release download --repo %s --pattern cv-%s-%s --output cv.new &&\n    chmod +x cv.new && mv cv.new '%s'",
		toolRepo, runtime.GOOS, runtime.GOARCH, path)
}

func latestRelease(repo string) (string, error) {
	return output("gh", "release", "view", "--repo", repo, "--json", "tagName", "--jq", ".tagName")
}

func publishPage(page, clone string) error {
	if _, err := output("git", "clone", "--quiet", "--depth", "1", "git@github.com:"+pageRepo+".git", clone); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(clone, "index.html"), []byte(page), 0o644); err != nil {
		return err
	}
	changes, err := output("git", "-C", clone, "status", "--porcelain")
	if err != nil || changes == "" {
		return err
	}
	if _, err := output("git", "-C", clone, "commit", "--quiet", "-m", "Update the CV", "index.html"); err != nil {
		return err
	}
	_, err = output("git", "-C", clone, "push", "--quiet", "origin", "main")
	return err
}

// publishOnWebsite deploys the website's current release again, because the
// website copies the released PDF when it deploys.
func publishOnWebsite(pdf []byte, stdout, stderr io.Writer) error {
	tag, err := latestRelease(siteRepo)
	if err != nil {
		return err
	}
	if _, err := output("gh", "workflow", "run", "deploy.yml", "--repo", siteRepo, "--field", "tag="+tag); err != nil {
		return err
	}
	fmt.Fprintln(stderr, "Waiting for the website to serve the new CV...")
	for deadline := time.Now().Add(deployWait); time.Now().Before(deadline); {
		time.Sleep(deployRetry)
		if live, err := download(fmt.Sprintf("%s?t=%d", websitePDF, time.Now().Unix())); err == nil && bytes.Equal(live, pdf) {
			fmt.Fprintln(stdout, "Live:", websitePDF)
			return nil
		}
	}
	return fmt.Errorf("the website still has the old CV. See: gh run list --repo %s --workflow deploy.yml", siteRepo)
}

func download(url string) ([]byte, error) {
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(resp.Body)
}
