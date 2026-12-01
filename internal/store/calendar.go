package store

import (
	"context"
	"fmt"

	"ixuangu/internal/domain"
)

// UpsertTradingDays stores calendar rows, replacing duplicates by date.
func (s *SQLite) UpsertTradingDays(ctx context.Context, days []domain.TradingDay) error {
	for _, day := range days {
		if _, err := domain.ParseDate(day.Date); err != nil {
			return err
		}
		if day.SourceAt == "" {
			return fmt.Errorf("trading day %s requires source_at", day.Date)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin trading day transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, day := range days {
		isTrading := 0
		if day.IsTrading {
			isTrading = 1
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO trading_calendar (date, is_trading, source_at)
			VALUES (?, ?, ?)
			ON CONFLICT(date) DO UPDATE SET is_trading = excluded.is_trading, source_at = excluded.source_at`,
			day.Date, isTrading, day.SourceAt)
		if err != nil {
			return fmt.Errorf("upsert trading day: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit trading day transaction: %w", err)
	}
	return nil
}

// TradingDay returns one calendar row, or zero value if absent.
func (s *SQLite) TradingDay(ctx context.Context, date string) (domain.TradingDay, error) {
	var day domain.TradingDay
	var isTrading int
	err := s.db.QueryRowContext(ctx, `SELECT date, is_trading, source_at FROM trading_calendar WHERE date = ?`, date).
		Scan(&day.Date, &isTrading, &day.SourceAt)
	if err != nil {
		return domain.TradingDay{}, fmt.Errorf("query trading day %s: %w", date, err)
	}
	day.IsTrading = isTrading == 1
	return day, nil
}

// TradingDatesBetween returns inclusive trading dates between two dates.
func (s *SQLite) TradingDatesBetween(ctx context.Context, start, end string) ([]string, error) {
	if _, _, err := domain.ValidateDateRange(start, end); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT date FROM trading_calendar
		WHERE is_trading = 1 AND date BETWEEN ? AND ? ORDER BY date`, start, end)
	if err != nil {
		return nil, fmt.Errorf("query trading dates: %w", err)
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("scan trading date: %w", err)
		}
		dates = append(dates, date)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate trading dates: %w", err)
	}
	return dates, nil
}
