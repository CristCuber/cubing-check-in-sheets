package generater

import (
	"archive/zip"
	"bytes"
	"io"
	"reflect"
	"testing"
	"time"
)

func TestEnglishName(t *testing.T) {
	tests := map[string]string{
		"Somchai Jaidee (สมชาย ใจดี)": "Somchai Jaidee",
		"Anna Smith":     "Anna Smith",
		"  Anna Smith  ": "Anna Smith",
		"Zed Last(ซี)":   "Zed Last(ซี)", // no space before "(": kept, checkName reports it
		"":               "",
	}
	for in, want := range tests {
		if got := englishName(in); got != want {
			t.Errorf("englishName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGenderLabel(t *testing.T) {
	tests := map[string]string{"m": "Male", "f": "Female", "o": "Other", "": "Other"}
	for in, want := range tests {
		if got := genderLabel(in); got != want {
			t.Errorf("genderLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLocalName(t *testing.T) {
	for in, want := range map[string]string{
		"Somchai Jaidee (สมชาย ใจดี)":   "สมชาย ใจดี",
		"Somchai Jaidee ( สมชาย ใจดี )": "สมชาย ใจดี",
		"Somchai Jaidee (สมชาย ใจดี":    "สมชาย ใจดี",
		"Anna Smith": "",
		"":           "",
	} {
		if got := localName(in); got != want {
			t.Errorf("localName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDates(t *testing.T) {
	for _, tt := range []struct {
		start string
		days  int
		want  string
	}{
		{"2026-09-27", 1, "27 Sep 2026"},
		{"2026-09-27", 0, "27 Sep 2026"},
		{"2027-01-23", 2, "23–24 Jan 2027"},
		{"2027-01-30", 3, "30 Jan – 1 Feb 2027"},
		{"2026-12-31", 2, "31 Dec 2026 – 1 Jan 2027"},
		{"", 2, ""},
		{"soon", 1, ""},
	} {
		if got := (Schedule{tt.start, tt.days}).dates(); got != tt.want {
			t.Errorf("dates of %q, %d days = %q, want %q", tt.start, tt.days, got, tt.want)
		}
	}
}

func TestIsLatin(t *testing.T) {
	tests := map[string]bool{
		"Anna Smith":      true,
		"Nguyễn Văn Đức":  true,
		"Jean-Luc O'Neil": true,
		"สมชาย ใจดี":      false,
		"Anna สมชาย":      false,
		"李 小龙":            false,
		"123 456":         false, // no letters at all
		"":                false,
	}
	for in, want := range tests {
		if got := isLatin(in); got != want {
			t.Errorf("isLatin(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestIsCapitalized(t *testing.T) {
	tests := map[string]bool{
		"Anna Smith":     true,
		"Đặng Ánh":       true,
		"Jean-luc Smith": true, // only the first letter of each word is checked
		"anna Smith":     false,
		"Anna smith":     false,
		"ánh Nguyen":     false, // lower-case accented letter (was missed before)
		"de Souza":       false,
	}
	for in, want := range tests {
		if got := isCapitalized(in); got != want {
			t.Errorf("isCapitalized(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestCheckName(t *testing.T) {
	tests := []struct {
		name string
		want *nameIssue
	}{
		{"Somchai Jaidee (สมชาย ใจดี)", nil},
		{"Anna Smith", nil},
		{"Nguyễn Văn Đức", nil},
		{"Jean-Luc O'Neil", nil},
		{"Mono", &issueNoSurname},
		{"Mono (โมโน)", &issueNoSurname},
		{"Somchai(สมชาย)", &issueNoSpace},
		{"Zed Last(ซี)", &issueNoSpace},
		{"John  Doe", &issueDoubleSpace},
		{"John Doe  (จอห์น)", &issueDoubleSpace},
		{"สมชาย ใจดี", &issueNoEnglish},
		{"nguyễn ánh", &issueFormat},
		{"Anna smith", &issueFormat},
	}
	for _, tt := range tests {
		if got := checkName(tt.name); got != tt.want {
			t.Errorf("checkName(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestBuild(t *testing.T) {
	accepted := Registration{Status: "accepted"}
	yes, no := true, false
	competing := Registration{Status: "accepted", IsCompeting: &yes}
	staff := Registration{Status: "accepted", IsCompeting: &no}
	comp := &Competition{ID: "TestOpen2026", Name: "Test Open 2026", Schedule: Schedule{"2026-05-09", 2}, Persons: []Person{
		{Name: "Zed Last(ซี)", RegistrantID: 1, Registration: accepted},
		{Name: "Somchai Jaidee (สมชาย ใจดี)", RegistrantID: 2, Gender: "m", CountryISO2: "TH", Registration: accepted},
		{Name: "de Souza Ana", WCAID: "2019SOUZ01", RegistrantID: 3, Registration: accepted},
		{Name: "Anna Smith", WCAID: "2015SMIT01", RegistrantID: 4, Gender: "f", CountryISO2: "US", Registration: accepted},
		{Name: "Bob Pending", RegistrantID: 5, Registration: Registration{Status: "pending"}},
		{Name: "Carl Deleted", RegistrantID: 6, Registration: Registration{Status: "deleted"}},
		{Name: "Dan Noregistration", RegistrantID: 7},
		{Name: "Mono", WCAID: "2010MONO01", RegistrantID: 8, Registration: accepted}, // returners' names are not checked
		{Name: "Mono", RegistrantID: 9, Registration: accepted},
		{Name: "Bea Brown", RegistrantID: 10, Gender: "f", Registration: competing},
		// Staff who do not compete are in no file, and their names are not checked.
		{Name: "Staff Newcomer", RegistrantID: 11, Registration: staff},
		{Name: "Staff Returner", WCAID: "2012STAF01", RegistrantID: 12, Registration: staff},
		{Name: "Staffteam", RegistrantID: 13, Registration: staff},
	}}
	res := build(comp)

	if res.CompetitionID != "TestOpen2026" {
		t.Errorf("CompetitionID = %q", res.CompetitionID)
	}

	t.Run("files", func(t *testing.T) {
		var keys, names []string
		for _, f := range res.Files {
			keys = append(keys, f.Key)
			names = append(names, f.Name)
		}
		if want := []string{"first-timer", "returner"}; !reflect.DeepEqual(keys, want) {
			t.Errorf("file keys = %v, want %v", keys, want)
		}
		if want := []string{"TestOpen2026-check-in-first-timer.pdf", "TestOpen2026-check-in-returner.pdf"}; !reflect.DeepEqual(names, want) {
			t.Errorf("file names = %v, want %v", names, want)
		}
	})

	t.Run("files have the competition's name and dates", func(t *testing.T) {
		for _, f := range res.Files {
			if f.Competition != "Test Open 2026" || f.Dates != "9–10 May 2026" {
				t.Errorf("%s: competition %q, dates %q", f.Key, f.Competition, f.Dates)
			}
		}
		if got := build(&Competition{ID: "NoName2026"}).Files[0]; got.Competition != "NoName2026" || got.Dates != "" {
			t.Errorf("without name and dates: competition %q, dates %q", got.Competition, got.Dates)
		}
	})

	t.Run("first-timers have a correct name and are sorted", func(t *testing.T) {
		f, _ := res.File("first-timer")
		want := []Row{
			{ID: "10", Name: "Bea Brown", Gender: "Female"},
			{ID: "2", Name: "Somchai Jaidee", LocalName: "สมชาย ใจดี", Gender: "Male", Country: "TH"},
		}
		if !reflect.DeepEqual(f.Rows, want) {
			t.Errorf("rows = %v, want %v", f.Rows, want)
		}
	})

	t.Run("returners are sorted without case", func(t *testing.T) {
		f, _ := res.File("returner")
		want := []Row{
			{ID: "4", WCAID: "2015SMIT01", Name: "Anna Smith", Gender: "Female", Country: "US"},
			{ID: "3", WCAID: "2019SOUZ01", Name: "de Souza Ana", Gender: "Other"},
			{ID: "8", WCAID: "2010MONO01", Name: "Mono", Gender: "Other"},
		}
		if !reflect.DeepEqual(f.Rows, want) {
			t.Errorf("rows = %v, want %v", f.Rows, want)
		}
	})

	t.Run("wrong first-timer names are reported, and kept apart in the first-timer file", func(t *testing.T) {
		want := []NameIssue{
			{RegistrantID: 9, Name: "Mono", Gender: "Other", Problem: issueNoSurname.problem, Fix: issueNoSurname.fix},
			{RegistrantID: 1, Name: "Zed Last(ซี)", Gender: "Other", Problem: issueNoSpace.problem, Fix: issueNoSpace.fix},
		}
		if !reflect.DeepEqual(res.NameIssues, want) {
			t.Errorf("NameIssues = %+v, want %+v", res.NameIssues, want)
		}
		if !reflect.DeepEqual(res.Files[0].ToFix, want) || res.Files[1].ToFix != nil {
			t.Errorf("ToFix = %+v and %+v, want them only in the first-timer file", res.Files[0].ToFix, res.Files[1].ToFix)
		}
	})
}

func TestResultFileAndURL(t *testing.T) {
	res := &Result{CompetitionID: "My Comp", Files: []File{{Key: "a"}, {Key: "b"}}}
	if f, ok := res.File("b"); !ok || f.Key != "b" {
		t.Errorf("File(b) = %v, %v", f, ok)
	}
	if _, ok := res.File("c"); ok {
		t.Error("File(c) found a file")
	}
	if got, want := res.CompetitionURL(), "https://www.worldcubeassociation.org/competitions/My%20Comp"; got != want {
		t.Errorf("CompetitionURL() = %q, want %q", got, want)
	}
	if got, want := res.RegistrationsURL(), "https://www.worldcubeassociation.org/competitions/My%20Comp/edit/registrations"; got != want {
		t.Errorf("RegistrationsURL() = %q, want %q", got, want)
	}
}

func TestParseCompetitionID(t *testing.T) {
	tests := []struct{ in, want string }{
		{"TestOpen2026", "TestOpen2026"},
		{"  TestOpen2026 \n", "TestOpen2026"},
		{"https://www.worldcubeassociation.org/competitions/TestOpen2026", "TestOpen2026"},
		{"https://www.worldcubeassociation.org/competitions/TestOpen2026/", "TestOpen2026"},
		{"www.worldcubeassociation.org/competitions/TestOpen2026/registrations", "TestOpen2026"},
		{"https://www.worldcubeassociation.org/competitions/TestOpen2026?tab=events#top", "TestOpen2026"},
		{"https://www.worldcubeassociation.org/competitions/TestOpen2026#general-info", "TestOpen2026"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := ParseCompetitionID(tt.in); got != tt.want {
			t.Errorf("ParseCompetitionID(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPreviewFile(t *testing.T) {
	rows := []Row{{ID: "1"}}
	res := &Result{Files: []File{{Key: "first-timer"}, {Key: "returner", Rows: rows}, {Key: "other", Rows: rows}}}
	tests := []struct{ key, want string }{
		{"other", "other"},          // asked for and has competitors
		{"first-timer", "returner"}, // asked for but empty: first with competitors
		{"", "returner"},
		{"nope", "returner"},
	}
	for _, tt := range tests {
		if got := res.PreviewFile(tt.key).Key; got != tt.want {
			t.Errorf("PreviewFile(%q) = %q, want %q", tt.key, got, tt.want)
		}
	}
	toFix := &Result{Files: []File{{Key: "first-timer", ToFix: []NameIssue{{Name: "Mono"}}}, {Key: "returner", Rows: rows}}}
	if got := toFix.PreviewFile("").Key; got != "first-timer" {
		t.Errorf("only names to fix: PreviewFile = %q, want first-timer", got)
	}
	empty := &Result{Files: []File{{Key: "first-timer"}, {Key: "returner"}}}
	if got := empty.PreviewFile("returner").Key; got != "first-timer" {
		t.Errorf("all empty: PreviewFile = %q, want the first file", got)
	}
}

func TestWriteZip(t *testing.T) {
	files := []File{
		{Key: "first-timer", Name: "C-check-in-first-timer.pdf", Rows: []Row{{ID: "1", Name: "Anna Smith", Gender: "Female", Country: "TH"}}},
		{Key: "returner", Name: "C-check-in-returner.pdf"},
	}
	var buf bytes.Buffer
	if err := WriteZip(&buf, files); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("zip holds %d files, want 2", len(zr.File))
	}
	for i, f := range zr.File {
		if f.Name != files[i].Name {
			t.Errorf("file %d is %q, want %q", i, f.Name, files[i].Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			t.Errorf("%s is not a PDF", f.Name)
		}
	}
	if got := (&Result{CompetitionID: "C"}).ZipName(); got != "C-check-in.zip" {
		t.Errorf("ZipName() = %q", got)
	}
}

func TestVersion(t *testing.T) {
	result := func(name, wrong string) *Result {
		return &Result{Files: []File{{Key: "returner", Rows: rowsNamed(name)}}, NameIssues: []NameIssue{{RegistrantID: 1, Name: wrong}}}
	}
	v := result("Anna Smith", "Mono").Version()
	if v == "" || v != result("Anna Smith", "Mono").Version() {
		t.Errorf("version %q is not the same for the same data", v)
	}
	if v == result("Anna Smyth", "Mono").Version() || v == result("Anna Smith", "Mona").Version() {
		t.Error("version did not change with the data")
	}
	again := result("Anna Smith", "Mono")
	again.Files[0].Loaded = time.Now()
	if again.Version() != v {
		t.Error("version changed although the same data was only loaded again")
	}
}
