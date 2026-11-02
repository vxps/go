package ledger

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type ReportSummary struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	ByCategory map[string]float64 `json:"by_category"`
}

func GetReportSummary(
	ctx context.Context,
	from string,
	to string,
) (ReportSummary, error) {

	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return ReportSummary{}, fmt.Errorf("invalid from date")
	}

	end, err := time.Parse("2006-01-02", to)
	if err != nil {
		return ReportSummary{}, fmt.Errorf("invalid to date")
	}

	if start.After(end) {
		return ReportSummary{}, fmt.Errorf("from must be before to")
	}

	key := fmt.Sprintf("report:summary:%s:%s", from, to)

	cached, err := Redis.Get(ctx, key).Bytes()

	if err == nil {
		var report ReportSummary

		if json.Unmarshal(cached, &report) == nil {
			log.Println("Redis cache HIT:", key)
			return report, nil
		}
	} else if err != redis.Nil {
		log.Println("Redis read error:", err)
	}

	log.Println("Redis cache MISS:", key)

	report := ReportSummary{
		From:       from,
		To:         to,
		ByCategory: make(map[string]float64),
	}

	rows, err := DB.QueryContext(ctx, `
		SELECT category, SUM(amount)::double precision
		FROM expenses
		WHERE date BETWEEN $1 AND $2
		GROUP BY category
	`, from, to)

	if err != nil {
		return ReportSummary{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		var amount float64

		if err := rows.Scan(&category, &amount); err != nil {
			return ReportSummary{}, err
		}

		report.ByCategory[category] = amount
	}

	if err := rows.Err(); err != nil {
		return ReportSummary{}, err
	}

	data, err := json.Marshal(report)
	if err != nil {
		return ReportSummary{}, err
	}

	if err := Redis.Set(
		ctx,
		key,
		data,
		30*time.Second,
	).Err(); err != nil {
		log.Println("Redis write error:", err)
	}

	return report, nil
}
