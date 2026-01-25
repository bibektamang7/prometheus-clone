package tsdb

import "time"

type TimeSeries struct {
	Metric string
	Lables string
	Value  float64
	Time   time.Time
}
