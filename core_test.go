package main

import "testing"

func TestDemoReadiness(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil { t.Fatal(err) }
	if s.Headline != "50%" { t.Fatalf("headline %s", s.Headline) }
	if s.Status != "blocked" { t.Fatalf("status %s", s.Status) }
}
func TestReadyWhenComplete(t *testing.T) {
	in := DemoInput(); in.Financed = false; in.FinesPending = false
	for i := range in.Items { in.Items[i].Done = true }
	s, _ := Analyze(in)
	if s.Status != "ready" || s.Headline != "100%" { t.Fatalf("%+v", s) }
}
func TestDeadline(t *testing.T) {
	s, _ := Analyze(DemoInput())
	found := false
	for _, m := range s.Metrics { if m.Label == "Transfer deadline" && m.Value == "2027-01-09" { found = true } }
	if !found { t.Fatalf("metrics %+v", s.Metrics) }
}
func TestMissingSortedFirst(t *testing.T) {
	s, _ := Analyze(DemoInput())
	if s.Rows[0].Status != "missing" { t.Fatalf("first row %+v", s.Rows[0]) }
}
func TestEmptyRejected(t *testing.T) {
	if _, err := Analyze(Input{ReferenceDate: "2026-12-18", SaleDate: "2026-12-10"}); err == nil { t.Fatal("expected error") }
}
func TestBadDateRejected(t *testing.T) {
	in := DemoInput(); in.SaleDate = "10/12/2026"
	if _, err := Analyze(in); err == nil { t.Fatal("expected error") }
}
