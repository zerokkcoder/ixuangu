package domain

// Period identifies the granularity a watermark or task applies to.
type Period string

const (
	PeriodDaily    Period = "daily"
	PeriodIntraday Period = "intraday"
)

// TaskStatus is the lifecycle state of one engine task.
type TaskStatus string

const (
	TaskPending TaskStatus = "pending"
	TaskRunning TaskStatus = "running"
	TaskDone    TaskStatus = "done"
	TaskFailed  TaskStatus = "failed"
)

// IsValid reports whether the period is one of the engine-supported values.
func (p Period) IsValid() bool {
	return p == PeriodDaily || p == PeriodIntraday
}

// IsValid reports whether the status is one of the task lifecycle values.
func (s TaskStatus) IsValid() bool {
	return s == TaskPending || s == TaskRunning || s == TaskDone || s == TaskFailed
}

// Watermark is the last successful landing point for one code/period.
type Watermark struct {
	Code      StockCode
	Period    Period
	LastDate  string
	SourceAt  string
	UpdatedAt string
}

// EngineTask is the persisted state of one code/period job.
type EngineTask struct {
	Code      StockCode
	Period    Period
	Status    TaskStatus
	Detail    string
	UpdatedAt string
}

// QualityAlert records one blocked or suspicious ingestion outcome.
type QualityAlert struct {
	Code   StockCode
	Period Period
	Kind   string
	Detail string
	At     string
}
