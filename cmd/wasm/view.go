package main

import "cubing-check-in-sheets/generater"

// view is what the GitHub Pages site gets back for a competition: the
// Result without the PDF rows, plus the links it shows.
type view struct {
	CompetitionID    string      `json:"competitionId"`
	CompetitionURL   string      `json:"competitionUrl"`
	RegistrationsURL string      `json:"registrationsUrl"`
	ZipName          string      `json:"zipName"`
	Version          string      `json:"version"`
	Preview          string      `json:"preview"` // key of the file to show first
	Files            []fileView  `json:"files"`
	NameIssues       []issueView `json:"nameIssues"`
	Wait             string      `json:"wait"` // how long a fixed name can take to get here
}

type fileView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	ToFix int    `json:"toFix"` // people at the end whose name must be fixed
}

type issueView struct {
	RegistrantID int    `json:"registrantId"`
	Name         string `json:"name"`
	Problem      string `json:"problem"`
	Fix          string `json:"fix"`
}

func newView(res *generater.Result) view {
	v := view{
		CompetitionID:    res.CompetitionID,
		CompetitionURL:   res.CompetitionURL(),
		RegistrationsURL: res.RegistrationsURL(),
		ZipName:          res.ZipName(),
		Version:          res.Version(),
		Preview:          res.PreviewFile("").Key,
		Files:            []fileView{},
		NameIssues:       []issueView{},
		Wait:             res.Wait(),
	}
	for _, f := range res.Files {
		v.Files = append(v.Files, fileView{Key: f.Key, Label: f.Label, Name: f.Name, Count: len(f.Rows), ToFix: len(f.ToFix)})
	}
	for _, n := range res.NameIssues {
		v.NameIssues = append(v.NameIssues, issueView{RegistrantID: n.RegistrantID, Name: n.Name, Problem: n.Problem, Fix: n.Fix})
	}
	return v
}
