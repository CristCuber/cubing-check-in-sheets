package generater

import (
	"reflect"
	"sort"
	"testing"
)

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"Somchai Jaidee (สมชาย ใจดี)\u200b":       "Somchai Jaidee (สมชาย ใจดี)",
		"Somchai\u200b Jaidee (สมชาย\ufeff ใจดี)": "Somchai Jaidee (สมชาย ใจดี)",
		"Anna\u00a0Smith\t": "Anna Smith",
		"Anna  Smith":       "Anna  Smith", // checkName reports it
		"Đặng Ánh":          "Đặng Ánh",
		"น้ำผึ้ง ใจดี":      "น้ำผึ้ง ใจดี",
	} {
		if got := cleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSortKey(t *testing.T) {
	names := []string{"Zed", "Łukasz", "Lee", "Émile", "Đỗ", "de Souza", "Mia", "Eve", "Dan"}
	sort.SliceStable(names, func(i, j int) bool { return sortKey(names[i]) < sortKey(names[j]) })
	want := []string{"Dan", "de Souza", "Đỗ", "Émile", "Eve", "Lee", "Łukasz", "Mia", "Zed"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("sorted = %q, want %q", names, want)
	}
}

// A character that cannot be seen must not hide the Thai name.
func TestBuildCleansNames(t *testing.T) {
	res := build(&Competition{ID: "C", Persons: []Person{
		{Name: "Somchai Jaidee (สมชาย ใจดี)\u200b", RegistrantID: 1, Registration: Registration{Status: "accepted"}},
	}})
	if rows := res.Files[0].Rows; len(rows) != 1 || rows[0].LocalName != "สมชาย ใจดี" || !isThai(rows[0].LocalName) {
		t.Errorf("rows = %+v", rows)
	}
}
