package generater

// Only the fields of the public WCIF that this program reads are declared,
// so a change in an unused field cannot break parsing.
type Competition struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Persons  []Person `json:"persons"`
	Schedule Schedule `json:"schedule"`
}

type Schedule struct {
	StartDate    string `json:"startDate"` // e.g. "2027-01-23"
	NumberOfDays int    `json:"numberOfDays"`
}

type Person struct {
	Name         string       `json:"name"`
	WCAID        string       `json:"wcaId"`
	RegistrantID int          `json:"registrantId"`
	CountryISO2  string       `json:"countryIso2"`
	Gender       string       `json:"gender"`
	Registration Registration `json:"registration"`
}

type Registration struct {
	Status string `json:"status"`
	// IsCompeting is false for staff who are registered but do not compete.
	// It is nil if the WCIF does not say.
	IsCompeting *bool `json:"isCompeting"`
}

// onCheckInList reports whether the person is an accepted competitor.
// Someone whose WCIF does not say if they compete is kept: a name too many
// on the list is better than a missing competitor.
func (r Registration) onCheckInList() bool {
	return r.Status == "accepted" && (r.IsCompeting == nil || *r.IsCompeting)
}
