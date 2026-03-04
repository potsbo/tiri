package main

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/term"
)

func runGraph(groups map[string]*LabelGroup, labels []string) {
	for i, label := range labels {
		if i > 0 {
			fmt.Println()
		}
		g := groups[label]
		printContribGraph(label, g.Dates)
		current, longest := calcStreaks(g.Dates)
		fmt.Printf(" Current streak: %d days  |  Longest streak: %d days\n", current, longest)
	}
}

func termWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 160
	}
	return w
}

func printContribGraph(title string, dates map[string]DayStatus) {
	fmt.Printf("\033[1m%s\033[0m\n", title)
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	// Each cell: 2 sextant chars per column ≈ square aspect ratio.
	// Row label: " Sun " = 5 chars prefix.
	colWidth := 2
	prefix := 5
	maxCols := (termWidth() - prefix) / colWidth
	if maxCols > 53 {
		maxCols = 53
	}
	if maxCols < 1 {
		maxCols = 1
	}

	totalDays := (maxCols-1)*7 + int(today.Weekday()) + 1
	endDay := today
	startDay := endDay.AddDate(0, 0, -(totalDays - 1))

	type week [7]int
	var weeks []week

	d := startDay
	for d.Before(endDay.AddDate(0, 0, 1)) {
		var w week
		for i := 0; i < 7; i++ {
			if d.After(endDay) {
				w[i] = -1
			} else if status, ok := dates[d.Format("2006-01-02")]; ok {
				w[i] = int(status)
			}
			d = d.AddDate(0, 0, 1)
		}
		weeks = append(weeks, w)
	}

	// Month labels.
	fmt.Print("     ")
	d = startDay
	prevMonth := time.Month(0)
	debt := 0
	for range weeks {
		mon := d.Month()
		if debt > 0 {
			// Previous label overflowed into this column; skip chars to realign.
			if debt >= colWidth {
				debt -= colWidth
			} else {
				fmt.Print("  "[debt:])
				debt = 0
			}
		} else if mon != prevMonth {
			label := mon.String()[:3]
			fmt.Print(label)
			debt = len(label) - colWidth
			prevMonth = mon
		} else {
			fmt.Print("  ")
		}
		d = d.AddDate(0, 0, 7)
	}
	fmt.Println()

	dayLabels := [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	for row := 0; row < 7; row++ {
		fmt.Printf(" %s ", dayLabels[row])
		for _, w := range weeks {
			bg := "236"
			if w[row] == int(StatusComplete) {
				bg = "34"
			} else if w[row] == int(StatusPartial) {
				bg = "178"
			}
			if w[row] == -1 {
				// no output for future/out-of-range cells
			} else {
				fmt.Printf("\033[48;5;%sm  \033[0m", bg)
			}
		}
		fmt.Println()
	}
}
