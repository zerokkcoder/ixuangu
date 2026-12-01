package barstore

import (
	"errors"
	"fmt"
	"os"

	"ixuangu/internal/domain"
)

// ReadRange reads bars whose dates fall inside an inclusive range.
func ReadRange(dataDir string, code domain.StockCode, start, end string) ([]domain.Bar, error) {
	from, to, err := domain.ValidateDateRange(start, end)
	if err != nil {
		return nil, fmt.Errorf("invalid date range: %w", err)
	}

	var result []domain.Bar
	for year := from.Year(); year <= to.Year(); year++ {
		bars, err := ReadYear(dataDir, code, year)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read year %d: %w", year, err)
		}
		for _, bar := range bars {
			if bar.Date >= start && bar.Date <= end {
				result = append(result, bar)
			}
		}
	}
	return result, nil
}
