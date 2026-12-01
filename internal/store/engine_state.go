package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ixuangu/internal/domain"
)

// UpsertWatermark records the last successful landing point for one code/period.
// Watermarks only move forward: a stale replay must never roll the date back.
func (s *SQLite) UpsertWatermark(ctx context.Context, code string, period domain.Period, date, sourceAt string) error {
	if _, err := domain.ParseStockCode(code); err != nil {
		return err
	}
	if !period.IsValid() {
		return fmt.Errorf("invalid period %q", period)
	}
	if _, err := domain.ParseDate(date); err != nil {
		return err
	}
	if sourceAt == "" {
		return fmt.Errorf("watermark %s/%s requires source_at", code, period)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO engine_watermark (code, period, last_date, source_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(code, period) DO UPDATE SET
			last_date = excluded.last_date,
			source_at = excluded.source_at,
			updated_at = CURRENT_TIMESTAMP
		WHERE excluded.last_date > last_date
		   OR (excluded.last_date = last_date AND excluded.source_at > source_at)`,
		code, string(period), date, sourceAt)
	if err != nil {
		return fmt.Errorf("upsert watermark: %w", err)
	}
	return nil
}

// Watermark returns one watermark row, or zero value if absent.
func (s *SQLite) Watermark(ctx context.Context, code string, period domain.Period) (domain.Watermark, error) {
	var row domain.Watermark
	var codeText, periodText string
	err := s.db.QueryRowContext(ctx, `SELECT code, period, last_date, source_at, updated_at
		FROM engine_watermark WHERE code = ? AND period = ?`, code, string(period)).
		Scan(&codeText, &periodText, &row.LastDate, &row.SourceAt, &row.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Watermark{}, nil
	}
	if err != nil {
		return domain.Watermark{}, fmt.Errorf("query watermark %s/%s: %w", code, period, err)
	}
	row.Code = domain.StockCode(codeText)
	row.Period = domain.Period(periodText)
	return row, nil
}

// RecordTask upserts the lifecycle state for one code/period task.
func (s *SQLite) RecordTask(ctx context.Context, task domain.EngineTask) error {
	if _, err := domain.ParseStockCode(string(task.Code)); err != nil {
		return err
	}
	if !task.Period.IsValid() {
		return fmt.Errorf("invalid period %q", task.Period)
	}
	if !task.Status.IsValid() {
		return fmt.Errorf("invalid task status %q", task.Status)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO engine_task (code, period, status, detail, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(code, period) DO UPDATE SET
			status = excluded.status,
			detail = excluded.detail,
			updated_at = CURRENT_TIMESTAMP`,
		string(task.Code), string(task.Period), string(task.Status), task.Detail)
	if err != nil {
		return fmt.Errorf("record engine task: %w", err)
	}
	return nil
}

// Task returns one task row, or zero value if absent.
func (s *SQLite) Task(ctx context.Context, code string, period domain.Period) (domain.EngineTask, error) {
	var row domain.EngineTask
	var codeText, periodText, statusText string
	err := s.db.QueryRowContext(ctx, `SELECT code, period, status, detail, updated_at
		FROM engine_task WHERE code = ? AND period = ?`, code, string(period)).
		Scan(&codeText, &periodText, &statusText, &row.Detail, &row.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.EngineTask{}, nil
	}
	if err != nil {
		return domain.EngineTask{}, fmt.Errorf("query engine task %s/%s: %w", code, period, err)
	}
	row.Code = domain.StockCode(codeText)
	row.Period = domain.Period(periodText)
	row.Status = domain.TaskStatus(statusText)
	return row, nil
}

// Watermarks returns all watermark rows ordered by code and period.
func (s *SQLite) Watermarks(ctx context.Context) ([]domain.Watermark, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code, period, last_date, source_at, updated_at
		FROM engine_watermark ORDER BY code, period`)
	if err != nil {
		return nil, fmt.Errorf("query watermarks: %w", err)
	}
	defer rows.Close()

	var marks []domain.Watermark
	for rows.Next() {
		var mark domain.Watermark
		var codeText, periodText string
		if err := rows.Scan(&codeText, &periodText, &mark.LastDate, &mark.SourceAt, &mark.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan watermark: %w", err)
		}
		mark.Code = domain.StockCode(codeText)
		mark.Period = domain.Period(periodText)
		marks = append(marks, mark)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate watermarks: %w", err)
	}
	return marks, nil
}

// Tasks returns all engine task rows ordered by code and period.
func (s *SQLite) Tasks(ctx context.Context) ([]domain.EngineTask, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code, period, status, detail, updated_at
		FROM engine_task ORDER BY code, period`)
	if err != nil {
		return nil, fmt.Errorf("query engine tasks: %w", err)
	}
	defer rows.Close()

	var tasks []domain.EngineTask
	for rows.Next() {
		var task domain.EngineTask
		var codeText, periodText, statusText string
		if err := rows.Scan(&codeText, &periodText, &statusText, &task.Detail, &task.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan engine task: %w", err)
		}
		task.Code = domain.StockCode(codeText)
		task.Period = domain.Period(periodText)
		task.Status = domain.TaskStatus(statusText)
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate engine tasks: %w", err)
	}
	return tasks, nil
}

// RecordQualityAlert stores one alert, ignoring duplicates by natural key.
func (s *SQLite) RecordQualityAlert(ctx context.Context, alert domain.QualityAlert) error {
	if _, err := domain.ParseStockCode(string(alert.Code)); err != nil {
		return err
	}
	if !alert.Period.IsValid() {
		return fmt.Errorf("invalid period %q", alert.Period)
	}
	if alert.Kind == "" {
		return fmt.Errorf("quality alert %s/%s requires kind", alert.Code, alert.Period)
	}
	if alert.At == "" {
		return fmt.Errorf("quality alert %s/%s requires at", alert.Code, alert.Period)
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO engine_quality_alert (code, period, kind, detail, at)
		VALUES (?, ?, ?, ?, ?)`,
		string(alert.Code), string(alert.Period), alert.Kind, alert.Detail, alert.At)
	if err != nil {
		return fmt.Errorf("record quality alert: %w", err)
	}
	return nil
}

// QualityAlerts returns all quality alert rows ordered by code, period, kind, at.
func (s *SQLite) QualityAlerts(ctx context.Context) ([]domain.QualityAlert, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code, period, kind, detail, at
		FROM engine_quality_alert ORDER BY code, period, kind, at`)
	if err != nil {
		return nil, fmt.Errorf("query quality alerts: %w", err)
	}
	defer rows.Close()

	var alerts []domain.QualityAlert
	for rows.Next() {
		var alert domain.QualityAlert
		var codeText, periodText string
		if err := rows.Scan(&codeText, &periodText, &alert.Kind, &alert.Detail, &alert.At); err != nil {
			return nil, fmt.Errorf("scan quality alert: %w", err)
		}
		alert.Code = domain.StockCode(codeText)
		alert.Period = domain.Period(periodText)
		alerts = append(alerts, alert)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quality alerts: %w", err)
	}
	return alerts, nil
}
