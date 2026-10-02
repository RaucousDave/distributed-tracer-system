package types

import "time"

type Summary struct {
	TotalTraces   int `json:"total_traces"`
	TotalSpans    int `json:"total_spans"`
	AvgDurationMs int `json:"avg_duration_ms"`
	ErrorRate     int `json:"error_rate"`
}

type ServiceSummary struct {
	ServiceName   string `json:"service_name"`
	SpanCount     int    `json:"span_count"`
	AvgDurationMs int    `json:"avg_duration_ms"`
	ErrorCount    int    `json:"error_count"`
}

type HourStats struct {
	Hour       time.Time `json:"hour"`
	ErrorCount int       `json:"error_count"`
}
