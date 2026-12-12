# resume

`cv` builds my CV from JSON files, as an HTML page and a PDF, and publishes it.
It is one Go binary with the templates and the style sheet inside. The CV's
content isn't in it: that lives in the private
[`cv-data`](https://github.com/roumail/cv-data) repository, and `data/` here is a
made-up sample.

```bash
cv build jnj    # a PDF for one application, saved on this machine
cv publish      # update the public CV everywhere, the website included
cv html         # print the HTML page
```

`cv-data`'s README says how to change the CV and what publishing updates.

## Install

`cv` needs `git`, [`gh`](https://cli.github.com) (logged in) and `wkhtmltopdf`
(0.12.6 at time of writing). Download the latest release, here for a Mac with
Apple silicon, into a folder on your `PATH`:

```bash
gh release download --repo roumail/resume --pattern cv-darwin-arm64 --output cv.new &&
  chmod +x cv.new && mv cv.new ~/.local/bin/cv
```

The other binaries are `cv-darwin-amd64`, `cv-linux-arm64` and `cv-linux-amd64`.
Run the same command to update: `cv publish` refuses to run when a newer release
exists, so that the public CV never gets an old design.

## Change the design

The templates and `styles.css` are in `internal/cv/templates`. To see a change,
render the sample CV and open it in a browser:

```bash
go run ./cmd/cv html > output.html
```

To see it with the real CV, run a build of your own in `cv-data`:

```bash
go build -o ~/cv-dev ./cmd/cv
cd ../cv-data && ~/cv-dev build preview
```

The templates print the data as it is, because it contains HTML such as
`<strong>`. `go test ./...` compares the sample's page with
`internal/cv/testdata/sample.html`: when a change is meant to alter the page,
run `go run ./cmd/cv html > internal/cv/testdata/sample.html`.

## Release

The binaries are public, so nothing personal belongs in this repository: CI looks
for secrets in its whole history, and `pre-commit install` adds the same check to
each commit. Neither finds a phone number or an address.

Push `main`, wait for CI, then:

```bash
tools/release.sh patch     # or minor, major; add --dry-run to only look
```

It builds the binaries and publishes them in a GitHub Release. Then
[install](#install) it.
