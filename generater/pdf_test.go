package generater

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jung-kurt/gofpdf"
)

func TestFirstLetter(t *testing.T) {
	tests := map[string]string{
		"Anna":   "A",
		"de":     "D", // lower case is grouped with upper case
		"Đặng":   "D", // accented letters are grouped with the plain ones
		"ánh":    "A",
		"Łukasz": "L",
		"สมชาย":  "ส",
		"":       "",
	}
	for in, want := range tests {
		if got := firstLetter(in); got != want {
			t.Errorf("firstLetter(%q) = %q, want %q", in, got, want)
		}
	}
}

func rowsNamed(names ...string) []Row {
	var rows []Row
	for _, n := range names {
		rows = append(rows, Row{Name: n})
	}
	return rows
}

func manyRows(n int) []Row {
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{ID: fmt.Sprint(i + 1), Name: fmt.Sprintf("Anna Smith%03d", i), LocalName: "น้ำผึ้ง ใจดี"}
	}
	return rows
}

func TestIsThai(t *testing.T) {
	for in, want := range map[string]bool{
		"สมชาย ใจดี":   true,
		"สมชาย J. (2)": true,
		"Somchai":      false,
		"":             false,
		"王小明":          false,
		"สมชาย 王":      false,
	} {
		if got := isThai(in); got != want {
			t.Errorf("isThai(%q) = %v, want %v", in, got, want)
		}
	}
}

// The columns must fill the table: the line on its right is at tableWidth.
func TestLayoutWidths(t *testing.T) {
	for name, l := range map[string]layout{"first-timer": firstTimerLayout, "returner": returnerLayout} {
		sum := letterWidth
		for _, c := range l.columns {
			sum += c.width
		}
		if math.Abs(sum-tableWidth) > 0.001 {
			t.Errorf("%s: columns are %v mm wide, want %v", name, sum, tableWidth)
		}
	}
}

func TestRowsPerPage(t *testing.T) {
	for _, tt := range []struct{ n, perPage, want int }{
		{0, 33, 33},
		{1, 33, 33}, // a short only page stays as it is
		{33, 33, 33},
		{34, 33, 34}, // 1 or 2 left over: they go on the page before
		{35, 33, 35},
		{36, 33, 33}, // 3 left over: a page of their own
		{67, 33, 34},
		{68, 33, 34}, // 2 left over: one on each of the 2 pages
		{24, 22, 24},
	} {
		if got := rowsPerPage(tt.n, tt.perPage); got != tt.want {
			t.Errorf("rowsPerPage(%d, %d) = %d, want %d", tt.n, tt.perPage, got, tt.want)
		}
	}
}

var pageObject = regexp.MustCompile(`/Type /Page\b[^s]`)

func pdfPages(t *testing.T, key string, rows []Row) int {
	t.Helper()
	var buf bytes.Buffer
	if err := WritePDF(&buf, File{Key: key, Label: "Test", Name: "Test.pdf", Competition: "Test Open 2026", Rows: rows}); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-")) {
		t.Fatalf("output is not a PDF: %q", buf.Bytes()[:20])
	}
	return len(pageObject.FindAll(buf.Bytes(), -1))
}

func TestWritePDF(t *testing.T) {
	for _, tt := range []struct {
		key     string
		n, want int
	}{
		{returnerKey, 0, 1},
		{returnerKey, 33, 1},
		{returnerKey, 35, 1},
		{returnerKey, 36, 2},
		{returnerKey, 101, 3},
		{returnerKey, 102, 4},
		{firstTimerKey, 0, 1},
		{firstTimerKey, 24, 1},
		{firstTimerKey, 25, 2},
	} {
		if got := pdfPages(t, tt.key, manyRows(tt.n)); got != tt.want {
			t.Errorf("%d in the %s list: %d pages, want %d", tt.n, tt.key, got, tt.want)
		}
	}
	if got := pdfPages(t, firstTimerKey, rowsNamed("Anna Smith", "Đặng Ánh", "")); got != 1 {
		t.Errorf("3 competitors: %d pages, want 1", got)
	}
}

func TestSplitSheets(t *testing.T) {
	for _, tt := range []struct {
		rows, toFix, perPage int
		want                 string // rows+toFix of every page
	}{
		{0, 0, 10, "0+0"},
		{10, 0, 10, "10+0"},
		{11, 0, 10, "10+0 1+0"},
		{0, 2, 10, "0+2"},
		{5, 4, 10, "5+4"},
		{5, 5, 10, "5+4 0+1"}, // the bar takes a row
		{9, 1, 10, "9+0 0+1"}, // no bar without a name below it
		{10, 1, 10, "10+0 0+1"},
		{0, 20, 10, "0+9 0+9 0+2"},
	} {
		var got []string
		for _, s := range splitSheets(make([]Row, tt.rows), make([]NameIssue, tt.toFix), tt.perPage) {
			got = append(got, fmt.Sprintf("%d+%d", len(s.rows), len(s.toFix)))
		}
		if g := strings.Join(got, " "); g != tt.want {
			t.Errorf("%d rows and %d to fix: %s, want %s", tt.rows, tt.toFix, g, tt.want)
		}
	}
}

func TestWritePDFToFix(t *testing.T) {
	toFix := func(names ...string) (all []NameIssue) {
		for i, n := range names {
			all = append(all, NameIssue{RegistrantID: i + 1, Name: n, Problem: "No surname"})
		}
		return all
	}
	for _, tt := range []struct {
		n, want int
		toFix   []NameIssue
	}{
		{0, 1, toFix("Mono")},
		{22, 1, toFix("Mono")}, // a full page: the rows are made lower
		{20, 2, toFix("Mono", "สมชาย ใจดี", "王小明", "Zed Last(ซี)", "")},
	} {
		var buf bytes.Buffer
		f := File{Key: firstTimerKey, Rows: manyRows(tt.n), ToFix: tt.toFix, Loaded: time.Now()}
		if err := WritePDF(&buf, f); err != nil {
			t.Fatal(err)
		}
		if got := len(pageObject.FindAll(buf.Bytes(), -1)); got != tt.want {
			t.Errorf("%d and %d to fix: %d pages, want %d", tt.n, len(tt.toFix), got, tt.want)
		}
	}
}

func TestSplitName(t *testing.T) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetFont("Helvetica", "", 10)
	for in, want := range map[string]string{
		"Mohamad Adrian Syahirin Bin Faizal": "Mohamad Adrian|Syahirin Bin Faizal",
		"Anna Smith":                         "Anna|Smith",
		"Mono":                               "Mono",
	} {
		if got := strings.Join(splitName(pdf, in), "|"); got != want {
			t.Errorf("splitName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWritePDFTitle(t *testing.T) {
	var buf bytes.Buffer
	if err := WritePDF(&buf, File{Name: "C-check-in-returner.pdf"}); err != nil {
		t.Fatal(err)
	}
	// gofpdf writes a UTF-8 title as UTF-16BE with a byte order mark.
	var title bytes.Buffer
	title.WriteString("/Title (\xfe\xff")
	for _, r := range "C-check-in-returner.pdf" {
		title.Write([]byte{0, byte(r)})
	}
	if !bytes.Contains(buf.Bytes(), title.Bytes()) {
		t.Error("the PDF has no title with the file name")
	}
}
