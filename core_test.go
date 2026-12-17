package main

import (
	"os"
	"strings"
	"testing"
)

func TestSummarizeDemo(t *testing.T) {
	s, err := Summarize(DemoEntries())
	if err != nil {
		t.Fatal(err)
	}
	if s.Days != 10 || s.TotalMinutes != 410 || s.AvgMinutes != 41.0 {
		t.Fatalf("totals: %+v", s)
	}
	if s.Trend != "up" || s.TrendDeltaMin != 16.0 || s.TrendDeltaPct != 48.5 {
		t.Fatalf("trend: %s %v %v", s.Trend, s.TrendDeltaMin, s.TrendDeltaPct)
	}
	if s.SymptomDays != 2 || len(s.SymptomDates) != 2 || s.SymptomDates[0] != "2026-12-10" {
		t.Fatalf("symptom days: %+v", s.SymptomDates)
	}
	if s.AvgEnergy != 6.9 || s.BestDate != "2026-12-13" || s.BestMinutes != 70 {
		t.Fatalf("energy/best: %+v", s)
	}
	if s.ActiveDays != 10 || s.LongestStreak != 10 {
		t.Fatalf("active/streak: %d %d", s.ActiveDays, s.LongestStreak)
	}
}

func TestTrendDirections(t *testing.T) {
	down, err := Summarize([]Entry{{"2026-12-01", 60, 8, ""}, {"2026-12-02", 20, 5, ""}})
	if err != nil || down.Trend != "down" {
		t.Fatalf("down: %+v %v", down, err)
	}
	steady, err := Summarize([]Entry{{"2026-12-01", 30, 6, ""}, {"2026-12-02", 30, 6, ""}})
	if err != nil || steady.Trend != "steady" {
		t.Fatalf("steady: %+v %v", steady, err)
	}
	if TrendOf(10, 10) != "steady" || TrendOf(10, 20) != "up" || TrendOf(20, 10) != "down" {
		t.Fatal("TrendOf")
	}
}

func TestSummarizeSortsAndStreakBreaks(t *testing.T) {
	s, err := Summarize([]Entry{
		{"2026-12-03", 10, 5, "  "},
		{"2026-12-01", 10, 5, ""},
		{"2026-12-02", 0, 4, "note"},
		{"2026-12-05", 10, 5, ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.Entries[0].Date != "2026-12-01" || s.SymptomDays != 1 || s.LongestStreak != 1 {
		t.Fatalf("%+v", s)
	}
}

func TestSummarizeErrors(t *testing.T) {
	bad := [][]Entry{
		nil,
		{{"17/12/2026", 10, 5, ""}},
		{{"2026-12-01", -5, 5, ""}},
		{{"2026-12-01", 2000, 5, ""}},
		{{"2026-12-01", 10, 11, ""}},
		{{"2026-12-01", 10, 5, ""}, {"2026-12-01", 20, 6, ""}},
	}
	for i, entries := range bad {
		if _, err := Summarize(entries); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoEntries()), ChartSVG(DemoEntries())
	if a != b || !strings.Contains(a, "#fb923c") || !strings.Contains(a, "#a78bfa") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1112-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "chart", "legminutes", "legnote", "indicators",
		"total", "average", "trend", "symptomdays", "avgenergy", "streak", "log", "try",
		"tryhint", "summarize", "limits", "up", "down", "steady", "energy", "minutes", "ok", "err"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
