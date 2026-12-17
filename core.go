package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Entry is one day in the movement diary, exactly as recorded by the user.
// Symptoms is a free-text note written by the user; it is only stored and
// counted, never interpreted.
type Entry struct {
	Date     string `json:"date"`     // YYYY-MM-DD
	Minutes  int    `json:"minutes"`  // minutes of movement that day
	Energy   int    `json:"energy"`   // perceived energy, 1-10 (0 = not recorded)
	Symptoms string `json:"symptoms"` // user's own note, may be empty
}

type DayReport struct {
	Date        string `json:"date"`
	Minutes     int    `json:"minutes"`
	Energy      int    `json:"energy"`
	Symptoms    string `json:"symptoms"`
	HasSymptoms bool   `json:"has_symptoms"`
}

type Summary struct {
	Agent         string      `json:"agent"`
	Date          string      `json:"date"`
	Days          int         `json:"days"`
	ActiveDays    int         `json:"active_days"`
	TotalMinutes  int         `json:"total_minutes"`
	AvgMinutes    float64     `json:"avg_minutes"`
	BestDate      string      `json:"best_date"`
	BestMinutes   int         `json:"best_minutes"`
	Trend         string      `json:"trend"` // up|down|steady (second half vs first half)
	TrendDeltaMin float64     `json:"trend_delta_min"`
	TrendDeltaPct float64     `json:"trend_delta_pct"`
	SymptomDays   int         `json:"symptom_days"`
	SymptomDates  []string    `json:"symptom_dates"`
	AvgEnergy     float64     `json:"avg_energy"`
	LongestStreak int         `json:"longest_streak"`
	Entries       []DayReport `json:"entries"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// TrendOf compares the average minutes of the second half of the period with
// the first half. It describes the recorded minutes only.
func TrendOf(firstAvg, secondAvg float64) string {
	switch {
	case secondAvg > firstAvg+0.05:
		return "up"
	case secondAvg < firstAvg-0.05:
		return "down"
	default:
		return "steady"
	}
}

func Summarize(entries []Entry) (Summary, error) {
	if len(entries) == 0 {
		return Summary{}, fmt.Errorf("no entries")
	}
	sorted := append([]Entry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Date < sorted[j].Date })
	s := Summary{Agent: "ara1112", Date: "2026-12-17", Days: len(sorted),
		SymptomDates: []string{}, Entries: []DayReport{}}
	seen := map[string]bool{}
	var energySum, energyCount int
	streak := 0
	var prev time.Time
	for i, e := range sorted {
		day, err := time.Parse("2006-01-02", e.Date)
		if err != nil {
			return Summary{}, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", e.Date)
		}
		if seen[e.Date] {
			return Summary{}, fmt.Errorf("duplicate date %s", e.Date)
		}
		seen[e.Date] = true
		if e.Minutes < 0 || e.Minutes > 1440 {
			return Summary{}, fmt.Errorf("minutes out of range on %s", e.Date)
		}
		if e.Energy < 0 || e.Energy > 10 {
			return Summary{}, fmt.Errorf("energy out of range 0-10 on %s", e.Date)
		}
		note := strings.TrimSpace(e.Symptoms)
		rep := DayReport{Date: e.Date, Minutes: e.Minutes, Energy: e.Energy,
			Symptoms: note, HasSymptoms: note != ""}
		s.Entries = append(s.Entries, rep)
		s.TotalMinutes += e.Minutes
		if e.Minutes > 0 {
			s.ActiveDays++
		}
		if e.Minutes > s.BestMinutes {
			s.BestMinutes = e.Minutes
			s.BestDate = e.Date
		}
		if rep.HasSymptoms {
			s.SymptomDays++
			s.SymptomDates = append(s.SymptomDates, e.Date)
		}
		if e.Energy > 0 {
			energySum += e.Energy
			energyCount++
		}
		// Streak of consecutive calendar days with recorded movement.
		if e.Minutes > 0 && (i == 0 || day.Sub(prev) == 24*time.Hour) {
			streak++
		} else if e.Minutes > 0 {
			streak = 1
		} else {
			streak = 0
		}
		if streak > s.LongestStreak {
			s.LongestStreak = streak
		}
		prev = day
	}
	s.AvgMinutes = round1(float64(s.TotalMinutes) / float64(s.Days))
	if energyCount > 0 {
		s.AvgEnergy = round1(float64(energySum) / float64(energyCount))
	}
	half := s.Days / 2
	if half > 0 {
		var first, second int
		for i, e := range sorted {
			if i < half {
				first += e.Minutes
			} else {
				second += e.Minutes
			}
		}
		firstAvg := float64(first) / float64(half)
		secondAvg := float64(second) / float64(s.Days-half)
		s.Trend = TrendOf(firstAvg, secondAvg)
		s.TrendDeltaMin = round1(secondAvg - firstAvg)
		if firstAvg > 0 {
			s.TrendDeltaPct = round1((secondAvg - firstAvg) / firstAvg * 100)
		}
	} else {
		s.Trend = "steady"
	}
	return s, nil
}

func DemoEntries() []Entry {
	return []Entry{
		{"2026-12-08", 25, 6, ""},
		{"2026-12-09", 40, 7, ""},
		{"2026-12-10", 15, 5, "stiff knee in the morning (my note)"},
		{"2026-12-11", 55, 8, ""},
		{"2026-12-12", 30, 6, ""},
		{"2026-12-13", 70, 9, ""},
		{"2026-12-14", 20, 5, "tired legs after the walk (my note)"},
		{"2026-12-15", 45, 7, ""},
		{"2026-12-16", 60, 8, ""},
		{"2026-12-17", 50, 8, ""},
	}
}
