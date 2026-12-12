# resume

`cv` builds my CV from JSON files and publishes it.

```bash
cv build jnj    # save a PDF for one application on this machine
cv publish      # update the public CV everywhere, the website included
cv html         # print the HTML page
```

Run it in [`cv-data`](https://github.com/roumail/cv-data), which holds the CV's
content. `data/` here is a made-up sample.

## Install

`cv` needs `git`, [`gh`](https://cli.github.com) (logged in) and `wkhtmltopdf`.
Download the latest release into a folder on your `PATH`:

```bash
gh release download --repo roumail/resume --pattern cv-darwin-arm64 --output cv.new &&
  chmod +x cv.new && mv cv.new ~/.local/bin/cv
```

That is the one for a Mac with Apple silicon; there are also `cv-darwin-amd64`,
`cv-linux-arm64` and `cv-linux-amd64`. Run the same command to update.
`cv publish` only runs with the latest release.

## Change the design

The templates and `styles.css` are in `internal/cv/templates`. To see a change on
the sample CV, open the page this writes:

```bash
go run ./cmd/cv html > output.html
```

To see it on the real CV:

```bash
go build -o ~/cv-dev ./cmd/cv
cd ../cv-data && ~/cv-dev build preview
```

`go test ./...` compares the sample's page with a saved copy. After a change that
is meant to alter the page, save it again:

```bash
go run ./cmd/cv html > internal/cv/testdata/sample.html
```

## Release

A design change reaches the CV with a release. Push `main`, wait for CI, then:

```bash
tools/release.sh patch     # or minor, major; add --dry-run to only look
```

Then [install](#install) it. The binaries are public, so keep personal details
out of this repository.
