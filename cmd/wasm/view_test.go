package main

import (
	"encoding/json"
	"testing"

	"cubing-check-in-sheets/generater"
)

func TestNewView(t *testing.T) {
	res := &generater.Result{
		CompetitionID: "TestOpen2026",
		Files: []generater.File{
			{Key: "first-timer", Label: "First-timer", Name: "TestOpen2026-check-in-first-timer.pdf", ToFix: []generater.NameIssue{{RegistrantID: 5}}},
			{Key: "returner", Label: "Returner", Name: "TestOpen2026-check-in-returner.pdf", Rows: []generater.Row{{ID: "3"}, {ID: "4"}}},
		},
		NameIssues:  []generater.NameIssue{{RegistrantID: 5, Name: "Mono", Problem: "No surname", Fix: "Add the surname"}},
		WaitMinutes: 5,
	}
	b, err := json.Marshal(newView(res))
	if err != nil {
		t.Fatal(err)
	}
	// site/app.js reads exactly these names.
	want := `{"competitionId":"TestOpen2026",` +
		`"competitionUrl":"https://www.worldcubeassociation.org/competitions/TestOpen2026",` +
		`"registrationsUrl":"https://www.worldcubeassociation.org/competitions/TestOpen2026/edit/registrations",` +
		`"zipName":"TestOpen2026-check-in.zip",` +
		`"version":"` + res.Version() + `",` +
		`"preview":"first-timer",` +
		`"files":[{"key":"first-timer","label":"First-timer","name":"TestOpen2026-check-in-first-timer.pdf","count":0,"toFix":1},` +
		`{"key":"returner","label":"Returner","name":"TestOpen2026-check-in-returner.pdf","count":2,"toFix":0}],` +
		`"nameIssues":[{"registrantId":5,"name":"Mono","problem":"No surname","fix":"Add the surname"}],"wait":"5 minutes"}`
	if string(b) != want {
		t.Errorf("view JSON =\n%s\nwant\n%s", b, want)
	}
}

func TestNewViewNoIssues(t *testing.T) {
	b, _ := json.Marshal(newView(&generater.Result{CompetitionID: "C", Files: []generater.File{{Key: "first-timer"}}}))
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	// An empty list, not null, so app.js can read .length.
	if issues, ok := v["nameIssues"].([]any); !ok || len(issues) != 0 {
		t.Errorf("nameIssues = %v, want []", v["nameIssues"])
	}
}
