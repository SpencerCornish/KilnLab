package audit

import (
	"encoding/json"
	"testing"
)

type sample struct {
	ID     int64    `json:"id"`
	Name   string   `json:"name"`
	Width  *float64 `json:"width,omitempty"`
	Cones  []string `json:"cones"`
	Secret string   `json:"-"`
	Plain  int
	hidden int
}

func f(v float64) *float64 { return &v }

func TestDiff(t *testing.T) {
	before := sample{ID: 1, Name: "Kiln", Width: f(20), Cones: []string{"04", "6"}, Secret: "a", Plain: 1, hidden: 1}

	if got := Diff(before, before); len(got) != 0 {
		t.Fatalf("identical values: got %v", got)
	}

	// Pointers compare by value, not address.
	same := before
	same.Width = f(20)
	same.Cones = []string{"04", "6"}
	if got := Diff(before, same); len(got) != 0 {
		t.Fatalf("equal pointees/slices: got %v", got)
	}

	after := sample{ID: 2, Name: "Big kiln", Width: nil, Cones: []string{"04"}, Secret: "b", Plain: 2, hidden: 2}
	got := Diff(before, after)
	want := []Change{
		{Field: "name", From: "Kiln", To: "Big kiln"},
		{Field: "width", From: 20.0, To: nil},
		{Field: "cones", From: []string{"04", "6"}, To: []string{"04"}},
		{Field: "Plain", From: 1, To: 2},
	}
	gj, _ := json.Marshal(got)
	wj, _ := json.Marshal(want)
	if string(gj) != string(wj) {
		t.Fatalf("Diff:\n got %s\nwant %s", gj, wj)
	}
	if s := Fields(got); s != "name, width, cones, Plain" {
		t.Fatalf("Fields = %q", s)
	}
}

func TestDiffPanicsOnMismatchedTypes(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic")
		}
	}()
	Diff(sample{}, struct{}{})
}

func TestCategory(t *testing.T) {
	cases := []struct {
		action string
		system bool
		want   string
	}{
		{SignIn, false, CategoryAuth},
		{SignInRefused, false, CategoryAuth},
		{SettingsUpdated, false, CategoryAdmin},
		{UserAdminGranted, false, CategoryAdmin},
		{MemberSignedOut, true, CategorySystem},
	}
	for _, c := range cases {
		if got := Category(c.action, c.system); got != c.want {
			t.Errorf("Category(%q, %v) = %q, want %q", c.action, c.system, got, c.want)
		}
	}
	for _, c := range []string{"", "firing", "auth", "admin", "system"} {
		if !ValidCategory(c) {
			t.Errorf("ValidCategory(%q) = false", c)
		}
	}
	if ValidCategory("nope") {
		t.Error("ValidCategory(nope) = true")
	}
}

func TestDetails(t *testing.T) {
	if b, _ := Details(nil); string(b) != "{}" {
		t.Fatalf("nil → %s", b)
	}
	b, err := Details(Changes([]Change{{Field: "a", From: 1, To: 2}}))
	if err != nil || string(b) != `{"changes":[{"field":"a","from":1,"to":2}]}` {
		t.Fatalf("got %s, %v", b, err)
	}
}
