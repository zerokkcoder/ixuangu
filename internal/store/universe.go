package store

import (
	"context"
	"fmt"

	"ixuangu/internal/domain"
)

// UpsertInstruments stores universe rows, replacing duplicates by code.
func (s *SQLite) UpsertInstruments(ctx context.Context, instruments []domain.Instrument) error {
	for _, instrument := range instruments {
		code, err := domain.ParseStockCode(string(instrument.Code))
		if err != nil {
			return err
		}
		if instrument.Kind != domain.InstrumentStock && instrument.Kind != domain.InstrumentIndex {
			return fmt.Errorf("instrument %s has invalid kind %q", code, instrument.Kind)
		}
		if instrument.SourceAt == "" {
			return fmt.Errorf("instrument %s requires source_at", code)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin instrument transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, instrument := range instruments {
		_, err := tx.ExecContext(ctx, `INSERT INTO universe (code, name, kind, source_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(code) DO UPDATE SET name = excluded.name, kind = excluded.kind, source_at = excluded.source_at`,
			string(instrument.Code), instrument.Name, string(instrument.Kind), instrument.SourceAt)
		if err != nil {
			return fmt.Errorf("upsert instrument: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit instrument transaction: %w", err)
	}
	return nil
}

// Instrument returns one universe row, or zero value if absent.
func (s *SQLite) Instrument(ctx context.Context, code string) (domain.Instrument, error) {
	var instrument domain.Instrument
	var codeText, kind string
	err := s.db.QueryRowContext(ctx, `SELECT code, name, kind, source_at FROM universe WHERE code = ?`, code).
		Scan(&codeText, &instrument.Name, &kind, &instrument.SourceAt)
	if err != nil {
		return domain.Instrument{}, fmt.Errorf("query instrument %s: %w", code, err)
	}
	instrument.Code = domain.StockCode(codeText)
	instrument.Kind = domain.InstrumentKind(kind)
	return instrument, nil
}

// InstrumentCodes returns all universe codes in code order.
func (s *SQLite) InstrumentCodes(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code FROM universe ORDER BY code`)
	if err != nil {
		return nil, fmt.Errorf("query universe codes: %w", err)
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scan instrument code: %w", err)
		}
		codes = append(codes, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate universe codes: %w", err)
	}
	return codes, nil
}
