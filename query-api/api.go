package main

import (
	"github.com/RaucousDave/tracing/query-api/handler"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app *fiber.App) {
	api := app.Group("api/v1")
	api.Get("/traces", handler.ListTracesHandler)
	// Tree for waterfall (nested children).
	api.Get("/traces/:id", handler.GetTraceByIdHandler)
	// Flat list in time order (table/debug).
	api.Get("/traces/:id/spans", handler.GetTraceSpansHandler)
	// Get summary of traces
	api.Get("/stats/summary", handler.GetSummaryHandler)
	// Get summary of stats by service name
	api.Get("/stats/service", handler.GetServiceSummaryHandler)
	// Get errors grouped by the hour
	api.Get("/stats/errors", handler.GetHourStats)
}
