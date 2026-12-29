# WCA Competitor List

English | [ภาษาไทย](README.th.md)

Makes printable check-in lists (PDF) for a [World Cube Association](https://www.worldcubeassociation.org/) competition.

**Open it here: https://cristcuber.github.io/wca-competitor-list/**

There is nothing to install. The page runs in your browser: it reads the competitor list from the WCA website and makes the PDFs on your device.

## How to use

1. Enter the competition ID (the last part of the competition's WCA page URL), or paste the whole link.
2. Press **Load competition**.
3. If any first-timer names are listed as wrong, fix them on the WCA website, then load the competition again.
4. Preview the lists, then download one PDF or both in a zip file.

## What you get

| File | Who is in it |
|---|---|
| `<competition ID>-check-in-first-timer.pdf` | Competitors without a WCA ID |
| `<competition ID>-check-in-returner.pdf` | Competitors with a WCA ID |

- Only accepted registrations are included. Staff who are registered but do not compete are left out.
- Names are sorted alphabetically and grouped by first letter. Only the English name is printed.
- The columns are ID, WCA ID, Name, Gender, Country, Sign and Remark. **Sign** and **Remark** are left blank to fill in by hand.

### First-timer name check

A first-timer whose name has one of these problems is **left out of the PDF** until the name is fixed:

| Problem | Example of a correct name |
|---|---|
| No space before the local name | `Somchai Jaidee (สมชาย ใจดี)` |
| No surname | `Somchai Jaidee` |
| Double space | `Somchai Jaidee` |
| No English name | `Somchai Jaidee (สมชาย ใจดี)` |
| A word does not start with a capital letter | `Somchai Jaidee` |

Names of returning competitors are not checked.

## Run it on your computer

You need [Go](https://go.dev/dl/) 1.19 or later.

```bash
go run ./cmd
```

This opens a local version of the page at http://127.0.0.1:8080, or on a free port if that one is taken. Press Ctrl+C to stop it.

| Option | What it does |
|---|---|
| `-addr 127.0.0.1:9000` | Uses another address |
| `-no-browser` | Does not open the browser |
| `-cli` | Asks for the competition ID in the terminal and writes the PDFs next to the program |

Build the program before you use `-cli`. With `go run`, the program is in a temporary folder, and so are the PDFs.

```bash
go build -o dist/wca-competitor-list ./cmd
```

```bash
./dist/wca-competitor-list -cli
```

## Development

| Folder | Contents |
|---|---|
| `generater/` | Reads the WCA data, checks names, and makes the PDFs and the zip file |
| `web/` | The local web page, and the style and theme shared with the GitHub Pages site |
| `site/` | The GitHub Pages site and its build script |
| `cmd/` | The local program; `cmd/wasm/` is the browser version (WebAssembly) |

The page exists twice: `web/index.html` (local) and `site/index.html` with `site/app.js` (GitHub Pages). Change both to keep them the same.

Run the tests:

```bash
go test ./...
```

Build the GitHub Pages site. This replaces everything in `dist/`:

```bash
site/build.sh
```

View it at http://localhost:8090:

```bash
python3 -m http.server 8090 --directory dist
```

A push to `main` tests the code and publishes the site ([workflow](.github/workflows/pages.yml)).
