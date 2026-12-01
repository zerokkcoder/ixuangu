package barstore

import (
	"path/filepath"

	"ixuangu/internal/domain"
)

// IntradayDayPath returns the shard path for one code/date intraday shard.
func IntradayDayPath(dataDir string, code domain.StockCode, date string) string {
	return filepath.Join(dataDir, "intraday", string(code), date+".parquet")
}
