package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/RaucousDave/tracing/query-api/types"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func DbConnect() *pgxpool.Pool {
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading environment variables ", err)
	}

	dbUrl := os.Getenv("DATABASE_URL")
	db, err := pgxpool.New(context.TODO(), dbUrl)

	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("Failed to connect to db: ", err)
	}

	DB = db
	return db
}

func ListTraces(c context.Context, filter types.ListTracesFilter) ([]types.Trace, int, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	offset := (filter.Page - 1) * filter.Limit
	rows, err := DB.Query(context.Background(), `SELECT
			  trace_id,
			  (ARRAY_AGG(service_name) FILTER (WHERE parent_span_id IS NULL OR parent_span_id = ''))[1] AS root_service,
			  ROUND(EXTRACT(EPOCH FROM (MAX(end_time) - MIN(start_time))) * 1000)::int AS total_duration_ms,
			  COUNT(*)::int AS span_count,
			  CASE WHEN BOOL_OR(status = 'ERROR') THEN 'ERROR' ELSE 'OK' END AS status,
			  MIN(start_time) AS started_at,
			  COUNT(*) OVER()::int AS total_traces
			FROM spans
			GROUP BY trace_id
			HAVING ($1::timestamptz IS NULL OR MIN(start_time) >= $1)
			   AND ($2::timestamptz IS NULL OR MIN(start_time) <  $2)
		   AND ($3::text IS NULL OR
		        (ARRAY_AGG(service_name) FILTER (WHERE parent_span_id IS NULL OR parent_span_id = ''))[1] = $3)
			   AND ($4::text IS NULL OR
			        (CASE WHEN BOOL_OR(status = 'ERROR') THEN 'ERROR' ELSE 'OK' END) = $4)
			ORDER BY started_at DESC, trace_id DESC
			LIMIT $5 OFFSET $6`,
		filter.From, filter.To, filter.RootService, filter.Status, filter.Limit, offset)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	traces := make([]types.Trace, 0, filter.Limit)
	var windowTotal int
	total := 0
	for rows.Next() {
		var t types.Trace
		// root_service can be NULL (e.g. failed transfers that never
		// emitted a gateway root span). Scan nullable, fall back to
		// "unknown" so the JSON contract (string) holds.
		var root sql.NullString
		if err := rows.Scan(&t.TraceId, &root, &t.TotalDuration, &t.SpanCount, &t.Status, &t.StartedAt, &windowTotal); err != nil {
			return nil, 0, err
		}
		if root.Valid {
			t.RootService = root.String
		} else {
			t.RootService = "unknown"
		}
		// COUNT(*) OVER() repeats the grand total on every row.
		total = windowTotal
		traces = append(traces, t)
	}

	return traces, total, rows.Err()
}

func GetTraceById(id string) ([]types.Span, error) {
	// Flat fetch: one row per span for this trace, oldest first.
	// Column order must match the Scan order below and the migration:
	// span_id, trace_id, parent_span_id, service, operation,
	// start, end, duration, status, error_message, http_method, http_status.
	rows, err := DB.Query(context.Background(), `SELECT span_id, trace_id, parent_span_id, service_name, operation_name, start_time, end_time, duration_ms, status, error_message, http_method, http_status FROM spans WHERE trace_id=$1 ORDER BY start_time ASC, span_id ASC`, id)
	if err != nil {
		return nil, err
	}
	// Close as soon as we return: placed here (not inside the loop)
	// so early scan errors still release the connection.
	defer rows.Close()

	// Start empty (not nil) so JSON renders [] instead of null on no rows.
	spans := make([]types.Span, 0)
	for rows.Next() {
		var s types.Span
		// Nullable holders: parent is already *string in the struct,
		// but error/http columns can be NULL in DB while the struct
		// holds plain string/int, so scan NULLs here first.
		var errMsg, httpMethod *string
		var httpStatus *int

		if err := rows.Scan(&s.SpanId, &s.TraceId, &s.ParentSpanId, &s.ServiceName, &s.OperationName, &s.StartTime, &s.EndTime, &s.DurationMs, &s.Status, &errMsg, &httpMethod, &httpStatus); err != nil {
			return nil, err
		}

		// Copy NULLs across only when present, else keep zero value.
		if errMsg != nil {
			s.ErrorMessage = *errMsg
		}
		if httpMethod != nil {
			s.HttpMethod = *httpMethod
		}
		if httpStatus != nil {
			s.HttpStatus = *httpStatus
		}

		spans = append(spans, s)

	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return spans, nil

}

// BuildSpanTree turns the flat span list into a forest for the waterfall.
//
// How it works, step by step:
//  1. Lookup: index every span by its span_id so parent lookups are O(1).
//     Each entry starts with an empty children bag.
//  2. Link: walk the list once more. If a span has no parent (NULL or "")
//     or its parent is missing (partial trace, e.g. failed transfer with
//     no gateway root), it is a root. Otherwise append it to the parent's
//     children bag found via the lookup.
//  3. Roots: return all roots. Healthy traces return 1 root (api-gateway);
//     partial/error traces may return 0 (empty input) or several orphans,
//     which the frontend should render as separate trees.
func BuildSpanTree(spans []types.Span) []types.SpanNode {
	// Group child ids by parent id first, so recursion below sees the
	// full family even for 3+ levels (gateway -> transaction -> notify).
	// A plain two-pass value-copy would freeze the parent copy before
	// grandchildren link; grouping then recursing avoids that staleness.
	byParent := make(map[string][]types.Span, len(spans))
	// byId lets us find any span body by id when recursing.
	byId := make(map[string]types.Span, len(spans))
	// roots holds top-level spans in start_time order.
	roots := make([]types.SpanNode, 0, 1)

	for _, s := range spans {
		byId[s.SpanId] = s
		// No parent, empty parent, or parent outside this trace:
		// remember as candidate root, decide after the full map exists.
		if s.ParentSpanId == nil || *s.ParentSpanId == "" {
			continue
		}
		byParent[*s.ParentSpanId] = append(byParent[*s.ParentSpanId], s)
	}

	// Recursive builder: one node plus its whole subtree.
	// Defined as a closure so it captures byParent/byId without globals.
	var build func(s types.Span) types.SpanNode
	build = func(s types.Span) types.SpanNode {
		node := types.SpanNode{
			Span:     s,
			Children: make([]types.SpanNode, 0),
		}
		// Attach every direct child, each with its own subtree.
		for _, child := range byParent[s.SpanId] {
			node.Children = append(node.Children, build(child))
		}
		return node
	}

	// Emit roots in the original time order so the waterfall is stable.
	for _, s := range spans {
		// Root = no parent, empty parent, or parent id not in this trace
		// (covers collector loss and failed transfers with no gateway span).
		if s.ParentSpanId == nil || *s.ParentSpanId == "" {
			roots = append(roots, build(s))
			continue
		}
		if _, ok := byId[*s.ParentSpanId]; !ok {
			roots = append(roots, build(s))
		}
	}

	return roots
}

func GetSummaryStats() (types.Summary, error) {
	var s types.Summary

	if err := DB.QueryRow(context.Background(), `SELECT
  COUNT(DISTINCT trace_id)::int AS total_traces,
  COUNT(*)::int AS total_spans,
  COALESCE(ROUND(AVG(duration_ms))::int, 0) AS avg_duration_ms,
  COALESCE(ROUND((COUNT(*) FILTER (WHERE status = 'ERROR'))::float / NULLIF(COUNT(*), 0) * 100)::int, 0) AS error_rate
	FROM spans;`).Scan(&s.TotalTraces, &s.TotalSpans, &s.AvgDurationMs, &s.ErrorRate); err != nil {
		return types.Summary{}, err
	}

	fmt.Println("Summary from db: ", s)

	return s, nil
}

func GetStatsByServices() ([]types.ServiceSummary, error) {
	rows, err := DB.Query(context.Background(), `SELECT
  service_name AS service,
  COUNT(*)::int AS span_count,
  COALESCE(ROUND(AVG(duration_ms))::int, 0) AS avg_duration_ms,
  COUNT(*) FILTER (WHERE status = 'ERROR')::int AS error_count
	FROM spans
	GROUP BY service_name
	ORDER BY avg_duration_ms DESC;`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []types.ServiceSummary
	for rows.Next() {
		var s types.ServiceSummary
		if err := rows.Scan(&s.ServiceName, &s.SpanCount, &s.AvgDurationMs, &s.ErrorCount); err != nil {
			return nil, err
		}

		results = append(results, s)
	}
	return results, rows.Err()
}

func GetStatsByHour() ([]types.HourStats, error) {
	rows, err := DB.Query(context.Background(), `SELECT
  date_trunc('hour', start_time) AS hour,
  COUNT(*)::int AS error_count
	FROM spans
	WHERE status = 'ERROR'
	GROUP BY 1
	ORDER BY 1 ASC;`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var results []types.HourStats

	for rows.Next() {
		var s types.HourStats
		if err := rows.Scan(&s.Hour, &s.ErrorCount); err != nil {
			return nil, err
		}

		results = append(results, s)
	}

	return results, rows.Err()
}
