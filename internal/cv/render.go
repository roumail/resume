package cv

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed templates
var templates embed.FS

type content struct {
	Title   string
	Summary string
	OG      struct {
		URL         string `json:"cv_url"`
		Image       string `json:"gravatar_link"`
		Description string `json:"og_description"`
	}
	Sidebar struct {
		Tags struct {
			Titles   []string
			Location string
			Contact  string // page to link to instead of showing Email
			Email    string
			Website  string
			LinkedIn string
			GitHub   string
		}
		Education []struct {
			Degree      string
			Institution string
			Year        string
			Comments    []string
		}
		Competencies    []entry `json:"technical_competencies"`
		PersonalDetails []entry `json:"personal_details"`
	}
	Jobs []struct {
		Title   string
		Company string
		Start   string `json:"start_date"`
		End     string `json:"end_date"`
	}
	Sections []struct {
		Title string `json:"section_title"`
		Items []struct {
			Title    string
			URL      string
			Role     string
			Duration string
			Details  []string
		}
	}
}

type entry struct{ Key, Value string }

// render returns the CV's HTML page, from the JSON files in dataDir.
func render(dataDir string) (string, error) {
	c := content{Title: "Rohail Taimour"}
	var summary struct{ Summary string }
	for _, f := range []struct {
		path string
		into any
	}{
		{"og_tags.json", &c.OG},
		{"sidebar/sidebar.json", &c.Sidebar},
		{"main_content_data/summary.json", &summary},
		{"main_content_data/job_history.json", &c.Jobs},
		{"main_content_data/projects.json", &c.Sections},
	} {
		path := filepath.Join(dataDir, f.path)
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if err := json.Unmarshal(b, f.into); err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
	}
	c.Summary = summary.Summary

	page, err := parseTemplates()
	if err != nil {
		return "", err
	}
	var html strings.Builder
	if err := page.ExecuteTemplate(&html, "base.tmpl", c); err != nil {
		return "", err
	}
	return html.String(), nil
}

// parseTemplates names each template by its path in templates/. It uses
// text/template because the CV's data contains HTML, such as <strong>.
func parseTemplates() (*template.Template, error) {
	root := template.New("").Funcs(template.FuncMap{"join": strings.Join})
	err := fs.WalkDir(templates, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templates.ReadFile(path)
		if err != nil {
			return err
		}
		text := strings.TrimSuffix(string(b), "\n")
		_, err = root.New(strings.TrimPrefix(path, "templates/")).Parse(text)
		return err
	})
	return root, err
}
