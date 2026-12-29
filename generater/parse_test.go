package generater

import (
	"reflect"
	"strings"
	"testing"
)

func TestURLs(t *testing.T) {
	if got, want := WCIFURL("My Comp"), "https://www.worldcubeassociation.org/api/v0/competitions/My%20Comp/wcif/version/2"; got != want {
		t.Errorf("WCIFURL() = %q, want %q", got, want)
	}
	if got, want := RegistrationsAPIURL("My Comp"), "https://www.worldcubeassociation.org/api/v1/competitions/My%20Comp/registrations"; got != want {
		t.Errorf("RegistrationsAPIURL() = %q, want %q", got, want)
	}
}

func answer(status int, body string) Answer { return Answer{status, strings.NewReader(body)} }

const okWCIF = `{"id":"OkComp2026","name":"Ok Comp 2026","persons":[
	{"name":"Anna smith","wcaId":null,"registrantId":1,"countryIso2":"US","gender":"f","registration":{"status":"accepted","isCompeting":true}}]}`

func names(res *Result) []string {
	var all []string
	for _, f := range res.Files {
		for _, r := range f.Rows {
			all = append(all, f.Key+" "+r.ID+" "+r.Name+" "+r.Gender+" "+r.Country)
		}
	}
	for _, n := range res.NameIssues {
		all = append(all, "issue "+n.Name)
	}
	return all
}

func TestParseUsesRegistrations(t *testing.T) {
	res, err := Parse("OkComp2026", answer(200, okWCIF), answer(200, `[
		{"id":9,"user_id":7,"registrant_id":1,"user":{"id":7,"name":"Anna Smith","wca_id":null,"gender":"f","country_iso2":"US","class":"user"},"competing":{"event_ids":["333"]}},
		{"id":8,"user_id":6,"registrant_id":2,"user":{"id":6,"name":"Carl Smith","wca_id":"2015SMIT01","gender":"m","country_iso2":"TH","class":"user"},"competing":{"event_ids":["333"]}}]`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"first-timer 1 Anna Smith Female US", "returner 2 Carl Smith Male TH"}; !reflect.DeepEqual(names(res), want) {
		t.Errorf("people = %q, want %q", names(res), want)
	}
	if got := res.Files[0].Competition; got != "Ok Comp 2026" {
		t.Errorf("competition = %q, want the name from the WCIF", got)
	}
	for _, f := range res.Files {
		if f.Loaded.IsZero() {
			t.Errorf("%s has no load time", f.Key)
		}
	}
	if res.Wait() != "1 minute" {
		t.Errorf("Wait() = %q, want 1 minute", res.Wait())
	}
}

func TestParseFallsBackToWCIF(t *testing.T) {
	for name, registrations := range map[string]Answer{
		"request failed":    {},
		"not found":         answer(404, `{"error":-3000}`),
		"not JSON":          answer(200, `<html>`),
		"another shape":     answer(200, `{"registrations":[]}`),
		"empty list":        answer(200, `[]`),
		"no name":           answer(200, `[{"registrant_id":1,"user":{"country_iso2":"US"}}]`),
		"no registrant id":  answer(200, `[{"user":{"name":"Anna Smith","country_iso2":"US"}}]`),
		"one of two is bad": answer(200, `[{"registrant_id":1,"user":{"name":"Anna Smith","country_iso2":"US"}},{}]`),
	} {
		res, err := Parse("OkComp2026", answer(200, okWCIF), registrations)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if want := []string{"issue Anna smith"}; !reflect.DeepEqual(names(res), want) || res.Wait() != "5 minutes" {
			t.Errorf("%s: people = %q, wait %q; want %q from the WCIF, 5 minutes", name, names(res), res.Wait(), want)
		}
	}
}

func TestParseWCIFErrors(t *testing.T) {
	for _, tt := range []struct {
		status          int
		body, errSubstr string
	}{
		{404, "Not found", `cannot get wcif of "C" (HTTP 404)`},
		{500, "", "HTTP 500"},
		{200, `{"id":`, "parse wcif"},
		{200, `{"persons":[]}`, `wcif of "C" has no competition id`},
	} {
		if _, err := Parse("C", answer(tt.status, tt.body), Answer{}); err == nil || !strings.Contains(err.Error(), tt.errSubstr) {
			t.Errorf("Parse(%d, %q) error = %v, want it to contain %q", tt.status, tt.body, err, tt.errSubstr)
		}
	}
}
