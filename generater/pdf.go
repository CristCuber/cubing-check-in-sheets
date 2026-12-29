package generater

import (
	_ "embed"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jung-kurt/gofpdf"
)

//go:embed fonts/NotoSans-Regular.ttf
var notoSans []byte

//go:embed fonts/NotoSans-Bold.ttf
var notoSansBold []byte

// Noto Sans has no Thai letters. Prompt's licence (SIL OFL 1.1) is inside the
// font file.
//
//go:embed fonts/Prompt-Regular.ttf
var prompt []byte

const (
	font     = "NotoSans"
	thaiFont = "Prompt"
)

// The page, in mm on A4.
const (
	marginLeft  = 10.0
	tableWidth  = 190.0
	tableTop    = 34.0 // of the first competitor; the column names are above it
	tableBottom = 284.0
	headHeight  = 7.0
	letterWidth = 7.0 // the column with the first letter of the names
	cellPadding = 1.2
)

const mmPerPoint = 25.4 / 72

// column is one column of the table after the letter. A column without text
// is a box to write in by hand.
type column struct {
	title string
	width float64
	text  func(Row) string
}

// layout is how a kind of check-in list looks.
type layout struct {
	columns   []column
	rows      int  // competitors on a full page
	localName bool // print the local name under the English one
}

var (
	idColumn      = column{"ID", 9, func(r Row) string { return r.ID }}
	genderColumn  = column{"Gender", 14, func(r Row) string { return r.Gender }}
	wcaIDColumn   = column{"WCA ID", 23, func(r Row) string { return r.WCAID }}
	countryColumn = column{"Country", 15.5, func(r Row) string { return r.Country }}
	signColumn    = column{title: "Sign", width: 38}
	remarkColumn  = column{title: "Remark", width: 45}

	// First-timers have no WCA ID yet, and their names are compared with an
	// ID card, so they get the local name and higher rows instead.
	firstTimerLayout = layout{
		columns:   []column{idColumn, nameColumn(61.5), genderColumn, countryColumn, signColumn, remarkColumn},
		rows:      22,
		localName: true,
	}
	returnerLayout = layout{
		columns: []column{idColumn, nameColumn(52.5), wcaIDColumn, countryColumn, signColumn, remarkColumn},
		rows:    33,
	}
)

const nameTitle = "Name"

func nameColumn(width float64) column {
	return column{nameTitle, width, func(r Row) string { return r.Name }}
}

func layoutOf(f File) layout {
	if f.Key == firstTimerKey {
		return firstTimerLayout
	}
	return returnerLayout
}

// rowsPerPage is how many of n competitors go on a page that normally holds
// perPage. If the last page would have only one or two, the rows are made a
// little lower so that they fit on the pages before it.
func rowsPerPage(n, perPage int) int {
	const few = 2
	fullPages, left := n/perPage, n%perPage
	if fullPages == 0 || left == 0 || left > few {
		return perPage
	}
	return perPage + (left+fullPages-1)/fullPages
}

// WritePDF renders a check-in file as an A4 PDF.
func WritePDF(w io.Writer, f File) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes(font, "", notoSans)
	pdf.AddUTF8FontFromBytes(font, "B", notoSansBold)
	pdf.AddUTF8FontFromBytes(thaiFont, "", prompt)
	// PDF viewers show the title, which matters when the PDF has no file
	// name of its own (the browser version shows it from a blob: URL).
	pdf.SetTitle(f.Name, true)

	l := layoutOf(f)
	lines := len(f.Rows)
	if len(f.ToFix) > 0 {
		lines += 1 + len(f.ToFix) // 1 for the bar above them
	}
	perPage := rowsPerPage(lines, l.rows)
	height := (tableBottom - tableTop) / float64(perPage)
	sheets := splitSheets(f.Rows, f.ToFix, perPage)
	for i, s := range sheets {
		pdf.AddPage()
		drawHeader(pdf, f, i+1, len(sheets))
		drawTable(pdf, l, s.rows, height)
		if len(s.toFix) > 0 {
			drawToFix(pdf, l, s.toFix, len(f.ToFix), tableTop+float64(len(s.rows))*height, height)
		}
		drawFooter(pdf, f)
	}
	return pdf.Output(w)
}

// sheet is what goes on one page.
type sheet struct {
	rows  []Row
	toFix []NameIssue // below the rows, under a bar that takes the room of a row
}

// splitSheets divides the competitors, then the ones whose name must be
// fixed, over pages of perPage rows. There is at least one page.
func splitSheets(rows []Row, toFix []NameIssue, perPage int) []sheet {
	var sheets []sheet
	for len(rows) > 0 || len(sheets) == 0 {
		n := min(len(rows), perPage)
		sheets = append(sheets, sheet{rows: rows[:n]})
		rows = rows[n:]
	}
	room := perPage - len(sheets[len(sheets)-1].rows) - 1
	for len(toFix) > 0 {
		if room < 1 {
			sheets = append(sheets, sheet{})
			room = perPage - 1
		}
		n := min(len(toFix), room)
		sheets[len(sheets)-1].toFix = toFix[:n]
		toFix = toFix[n:]
		room = 0
	}
	return sheets
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// drawFooter prints when the data was loaded, to tell an old print from a
// new one.
func drawFooter(pdf *gofpdf.Fpdf, f File) {
	if f.Loaded.IsZero() {
		return
	}
	pdf.SetFont(font, "", 8)
	s := "WCA data: " + f.Loaded.Format("2 Jan 2006 15:04")
	pdf.Text(marginLeft+tableWidth-pdf.GetStringWidth(s), 290, s)
}

func drawHeader(pdf *gofpdf.Fpdf, f File, page, pages int) {
	const gap = 5
	right := func(y float64, s string) float64 {
		width := pdf.GetStringWidth(s)
		pdf.Text(marginLeft+tableWidth-width, y, s)
		return tableWidth - width - gap
	}

	pdf.SetFont(font, "B", 15)
	room := right(16, f.Label)
	fitText(pdf, "B", 15, room, f.Competition)
	pdf.Text(marginLeft, 16, f.Competition)

	pdf.SetFont(font, "", 10)
	competitors := "competitors"
	if len(f.Rows) == 1 {
		competitors = "competitor"
	}
	count := fmt.Sprintf("%d %s", len(f.Rows), competitors)
	if len(f.ToFix) > 0 {
		count += fmt.Sprintf(" + %d to fix", len(f.ToFix))
	}
	right(22, fmt.Sprintf("%s  ·  Page %d of %d", count, page, pages))
	sub := "Check-in"
	if f.Dates != "" {
		sub += "  ·  " + f.Dates
	}
	pdf.Text(marginLeft, 22, sub)
}

// drawTable draws the column names and the competitors of one page.
func drawTable(pdf *gofpdf.Fpdf, l layout, rows []Row, rowHeight float64) {
	const top = tableTop
	const right = marginLeft + tableWidth
	bottom := top + float64(len(rows))*rowHeight

	pdf.SetFillColor(205, 205, 205)
	pdf.Rect(marginLeft, top-headHeight, tableWidth, headHeight, "F")
	x := marginLeft + letterWidth
	for _, c := range l.columns {
		fitText(pdf, "B", 9, c.width-2*cellPadding, c.title)
		pdf.Text(x+cellPadding, top-2.2, c.title)
		x += c.width
	}

	// Every other row is grey, so people sign on their own line.
	drawStripes(pdf, len(rows), top, rowHeight)

	// The letter comes before the first name of every letter and again at the
	// top of a page, with a strong line above it.
	letter := ""
	for i, row := range rows {
		y := top + float64(i)*rowHeight
		if first := firstLetter(row.Name); i == 0 || first != letter {
			letter = first
			strongLine(pdf)
			pdf.Line(marginLeft, y, right, y)
			pdf.SetFont(font, "B", 13)
			pdf.Text(marginLeft+cellPadding, y+5.3, letter)
		} else {
			thinLine(pdf, y)
		}
		drawRow(pdf, l, row, "", y, rowHeight)
	}
	drawBoxes(pdf, l, top, bottom)
}

// drawToFix draws the people whose name must be fixed, below the table that
// ends at y. They can sign too: the name may still be wrong on the day.
func drawToFix(pdf *gofpdf.Fpdf, l layout, toFix []NameIssue, total int, y, rowHeight float64) {
	const barHeight = 6.5
	top := y + rowHeight
	pdf.SetFillColor(45, 45, 45)
	pdf.Rect(marginLeft, top-barHeight, tableWidth, barHeight, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont(font, "B", 9)
	pdf.Text(marginLeft+2, top-2.1, fmt.Sprintf("Name must be fixed on WCA first (%d)", total))
	pdf.SetTextColor(0, 0, 0)

	drawStripes(pdf, len(toFix), top, rowHeight)
	for i, m := range toFix {
		y := top + float64(i)*rowHeight
		if i > 0 {
			thinLine(pdf, y)
		}
		row := Row{ID: fmt.Sprint(m.RegistrantID), Name: m.Name, Gender: m.Gender, Country: m.Country}
		pdf.SetFont(font, "B", 13)
		pdf.Text(marginLeft+2.4, y+rowHeight/2+1.7, "!")
		drawRow(pdf, l, row, m.Problem, y, rowHeight)
	}
	drawBoxes(pdf, l, top, top+float64(len(toFix))*rowHeight)
}

func drawStripes(pdf *gofpdf.Fpdf, n int, top, rowHeight float64) {
	pdf.SetFillColor(232, 232, 232)
	for i := 0; i < n; i += 2 {
		pdf.Rect(marginLeft+letterWidth, top+float64(i)*rowHeight, tableWidth-letterWidth, rowHeight, "F")
	}
}

func thinLine(pdf *gofpdf.Fpdf, y float64) {
	pdf.SetDrawColor(165, 165, 165)
	pdf.SetLineWidth(0.2)
	pdf.Line(marginLeft+letterWidth, y, marginLeft+tableWidth, y)
}

// drawBoxes draws the line under a table, its side lines and boxes around
// the columns to write in.
func drawBoxes(pdf *gofpdf.Fpdf, l layout, top, bottom float64) {
	const right = marginLeft + tableWidth
	strongLine(pdf)
	pdf.Line(marginLeft, bottom, right, bottom)
	pdf.SetDrawColor(110, 110, 110)
	pdf.SetLineWidth(0.25)
	pdf.Line(marginLeft, top, marginLeft, bottom)
	x := marginLeft + letterWidth
	for _, c := range l.columns {
		if c.text == nil {
			pdf.Line(x, top, x, bottom)
		}
		x += c.width
	}
	pdf.Line(right, top, right, bottom)
}

func strongLine(pdf *gofpdf.Fpdf) {
	pdf.SetDrawColor(60, 60, 60)
	pdf.SetLineWidth(0.4)
}

// drawRow writes one competitor. A note goes where the local name would be.
func drawRow(pdf *gofpdf.Fpdf, l layout, row Row, note string, y, height float64) {
	middle := y + height/2 + 1.3 // baseline of a single line of text
	x := marginLeft + letterWidth
	for _, c := range l.columns {
		if c.text != nil {
			room := c.width - 2*cellPadding
			if c.title == nameTitle {
				drawName(pdf, l, row, note, x+cellPadding, y, height, room)
			} else {
				text := c.text(row)
				fitText(pdf, "", 9, room, text)
				pdf.Text(x+cellPadding, middle, text)
			}
		}
		x += c.width
	}
}

// drawName writes the English name, on two lines if it would be too small
// on one, and the local name or the note under it.
func drawName(pdf *gofpdf.Fpdf, l layout, row Row, note string, x, y, height, room float64) {
	const size, smallest = 10, 8
	lines := []string{row.Name}
	pdf.SetFont(font, "B", size)
	if !isThai(row.Name) && pdf.GetStringWidth(row.Name)*smallest/size > room {
		lines = splitName(pdf, row.Name)
	}
	local := l.localName && isThai(row.LocalName)
	second := local || note != ""

	step := 0.0
	baseline := y + height/2 + 1.3
	nameSize := float64(size)
	switch {
	case len(lines) == 2 && second:
		nameSize, step, baseline = smallest, 3.0, y+3.2
	case len(lines) == 2:
		nameSize, step = smallest, 3.1
		baseline = y + height/2 - step/2 + 1.05
	case second:
		baseline = y + 4.9*height/11.4
	}
	for i, line := range lines {
		at := baseline + float64(i)*step
		switch {
		case isThai(line):
			drawThai(pdf, x, at, nameSize, room, line)
		case note != "" && !isLatin(line):
			// The fonts cannot print it, e.g. a Chinese name.
			const see = "(see ID on WCA)"
			fitText(pdf, "", 9, room, see)
			pdf.Text(x, at, see)
		default:
			fitText(pdf, "B", nameSize, room, line)
			pdf.Text(x, at, line)
		}
	}
	under, underSize := y+height-2.6*height/11.4, 9.0
	if len(lines) == 2 {
		under, underSize = y+height-1.3, smallest
	}
	if note != "" {
		fitText(pdf, "", 8, room, note)
		pdf.Text(x, under, note)
	} else if local {
		drawThai(pdf, x, under, underSize, room, row.LocalName)
	}
}

// splitName cuts a name at the space that makes the longer line shortest.
func splitName(pdf *gofpdf.Fpdf, name string) []string {
	best, width := []string{name}, pdf.GetStringWidth(name)
	for i, r := range name {
		if r != ' ' {
			continue
		}
		a, b := name[:i], name[i+1:]
		w := pdf.GetStringWidth(a)
		if wb := pdf.GetStringWidth(b); wb > w {
			w = wb
		}
		if w < width {
			best, width = []string{a, b}, w
		}
	}
	return best
}

// fitText sets the font, smaller than size if s would be wider than width.
func fitText(pdf *gofpdf.Fpdf, style string, size, width float64, s string) {
	pdf.SetFont(font, style, size)
	if w := pdf.GetStringWidth(s); w > width {
		pdf.SetFont(font, style, size*width/w)
	}
}

// firstLetter is the letter that a name is grouped under, without accents.
func firstLetter(s string) string {
	r, size := utf8.DecodeRuneInString(sortKey(s))
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(r))
}

// isThai reports whether s is a name that the Thai font can print: Thai
// letters, and maybe ASCII ones.
func isThai(s string) bool {
	thai := false
	for _, r := range s {
		switch {
		case r >= 0x0E01 && r <= 0x0E5B:
			thai = true
		case r < ' ' || r > '~':
			return false
		}
	}
	return thai
}

const (
	thaiSaraAm = 'ำ'
	// Vowels and signs above a consonant, which push a tone mark up.
	thaiUpperVowels = "\u0e31\u0e34\u0e35\u0e36\u0e37\u0e47\u0e4d"
	// Consonants with a tail on the top right, which marks must stay clear of.
	thaiTallConsonants = "ปฝฟ"
	// Consonants with a foot, which the vowels below must stay clear of.
	thaiFootConsonants = "ญฐฎฏ"
)

func isThaiTone(r rune) bool { return r >= 0x0E48 && r <= 0x0E4C }

// isThaiMark reports whether r is drawn above or below the letter before it
// and so takes no room of its own.
func isThaiMark(r rune) bool {
	return r == 0x0E31 || r >= 0x0E34 && r <= 0x0E3A || r >= 0x0E47 && r <= 0x0E4E
}

// drawThai writes a Thai name. gofpdf puts letters one after another and
// does not place marks, so this does: a tone mark goes up if there is a vowel
// above the same consonant, marks go left if the consonant has a tail, and a
// vowel below goes down if it has a foot.
func drawThai(pdf *gofpdf.Fpdf, x, y, size, width float64, s string) {
	runes := []rune(s)
	pdf.SetFont(thaiFont, "", size)
	total := 0.0
	for _, r := range runes {
		if !isThaiMark(r) {
			total += pdf.GetStringWidth(string(r))
		}
	}
	if total > width {
		size *= width / total
		pdf.SetFont(thaiFont, "", size)
	}

	em := size * mmPerPoint
	tall, foot := false, false // what the last consonant has
	for i, r := range runes {
		up, left := 0.0, 0.0
		if isThaiTone(r) {
			afterVowel := i > 0 && strings.ContainsRune(thaiUpperVowels, runes[i-1])
			beforeSaraAm := i+1 < len(runes) && runes[i+1] == thaiSaraAm
			if afterVowel || beforeSaraAm {
				up = em * 0.22
			}
		}
		if !isThaiMark(r) {
			tall = strings.ContainsRune(thaiTallConsonants, r)
			foot = strings.ContainsRune(thaiFootConsonants, r)
		} else if foot && r >= 0x0E38 && r <= 0x0E3A {
			up = -em * 0.2
		} else if tall && (isThaiTone(r) || strings.ContainsRune(thaiUpperVowels, r)) {
			left = em * 0.13
		}
		pdf.Text(x-left, y-up, string(r))
		if !isThaiMark(r) {
			x += pdf.GetStringWidth(string(r))
		}
	}
}
