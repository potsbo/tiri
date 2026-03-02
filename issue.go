package main

import "sort"

// LabelGroup holds dates with activity and issue titles per date.
type LabelGroup struct {
	Dates  map[string]bool
	Titles map[string][]string // date -> list of issue titles
}

func groupByLabel(issues []Issue) (map[string]*LabelGroup, []string) {
	groups := make(map[string]*LabelGroup)

	for _, iss := range issues {
		if iss.ClosedAt == nil {
			continue
		}
		openDate := iss.CreatedAt.Format("2006-01-02")
		closeDate := iss.ClosedAt.Format("2006-01-02")
		if openDate != closeDate {
			continue
		}

		labels := iss.Labels
		if len(labels) == 0 {
			labels = []Label{{Name: "(unlabeled)"}}
		}
		for _, l := range labels {
			g := groups[l.Name]
			if g == nil {
				g = &LabelGroup{
					Dates:  make(map[string]bool),
					Titles: make(map[string][]string),
				}
				groups[l.Name] = g
			}
			g.Dates[openDate] = true
			g.Titles[openDate] = append(g.Titles[openDate], iss.Title)
		}
	}

	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	return groups, names
}
