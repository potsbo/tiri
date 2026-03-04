package main

import (
	"fmt"
	"strings"
	"time"
)

func runList(groups map[string]*LabelGroup, labels []string) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	for i, label := range labels {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("\033[1m%s\033[0m\n", label)

		g := groups[label]

		for day := 0; day < 30; day++ {
			d := today.AddDate(0, 0, -day)
			key := d.Format("2006-01-02")
			weekday := d.Format("Mon")
			if titles := g.Titles[key]; len(titles) > 0 {
				if g.Dates[key] == StatusComplete {
					fmt.Printf("  %s %s  \033[32m✔\033[0m  %s\n", key, weekday, strings.Join(titles, ", "))
				} else {
					fmt.Printf("  %s %s  \033[33m△\033[0m  %s\n", key, weekday, strings.Join(titles, ", "))
				}
			} else {
				fmt.Printf("  %s %s  \033[90m·\033[0m\n", key, weekday)
			}
		}

		current, longest := calcStreaks(g.Dates)
		fmt.Printf(" Current streak: %d days  |  Longest streak: %d days\n", current, longest)
	}
}
