# Cubing Check-in Sheets

English | [ภาษาไทย](README.th.md)

Makes printable check-in lists (PDF) for a [World Cube Association](https://www.worldcubeassociation.org/) competition.

**Open it here: https://cristcuber.github.io/cubing-check-in-sheets/**

There is nothing to install. The page runs in your browser: it reads the competitor list from the WCA website and makes the PDFs on your device.

## How to use

1. Enter the competition ID (the last part of the competition's WCA page URL), or paste the whole link.
2. Press **Load competition**.
3. If any first-timer names are listed as wrong, fix them on the WCA website. The page checks again by itself every minute, or at once if you press **Check now**.
4. Preview the lists, then download one PDF or both in a zip file.

## What you get

| File | Who is in it |
|---|---|
| `<competition ID>-check-in-first-timer.pdf` | Competitors without a WCA ID |
| `<competition ID>-check-in-returner.pdf` | Competitors with a WCA ID |

- Only accepted registrations are included. Staff who are registered but do not compete are left out.
- Every page shows the competition's name and date, the number of competitors and the page number. At the bottom is the time the data came from WCA, to tell an old print from a new one.
- Names are sorted alphabetically and grouped by first letter. Accents do not matter: `Łukasz` is under L.
- The first-timer list shows the ID, name, gender and country. The Thai name, if there is one, is under the English name to compare with an ID card. Local names in other scripts are not printed.
- The returner list shows the ID, name, WCA ID and country.
- Both lists have blank **Sign** and **Remark** columns to fill in by hand.

### First-timer name check

A first-timer whose name has one of these problems is in a **separate table at the end of the first-timer list** until the name is fixed. The table shows what is wrong and has the same **Sign** and **Remark** columns, so the person can still check in:

| Problem | Example of a correct name |
|---|---|
| No space before the local name | `Somchai Jaidee (สมชาย ใจดี)` |
| No surname | `Somchai Jaidee` |
| Double space | `Somchai Jaidee` |
| No English name | `Somchai Jaidee (สมชาย ใจดี)` |
| A word does not start with a capital letter | `Somchai Jaidee` |

- Names of returning competitors are not checked.
- Characters that cannot be seen, such as a zero-width space copied along with a name, are left out of the lists.
- A name in letters that the PDF fonts do not have, such as Chinese, is printed as `(see ID on WCA)` in this table.

### After you fix a name

A fixed name can take about 1 minute to show up, because the WCA website keeps its registration list that long. If that list cannot be read, the names come from the competition's [WCIF](https://github.com/thewca/wcif/blob/stable/specification.md) instead and can be 5 minutes old. The page says how long it can take.

While there are names to fix, the page shows when it last checked and what it found. It waits while you are in another tab, and checks when you come back. When all names are fixed, it says so and stops.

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
go build -o dist/cubing-check-in-sheets ./cmd
```

```bash
./dist/cubing-check-in-sheets -cli
```

## Development

| Folder | Contents |
|---|---|
| `generater/` | Reads the WCA data, checks names, and makes the PDFs and the zip file |
| `web/` | The local web page. `web/assets/` has the style, the theme and the check for fixed names, shared with the GitHub Pages site |
| `site/` | The GitHub Pages site and its build script |
| `cmd/` | The local program; `cmd/wasm/` is the browser version (WebAssembly) |

The page exists twice: `web/index.html` (local) and `site/index.html` with `site/app.js` (GitHub Pages). Change both to keep them the same.

Before every release, raise the version next to the title in both, and give the commit the same git tag.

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
