package handler

import (
	"log"

	"github.com/RaucousDave/tracing/query-api/database"
	"github.com/RaucousDave/tracing/query-api/types"
	"github.com/gofiber/fiber/v3"
)

func ListTracesHandler(c fiber.Ctx) error {
	var filter types.ListTracesFilter

	if err := c.Bind().Query(&filter); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid search parameter",
			"code":  "INVALID_REQUEST",
		})
	}

	traces, total, err := database.ListTraces(c.Context(), filter)
	if err != nil {
		log.Println("Error retrieving traces: ", err)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve traces",
			"code":  "QUERY_FAILED",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"traces": traces,
		"total":  total,
	})
}

func GetTraceByIdHandler(c fiber.Ctx) error {
	// Tree endpoint: GET /traces/:id -> full trace with nested spans.
	// Steps: 1) flat fetch, 2) 404 on empty, 3) nest via BuildSpanTree,
	// 4) derive summary (count/status/duration/root) from the same list.
	id := c.Params("id")

	spans, err := database.GetTraceById(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve span",
			"code":  "INTERNAL_SERVER_ERROR",
		})
	}
	// Empty slice means unknown trace_id, not a server error.
	if len(spans) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Trace not found",
			"code":  "NOT_FOUND",
		})
	}

	// Nest the flat list for the waterfall chart.
	tree := database.BuildSpanTree(spans)

	// Summary derived without a second query:
	// count = list length, status = ERROR if any span failed,
	// duration = latest end minus earliest start (spans are time-ordered),
	// root = service of the first root, or "unknown" for partial traces.
	status := types.StatusOk
	for _, s := range spans {
		if s.Status == types.StatusError {
			status = types.StatusError
			break
		}
	}
	rootService := "unknown"
	if len(tree) > 0 {
		rootService = tree[0].ServiceName
	}
	var totalDuration int64
	startedAt := spans[0].StartTime
	if len(spans) > 0 {
		latest := spans[0].EndTime
		earliest := spans[0].StartTime
		for _, s := range spans {
			if s.StartTime.Before(earliest) {
				earliest = s.StartTime
			}
			if s.EndTime.After(latest) {
				latest = s.EndTime
			}
		}
		startedAt = earliest
		totalDuration = latest.Sub(earliest).Milliseconds()
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"trace_id":       id,
		"root_service":   rootService,
		"total_duration": totalDuration,
		"span_count":     len(spans),
		"status":         status,
		"started_at":     startedAt,
		"spans":          tree,
	})
}

func GetTraceSpansHandler(c fiber.Ctx) error {
	// Flat endpoint: GET /traces/:id/spans -> plain array in time order.
	// Used for tables/debugging; the tree endpoint above is for waterfall.
	id := c.Params("id")

	spans, err := database.GetTraceById(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve spans",
			"code":  "INTERNAL_SERVER_ERROR",
		})
	}
	if len(spans) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Trace not found",
			"code":  "NOT_FOUND",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"trace_id": id,
		"spans":    spans,
	})
}

func GetSummaryHandler(c fiber.Ctx) error {
	summary, err := database.GetSummaryStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve summary",
			"code":  "INTERNAL_SERVER_ERROR",
		})
	}

	log.Println(summary)

	return c.Status(fiber.StatusOK).JSON(summary)
}

func GetServiceSummaryHandler(c fiber.Ctx) error {
	serviceSummary, err := database.GetStatsByServices()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve service summary",
			"code":  "INTERNAL_SERVER_ERROR",
		})
	}

	return c.Status(fiber.StatusOK).JSON(serviceSummary)
}

func GetHourStats(c fiber.Ctx) error {
	hourStats, err := database.GetStatsByHour()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve hourly stats",
			"code":  "INTERNAL_SERVER_ERROR",
		})
	}

	return c.Status(fiber.StatusOK).JSON(hourStats)
}
