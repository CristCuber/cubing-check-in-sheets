package generater

import (
	"errors"
	"fmt"
	"hash/fnv"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The keys of the check-in files.
const (
	firstTimerKey = "first-timer"
	returnerKey   = "returner"
)

// Row is one competitor in a check-in list.
type Row struct {
	ID        string // the registrant ID
	WCAID     string // empty for a first-timer
	Name      string // in English
	LocalName string // e.g. in Thai; empty if the competitor gave none
	Gender    string
	Country   string
}

// File is one check-in PDF: its rows and the name it is saved under.
type File struct {
	Key   string // used in URLs, e.g. "first-timer"
	Label string // shown to people, e.g. "First-timer"
	Name  string // e.g. "MyComp2026-check-in-first-timer.pdf"
	Rows  []Row

	// ToFix are the first-timers whose name must be fixed. They are printed
	// after the others, in a table of their own.
	ToFix []NameIssue

	// Shown at the top of every page.
	Competition string // e.g. "My Comp 2026"
	Dates       string // e.g. "23–24 Jan 2027"; may be empty

	// Loaded is when the data came from WCA, printed at the bottom.
	Loaded time.Time
}

// Empty reports whether there is nobody in the file.
func (f File) Empty() bool { return len(f.Rows) == 0 && len(f.ToFix) == 0 }

// NameIssue is a first-timer whose name is not in the WCA format. They are
// kept apart in the check-in file until the name is fixed on the WCA website.
type NameIssue struct {
	RegistrantID int
	Name         string
	Gender       string
	Country      string
	Problem      string
	Fix          string
}

// Result holds the check-in files of a competition and the first-timers
// whose name has to be fixed first.
type Result struct {
	CompetitionID string
	Files         []File
	NameIssues    []NameIssue

	// WaitMinutes is how old WCA's data can be: a name fixed on the WCA
	// website may take this long to get here.
	WaitMinutes int
}

// Wait is WaitMinutes in words, e.g. "1 minute".
func (r *Result) Wait() string {
	if r.WaitMinutes == 1 {
		return "1 minute"
	}
	return strconv.Itoa(r.WaitMinutes) + " minutes"
}

// CompetitionURL is the competition's page on the WCA website.
func (r *Result) CompetitionURL() string {
	return "https://www.worldcubeassociation.org/competitions/" + url.PathEscape(r.CompetitionID)
}

// RegistrationsURL is the WCA page where the competition's organizers and
// Delegates edit its registrations, and so the competitors' names.
func (r *Result) RegistrationsURL() string {
	return r.CompetitionURL() + "/edit/registrations"
}

// Version changes when anything in the files or the names to fix does, but
// not when the same data is only loaded again.
func (r *Result) Version() string {
	h := fnv.New64a()
	for _, f := range r.Files {
		f.Loaded = time.Time{}
		fmt.Fprintf(h, "%q", []any{f})
	}
	fmt.Fprintf(h, "%q", r.NameIssues)
	return strconv.FormatUint(h.Sum64(), 36)
}

// PreviewFile is the file to show first: the one with the given key if it
// has competitors, else the first file that has any, else the first file.
func (r *Result) PreviewFile(key string) File {
	if f, ok := r.File(key); ok && !f.Empty() {
		return f
	}
	for _, f := range r.Files {
		if !f.Empty() {
			return f
		}
	}
	return r.Files[0]
}

// ParseCompetitionID takes what a person typed: a competition id, or a link
// to the competition's WCA page (any page under it), whose id it returns.
func ParseCompetitionID(s string) string {
	s = strings.TrimSpace(s)
	const marker = "/competitions/"
	if i := strings.Index(s, marker); i >= 0 {
		s = s[i+len(marker):]
		if j := strings.IndexAny(s, "/?#"); j >= 0 {
			s = s[:j]
		}
	}
	return s
}

// File returns the file with the given key.
func (r *Result) File(key string) (File, bool) {
	for _, f := range r.Files {
		if f.Key == key {
			return f, true
		}
	}
	return File{}, false
}

// ErrNoID is returned when no competition id was entered.
var ErrNoID = errors.New("no competition id entered")

// build sorts the accepted competitors by name and puts each one in one of
// the two check-in lists. Staff who do not compete are left out. Only
// first-timers' names are validated.
func build(comp *Competition) *Result {
	persons := comp.Persons
	for i := range persons {
		persons[i].Name = cleanName(persons[i].Name)
	}
	sort.SliceStable(persons, func(i, j int) bool {
		return sortKey(persons[i].Name) < sortKey(persons[j].Name)
	})

	var firstTimers, returners []Row
	var issues []NameIssue
	for _, p := range persons {
		if !p.Registration.onCheckInList() {
			continue
		}
		row := Row{
			ID:        strconv.Itoa(p.RegistrantID),
			WCAID:     p.WCAID,
			Name:      englishName(p.Name),
			LocalName: localName(p.Name),
			Gender:    genderLabel(p.Gender),
			Country:   p.CountryISO2,
		}

		if p.WCAID != "" {
			returners = append(returners, row)
			continue
		}
		if issue := checkName(p.Name); issue != nil {
			issues = append(issues, NameIssue{
				RegistrantID: p.RegistrantID, Name: p.Name, Gender: row.Gender, Country: row.Country,
				Problem: issue.problem, Fix: issue.fix,
			})
			continue
		}
		firstTimers = append(firstTimers, row)
	}

	title := comp.Name
	if title == "" {
		title = comp.ID
	}
	file := func(key, label string, rows []Row) File {
		return File{
			Key: key, Label: label, Name: comp.ID + "-check-in-" + key + ".pdf", Rows: rows,
			Competition: title, Dates: comp.Schedule.dates(),
		}
	}
	firstTimerFile := file(firstTimerKey, "First-timer", firstTimers)
	firstTimerFile.ToFix = issues
	return &Result{
		CompetitionID: comp.ID,
		Files: []File{
			firstTimerFile,
			file(returnerKey, "Returner", returners),
		},
		NameIssues: issues,
	}
}

func genderLabel(g string) string {
	switch g {
	case "m":
		return "Male"
	case "f":
		return "Female"
	}
	return "Other"
}

// englishName drops the local name: "Somchai Jaidee (สมชาย ใจดี)" -> "Somchai Jaidee".
func englishName(name string) string {
	english, _, _ := strings.Cut(name, " (")
	return strings.TrimSpace(english)
}

// localName is the name in brackets after the English name, if there is one:
// "Somchai Jaidee (สมชาย ใจดี)" -> "สมชาย ใจดี".
func localName(name string) string {
	_, local, _ := strings.Cut(name, " (")
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(local), ")"))
}

// dates is the date or dates of the competition, or "" if the WCIF has none.
func (s Schedule) dates() string {
	start, err := time.Parse("2006-01-02", s.StartDate)
	if err != nil {
		return ""
	}
	last := start
	if s.NumberOfDays > 1 {
		last = start.AddDate(0, 0, s.NumberOfDays-1)
	}
	const full = "2 Jan 2006"
	switch {
	case last.Equal(start):
		return start.Format(full)
	case start.Year() != last.Year():
		return start.Format(full) + " – " + last.Format(full)
	case start.Month() != last.Month():
		return start.Format("2 Jan") + " – " + last.Format(full)
	}
	return start.Format("2") + "–" + last.Format(full)
}

type nameIssue struct {
	problem string
	fix     string
}

var (
	issueNoSpace     = nameIssue{"No space between English and local name", "Put a space before the local name in brackets, e.g. Somchai Jaidee (สมชาย ใจดี)"}
	issueNoSurname   = nameIssue{"No surname", "Add the surname after the first name"}
	issueDoubleSpace = nameIssue{"Double space in the name", "Remove the extra space"}
	issueNoEnglish   = nameIssue{"No English name", "Write the name in English letters, with the local name in brackets after it"}
	issueFormat      = nameIssue{"Incorrect capitalization", "Start every word of the name with a capital letter, e.g. Somchai Jaidee"}
)

// checkName returns what is wrong with a WCA name, or nil if it is fine.
func checkName(name string) *nameIssue {
	english := englishName(name)
	switch {
	case strings.Contains(english, "("):
		return &issueNoSpace
	case !strings.Contains(english, " "):
		return &issueNoSurname
	case strings.Contains(name, "  "):
		return &issueDoubleSpace
	case !isLatin(english):
		return &issueNoEnglish
	case !isCapitalized(english):
		return &issueFormat
	}
	return nil
}

// isLatin reports whether s has letters and all of them are Latin
// (accents such as Vietnamese ones included).
func isLatin(s string) bool {
	hasLetter := false
	for _, r := range s {
		if unicode.IsLetter(r) {
			if !unicode.Is(unicode.Latin, r) {
				return false
			}
			hasLetter = true
		}
	}
	return hasLetter
}

// isCapitalized reports whether every word starts with an upper-case letter.
func isCapitalized(s string) bool {
	for _, word := range strings.Fields(s) {
		if r, _ := utf8.DecodeRuneInString(word); !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}
