package domain

import (
	"fmt"
	"math"
	"time"
)

type CategoryReport struct {
	Category string
	Spent    int
	Limit    int
	Percent  float64
}

type ReportSummary struct {
	From       string
	To         string
	Total      int
	Categories []CategoryReport
}

func NewCategoryReport(category string, spent, limit int) CategoryReport {
	report := CategoryReport{Category: category, Spent: spent, Limit: limit}
	if limit > 0 {
		report.Percent = math.Round(float64(spent)*10000/float64(limit)) / 100
	}
	return report
}

func (r ReportSummary) Totals() map[string]int {
	totals := make(map[string]int, len(r.Categories))
	for _, c := range r.Categories {
		totals[c.Category] = c.Spent
	}
	return totals
}

func ParsePeriod(from, to string) (time.Time, time.Time, error) {
	start, err := time.Parse(DateLayout, from)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: from must be in YYYY-MM-DD format", ErrValidation)
	}
	end, err := time.Parse(DateLayout, to)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: to must be in YYYY-MM-DD format", ErrValidation)
	}
	if start.After(end) {
		return time.Time{}, time.Time{}, ErrInvalidPeriod
	}
	return start, end, nil
}
