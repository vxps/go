package service

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"

	"ledger/internal/domain"
)

const (
	DefaultWorkers = 4
	MaxWorkers     = 32
)

type importJob struct {
	index int
	tx    domain.Transaction
}

type importOutcome struct {
	index int
	err   error
}

func (s *LedgerService) ImportTransactions(ctx context.Context, userID int64, txs []domain.Transaction, workers int) (domain.ImportResult, error) {
	if len(txs) == 0 {
		return domain.ImportResult{Errors: []domain.ImportError{}}, nil
	}
	workers = normalizeWorkers(workers, len(txs))

	jobs := make(chan importJob)
	results := make(chan importOutcome)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.importWorker(ctx, userID, jobs, results)
		}()
	}

	go func() {
		defer close(jobs)
		for i, tx := range txs {
			select {
			case <-ctx.Done():
				return
			case jobs <- importJob{index: i, tx: tx}:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var accepted, rejected atomic.Int64
	importErrors := make([]domain.ImportError, 0)
	collected := make(chan struct{})

	go func() {
		defer close(collected)
		for outcome := range results {
			if outcome.err != nil {
				rejected.Add(1)
				importErrors = append(importErrors, domain.ImportError{
					Index:   outcome.index,
					Message: outcome.err.Error(),
				})
				continue
			}
			accepted.Add(1)
		}
	}()

	<-collected

	sort.Slice(importErrors, func(i, j int) bool {
		return importErrors[i].Index < importErrors[j].Index
	})

	result := domain.ImportResult{
		Accepted: int(accepted.Load()),
		Rejected: int(rejected.Load()),
		Errors:   importErrors,
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	return result, nil
}

func (s *LedgerService) importWorker(ctx context.Context, userID int64, jobs <-chan importJob, results chan<- importOutcome) {
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}

			_, err := s.AddTransaction(ctx, userID, job.tx)

			select {
			case <-ctx.Done():
				return
			case results <- importOutcome{index: job.index, err: err}:
			}
		}
	}
}

func normalizeWorkers(workers, jobs int) int {
	if workers <= 0 {
		workers = DefaultWorkers
	}
	if workers > MaxWorkers {
		workers = MaxWorkers
	}
	if workers > jobs {
		workers = jobs
	}
	return workers
}
