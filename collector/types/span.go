package types

import "time"

type Status string

const (
	StatusOk      Status = "OK"
	StatusError   Status = "ERROR"
	StatusTimeout Status = "TIMEOUT"
)

type CreateSpanDto struct {
	SpanId        string    `json:"span_id"`
	TraceId       string    `json:"trace_id"`
	ParentSpanId  string    `json:"parent_span_id"`
	ServiceName   string    `json:"service_name"`
	OperationName string    `json:"operation_name"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	DurationMs    int64     `json:"duration_ms"`
	Status        Status    `json:"status"`
	ErrorMessage  string    `json:"error_message"`
	HttpMethod    string    `json:"http_method"`
	HttpStatus    int       `json:"http_status"`
}
