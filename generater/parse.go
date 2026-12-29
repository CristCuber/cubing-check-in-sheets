package generater

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"
)

// Two public WCA addresses, with %s for the competition id. The WCIF has
// everything, but WCA keeps an answer for 5 minutes. The registrations are
// at most 1 minute old, so a name that was just fixed shows up sooner, but
// they are made for WCA's own website and may change: the WCIF is used
// for the people too if the registrations cannot be read.
const (
	wcifURL          = "https://www.worldcubeassociation.org/api/v0/competitions/%s/wcif/version/2"
	registrationsURL = "https://www.worldcubeassociation.org/api/v1/competitions/%s/registrations"

	wcifWait          = 5 // minutes
	registrationsWait = 1
)

// WCIFURL is the address of a competition's public WCIF.
func WCIFURL(id string) string {
	return fmt.Sprintf(wcifURL, url.PathEscape(id))
}

// RegistrationsAPIURL is the address of the competition's accepted
// competitors.
func RegistrationsAPIURL(id string) string {
	return fmt.Sprintf(registrationsURL, url.PathEscape(id))
}

// Answer is WCA's answer to a request. The zero Answer stands for a request
// that failed.
type Answer struct {
	Status int
	Body   io.Reader
}

// Parse builds the check-in files of a competition from the answers to the
// requests for its WCIF and its registrations.
func Parse(id string, wcif, registrations Answer) (*Result, error) {
	comp, err := parseWCIF(id, wcif)
	if err != nil {
		return nil, err
	}
	wait := wcifWait
	if persons, err := parseRegistrations(registrations); err == nil {
		comp.Persons = persons
		wait = registrationsWait
	}
	res := build(comp)
	res.WaitMinutes = wait
	loaded := time.Now()
	for i := range res.Files {
		res.Files[i].Loaded = loaded
	}
	return res, nil
}

func parseWCIF(id string, a Answer) (*Competition, error) {
	if a.Status != 200 {
		return nil, fmt.Errorf("cannot get wcif of %q (HTTP %d): check the competition id", id, a.Status)
	}
	var comp Competition
	if err := json.NewDecoder(a.Body).Decode(&comp); err != nil {
		return nil, fmt.Errorf("parse wcif: %w", err)
	}
	if comp.ID == "" {
		return nil, fmt.Errorf("wcif of %q has no competition id", id)
	}
	return &comp, nil
}

// parseRegistrations reads the accepted competitors. WCA leaves out everyone
// else, staff who do not compete too. It fails on anything unexpected,
// an empty list included, so that nobody goes missing without a word.
func parseRegistrations(a Answer) ([]Person, error) {
	if a.Status != 200 {
		return nil, fmt.Errorf("cannot get registrations (HTTP %d)", a.Status)
	}
	var regs []struct {
		RegistrantID int `json:"registrant_id"`
		User         struct {
			Name        string `json:"name"`
			WCAID       string `json:"wca_id"`
			Gender      string `json:"gender"`
			CountryISO2 string `json:"country_iso2"`
		} `json:"user"`
	}
	if err := json.NewDecoder(a.Body).Decode(&regs); err != nil {
		return nil, fmt.Errorf("parse registrations: %w", err)
	}
	if len(regs) == 0 {
		return nil, errors.New("no registrations")
	}
	persons := make([]Person, len(regs))
	for i, r := range regs {
		if r.RegistrantID == 0 || r.User.Name == "" || r.User.CountryISO2 == "" {
			return nil, errors.New("registration without an id, name or country")
		}
		persons[i] = Person{
			Name:         r.User.Name,
			WCAID:        r.User.WCAID,
			RegistrantID: r.RegistrantID,
			CountryISO2:  r.User.CountryISO2,
			Gender:       r.User.Gender,
			Registration: Registration{Status: "accepted"},
		}
	}
	return persons, nil
}
