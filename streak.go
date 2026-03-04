package main

import (
	"sort"
	"time"
)

func calcStreaks(dates map[string]DayStatus) (current, longest int) {
	// Only count complete days for streaks.
	completeDates := make(map[string]bool)
	for d, s := range dates {
		if s == StatusComplete {
			completeDates[d] = true
		}
	}

	if len(completeDates) == 0 {
		return 0, 0
	}

	sorted := make([]string, 0, len(completeDates))
	for d := range completeDates {
		sorted = append(sorted, d)
	}
	sort.Strings(sorted)

	today := time.Now().Format("2006-01-02")

	check := today
	if !completeDates[check] {
		yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		if completeDates[yesterday] {
			check = yesterday
		} else {
			check = ""
		}
	}
	if check != "" {
		d, _ := time.Parse("2006-01-02", check)
		for completeDates[d.Format("2006-01-02")] {
			current++
			d = d.AddDate(0, 0, -1)
		}
	}

	streak := 1
	for i := 1; i < len(sorted); i++ {
		prev, _ := time.Parse("2006-01-02", sorted[i-1])
		cur, _ := time.Parse("2006-01-02", sorted[i])
		if cur.Sub(prev).Hours() == 24 {
			streak++
		} else {
			streak = 1
		}
		if streak > longest {
			longest = streak
		}
	}
	if 1 > longest {
		longest = 1
	}

	return current, longest
}
