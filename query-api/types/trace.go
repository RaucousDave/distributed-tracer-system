package types

import "time"

type Status string

const (
	StatusOk      Status = "OK"
	StatusError   Status = "ERROR"
	StatusTimeout Status = "TIMEOUT"
)

type Trace struct {
	TraceId       string    `json:"trace_id"`
	RootService   string    `json:"root_service"`
	TotalDuration int64     `json:"total_duration"`
	SpanCount     int       `json:"span_count"`
	Status        Status    `json:"status"`
	StartedAt     time.Time `json:"started_at"`
}

type Span struct {
	SpanId        string    `json:"span_id" db:"span_id"`
	TraceId       string    `json:"trace_id" db:"trace_id"`
	ParentSpanId  *string   `json:"parent_span_id" db:"parent_span_id"`
	ServiceName   string    `json:"service_name" db:"service_name"`
	OperationName string    `json:"operation_name" db:"operation_name"`
	StartTime     time.Time `json:"start_time" db:"start_time"`
	EndTime       time.Time `json:"end_time" db:"end_time"`
	DurationMs    int64     `json:"duration_ms" db:"duration_ms"`
	Status        Status    `json:"status" db:"status"`
	ErrorMessage  string    `json:"error_message" db:"error_message"`
	HttpMethod    string    `json:"http_method" db:"http_method"`
	HttpStatus    int       `json:"http_status" db:"http_status"`
}

type SpanNode struct {
	Span
	Children []SpanNode `json:"children"`
}

type ListTracesFilter struct {
	From        *time.Time `query:"from"`
	To          *time.Time `query:"to"`
	RootService *string    `query:"service"`
	Status      *Status    `query:"status"`
	Page        int        `query:"page"`
	Limit       int        `query:"limit"`
}
