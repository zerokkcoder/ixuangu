package history

import (
	"context"
	"fmt"
	"os"
	"time"

	adata "github.com/onepiecelover/adata-go"
	"github.com/onepiecelover/adata-go/pkg/types"

	"ixuangu/internal/domain"
)

// AdataSource fetches qfq daily bars through adata-go.
type AdataSource struct{}

// FetchBars implements HistorySource.
// shortcut: adata-go GetMarket ignores context, timeout is checked around the call; upgrade when the SDK accepts context.
// shortcut: adata-go SetProxy is global and ignores NO_PROXY host lists; only NO_PROXY="*" disables proxy, upgrade when the SDK supports per-host bypass.
func (AdataSource) FetchBars(ctx context.Context, code domain.StockCode, start, end time.Time) ([]domain.Bar, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("fetch bars: %w", err)
	}

	proxy := os.Getenv("HTTPS_PROXY")
	if proxy == "" {
		proxy = os.Getenv("HTTP_PROXY")
	}
	if os.Getenv("NO_PROXY") == "*" {
		proxy = ""
	}
	adata.SetProxy(proxy != "", proxy)

	data, err := adata.Stock.Market.GetMarket(&types.MarketParams{
		StockCode:  string(code),
		StartDate:  start,
		EndDate:    end,
		KType:      1,
		AdjustType: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch bars from adata: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("fetch bars: %w", err)
	}

	bars := make([]domain.Bar, 0, len(data))
	for _, d := range data {
		bars = append(bars, domain.Bar{
			Code: code, Date: d.TradeDate, Open: d.Open, High: d.High,
			Low: d.Low, Close: d.Close, Volume: d.Volume,
		})
	}
	return bars, nil
}
