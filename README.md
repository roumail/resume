# resume

A python package containing the jinja templates for maintaining my CV. The CV
content is rendered to `html` and served locally using `jekyll` and converted to
`pdf` using `wkhtmltopdf`.

## Installation

To install the package for local work, you can use `uv pip install -e ."[dev]"`.

## Using it

`generate-resume --data-dir data --output-dir output` renders the made-up sample
CV in `data/`. Real CVs live in the private
[`cv-data`](https://github.com/roumail/cv-data) repository. Its script installs
this package from `main`, so a pushed change is used by the next CV. There are no
versioned releases.

## Useful commands
* Installing tools and packages 
    * uv venv .venv
    * uv pip install pip 
    * uv pip install .
    * source .venv/activate/bin
    * uv pip install -e .
    * uv pip install build
* python -m build (after having run uv pip install build)
* Check the sdist and dist `tar -tvf dist/resume-0.1.2.tar.gz` by looking at this for sdist and site-packages for the result of installing from the wheel

## Author

Rohail Taimour
