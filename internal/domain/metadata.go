package domain

// InstrumentKind distinguishes stocks from indices inside the local universe.
type InstrumentKind string

const (
	InstrumentStock InstrumentKind = "stock"
	InstrumentIndex InstrumentKind = "index"
)

// TradingDay is one calendar row with its upstream freshness marker.
type TradingDay struct {
	Date      string
	IsTrading bool
	SourceAt  string
}

// Instrument is one entry in the local universe.
type Instrument struct {
	Code     StockCode
	Name     string
	Kind     InstrumentKind
	SourceAt string
}
