package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"
)

type Status string

const (
	StatusOK      Status = "OK"
	StatusError   Status = "ERROR"
	StatusTimeout Status = "TIMEOUT"
)

type Span struct {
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
	HttpStatus    Status    `json:"http_status"`
}

func GenerateId() string {
	return fmt.Sprintf("span_%08x", rand.Uint32())
}

func EmitSpan(span Span) {
	go func() {
		jsonData, err := json.Marshal(span)
		if err != nil {
			fmt.Println("Failed to marshal data", err)
			return
		}

		resp, err := http.Post("http://collector/4173", "application/json", bytes.NewBuffer(jsonData))

		if err != nil {
			fmt.Println("Failed to send span to collector ", err)
			return
		}

		defer resp.Body.Close()
	}()
}
