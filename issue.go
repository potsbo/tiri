package main

import "sort"

// DayStatus represents the activity status of a day.
type DayStatus int

const (
	StatusNone     DayStatus = 0
	StatusComplete DayStatus = 1
	StatusPartial  DayStatus = 2
)

// LabelGroup holds per-day status and issue titles.
type LabelGroup struct {
	Dates  map[string]DayStatus
	Titles map[string][]string // date -> list of issue titles
}

func groupByLabel(issues []Issue) (map[string]*LabelGroup, []string) {
	type dayCounts struct {
		opened        int
		closedSameDay int
		titles        []string
	}

	// label -> date -> counts
	counts := make(map[string]map[string]*dayCounts)

	for _, iss := range issues {
		openDate := iss.CreatedAt.Format("2006-01-02")

		labels := iss.Labels
		if len(labels) == 0 {
			labels = []Label{{Name: "(unlabeled)"}}
		}

		isSameDayClosed := iss.ClosedAt != nil && iss.ClosedAt.Format("2006-01-02") == openDate

		for _, l := range labels {
			if counts[l.Name] == nil {
				counts[l.Name] = make(map[string]*dayCounts)
			}
			dc := counts[l.Name][openDate]
			if dc == nil {
				dc = &dayCounts{}
				counts[l.Name][openDate] = dc
			}
			dc.opened++
			if isSameDayClosed {
				dc.closedSameDay++
			}
			dc.titles = append(dc.titles, iss.Title)
		}
	}

	groups := make(map[string]*LabelGroup)
	for label, dateMap := range counts {
		g := &LabelGroup{
			Dates:  make(map[string]DayStatus),
			Titles: make(map[string][]string),
		}
		for date, dc := range dateMap {
			if dc.closedSameDay == dc.opened {
				g.Dates[date] = StatusComplete
			} else {
				g.Dates[date] = StatusPartial
			}
			g.Titles[date] = dc.titles
		}
		groups[label] = g
	}

	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	return groups, names
}
