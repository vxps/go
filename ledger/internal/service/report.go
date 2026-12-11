package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"ledger/internal/domain"
)

func (s *LedgerService) GetReportSummary(ctx context.Context, userID int64, from, to string) (domain.ReportSummary, error) {
	start, end, err := domain.ParsePeriod(from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}

	key := fmt.Sprintf("report:summary:%d:%s:%s", userID, from, to)

	if report, ok := s.cachedReport(ctx, key); ok {
		log.Printf("cache HIT %s", key)
		return report, nil
	}
	log.Printf("cache MISS %s", key)

	report, err := s.buildReport(ctx, userID, start, end)
	if err != nil {
		return domain.ReportSummary{}, err
	}
	report.From = from
	report.To = to

	if data, err := json.Marshal(report); err == nil {
		if err := s.cache.Set(ctx, key, data, reportCacheTTL); err != nil {
			log.Printf("cache: write %s: %v", key, err)
		}
	}
	return report, nil
}

func (s *LedgerService) cachedReport(ctx context.Context, key string) (domain.ReportSummary, bool) {
	data, err := s.cache.Get(ctx, key)
	if err != nil {
		if !errors.Is(err, domain.ErrCacheMiss) {
			log.Printf("cache: read %s: %v", key, err)
		}
		return domain.ReportSummary{}, false
	}

	var report domain.ReportSummary
	if err := json.Unmarshal(data, &report); err != nil {
		return domain.ReportSummary{}, false
	}
	return report, true
}

func (s *LedgerService) buildReport(ctx context.Context, userID int64, from, to time.Time) (domain.ReportSummary, error) {
	categories, limits, err := s.reportCategories(ctx, userID, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}

	stopHeartbeat := s.startHeartbeat(ctx, userID)
	defer stopHeartbeat()

	results := make([]domain.CategoryReport, len(categories))
	errs := make([]error, len(categories))

	var wg sync.WaitGroup
	for i, category := range categories {
		wg.Add(1)
		go func(i int, category string) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				errs[i] = ctx.Err()
				return
			default:
			}

			spent, err := s.expenses.SumByCategoryPeriod(ctx, userID, category, from, to)
			if err != nil {
				errs[i] = err
				return
			}
			results[i] = domain.NewCategoryReport(category, spent, limits[category])
		}(i, category)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		log.Printf("report: calculation for user %d interrupted: %v", userID, err)
		return domain.ReportSummary{}, err
	}
	for _, err := range errs {
		if err != nil {
			return domain.ReportSummary{}, fmt.Errorf("calculate report: %w", err)
		}
	}

	report := domain.ReportSummary{Categories: results}
	for _, r := range results {
		report.Total += r.Spent
	}
	return report, nil
}

func (s *LedgerService) reportCategories(ctx context.Context, userID int64, from, to time.Time) ([]string, map[string]int, error) {
	spentCategories, err := s.expenses.Categories(ctx, userID, from, to)
	if err != nil {
		return nil, nil, fmt.Errorf("list categories: %w", err)
	}

	budgets, err := s.budgets.List(ctx, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("list budgets: %w", err)
	}

	limits := make(map[string]int, len(budgets))
	seen := make(map[string]struct{}, len(spentCategories)+len(budgets))
	categories := make([]string, 0, len(spentCategories)+len(budgets))

	for _, c := range spentCategories {
		if _, ok := seen[c]; !ok {
			seen[c] = struct{}{}
			categories = append(categories, c)
		}
	}
	for _, b := range budgets {
		limits[b.Category] = b.Limit
		if _, ok := seen[b.Category]; !ok {
			seen[b.Category] = struct{}{}
			categories = append(categories, b.Category)
		}
	}

	sort.Strings(categories)
	return categories, limits, nil
}

func (s *LedgerService) startHeartbeat(ctx context.Context, userID int64) func() {
	ticker := time.NewTicker(s.heartbeatPeriod)
	done := make(chan struct{})
	stopped := make(chan struct{})

	go func() {
		defer close(stopped)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				log.Printf("report: calculating summary for user %d", userID)
			case <-ctx.Done():
				log.Printf("report: heartbeat stopped for user %d: %v", userID, ctx.Err())
				return
			case <-done:
				log.Printf("report: heartbeat stopped for user %d", userID)
				return
			}
		}
	}()

	return func() {
		close(done)
		<-stopped
	}
}
