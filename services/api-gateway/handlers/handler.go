package handler

import (
	"time"

	"github.com/RaucousDave/tracing/service/api-gateway/connections"
	"github.com/RaucousDave/tracing/service/api-gateway/types"
	"github.com/RaucousDave/tracing/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func HandleTransfer(c fiber.Ctx) error {
	var body types.TransferRequest

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	traceId := uuid.New().String()
	mySpanId := utils.GenerateId()
	startTime := time.Now()

	// Order is Auth -> Account -> Transaction (per system-design-plan.md).
	// Auth first: no point checking the balance of an unauthenticated
	// user, and it keeps failed-auth traces free of a pointless
	// account span (fail fast, trace stays clean).
	if err := connections.AuthConnection(c, body, traceId, mySpanId); err != nil {
		return nil
	}
	if err := connections.AccountConnection(c, body, traceId, mySpanId); err != nil {
		return nil
	}
	if err := connections.TransactionConnection(c, body, traceId, mySpanId); err != nil {
		return nil
	}

	span := utils.Span{
		SpanId:        mySpanId,
		TraceId:       traceId,
		ParentSpanId:  nil,
		ServiceName:   "api-gateway",
		OperationName: "POST /transfer",
		StartTime:     startTime,
		EndTime:       time.Now(),
		DurationMs:    time.Since(startTime).Milliseconds(),
		Status:        utils.StatusOK,
		HttpMethod:    "POST",
		HttpStatus:    200,
	}
	utils.EmitSpan(span)

	return c.JSON(fiber.Map{
		"trace_id": traceId,
		"message":  "Transfer successful",
		"amount":   body.Amount,
	})
}
