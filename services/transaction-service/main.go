package main

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"net"
	"os"
	"time"

	pb "github.com/RaucousDave/tracing/proto"
	"github.com/RaucousDave/tracing/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type server struct {
	// Embed the matching service: the wrong Unimplemented* still
	// compiles (extra methods are just unused) but hides mismatches.
	pb.UnimplementedTransactionServiceServer
	// NOTE: no client field here on purpose. A previous version kept a
	// `notif` client on the struct but never initialised it, so the
	// first SendAlert panicked on a nil interface. The client is built
	// per-request from the live conn below instead.
}

// simulateError injects a small transfer failure rate so ERROR
// traces are not auth-only. Runs before any downstream call.
func simulateError() error {
	if rand.Intn(100) < 5 {
		return errors.New("transfer execution failed")
	}
	return nil
}

func (s *server) ExecuteTransfer(ctx context.Context, req *pb.TransactionRequest) (res *pb.TransactionResponse, err error) {
	mySpanId := utils.GenerateId()
	startTime := time.Now()

	// Span defaults to OK; flipped to ERROR below if notifying fails.
	// errorMessage carries the cause so the dashboard can show WHY.
	status := utils.StatusOK
	errorMessage := ""

	notifAddr := os.Getenv("NOTIFICATION_ADDR")
	if notifAddr == "" {
		notifAddr = "localhost:50051"
	}

	var parentId *string
	if req.ParentSpanId != "" {
		parentId = &req.ParentSpanId
	}
	// Injected failure so transaction ERRORs appear on their own,
	// not only when notification fails. Keeps the demo interesting
	// without overwhelming the happy path.
	if err := simulateError(); err != nil {
		utils.EmitSpan(utils.Span{
			SpanId:        mySpanId,
			TraceId:       req.TraceId,
			ParentSpanId:  parentId,
			ServiceName:   "transaction-service",
			OperationName: "ExecuteTransfer",
			StartTime:     startTime,
			EndTime:       time.Now(),
			DurationMs:    time.Since(startTime).Milliseconds(),
			Status:        utils.StatusError,
			ErrorMessage:  err.Error(),
		})
		return nil, err
	}
	conn, err := grpc.Dial(notifAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		// Never log.Fatalf here: one unreachable downstream must not
		// kill this whole gRPC server process. Emit an ERROR span so
		// the trace still shows up, then return the error so the
		// gateway can answer 400/500 with the trace_id.
		utils.EmitSpan(utils.Span{
			SpanId:        mySpanId,
			TraceId:       req.TraceId,
			ParentSpanId:  parentId,
			ServiceName:   "transaction-service",
			OperationName: "ExecuteTransfer",
			StartTime:     startTime,
			EndTime:       time.Now(),
			DurationMs:    time.Since(startTime).Milliseconds(),
			Status:        utils.StatusError,
			ErrorMessage:  err.Error(),
		})
		return nil, err
	}
	defer conn.Close()

	// Build the client from the live connection (see struct note above).
	notifClient := pb.NewNotificationServiceClient(conn)

	// Artificial latency: this is the demo's designated slow service.
	// Ctx-aware so cancelled requests don't sleep pointlessly.
	select {
	case <-time.After(time.Duration(rand.Intn(500)) * time.Millisecond):
	case <-ctx.Done():
		// Cancelled: emit ERROR so the trace shows the abort
		// instead of going silent with a partial unknown trace.
		ctxErr := ctx.Err()
		msg := "transfer cancelled"
		if ctxErr != nil {
			msg = ctxErr.Error()
		}
		utils.EmitSpan(utils.Span{
			SpanId:        mySpanId,
			TraceId:       req.TraceId,
			ParentSpanId:  parentId,
			ServiceName:   "transaction-service",
			OperationName: "ExecuteTransfer",
			StartTime:     startTime,
			EndTime:       time.Now(),
			DurationMs:    time.Since(startTime).Milliseconds(),
			Status:        utils.StatusError,
			ErrorMessage:  msg,
		})
		if ctxErr != nil {
			return nil, ctxErr
		}
		return nil, errors.New(msg)
	}

	// Notify both parties. Each child is parented to THIS span
	// (mySpanId), keeping the trace tree intact. A per-target failure
	// marks the span ERROR but doesn't abort the loop: the money moved,
	// only the notification failed.
	targets := []string{req.ToUserId, req.FromUserId}
	for _, userId := range targets {
		_, err := notifClient.SendAlert(ctx, &pb.NotificationRequest{
			UserId:       userId,
			TraceId:      req.TraceId,
			ParentSpanId: mySpanId,
		})
		if err != nil {
			log.Printf("Failed to send notification to %v %v", userId, err)
			status = utils.StatusError
			errorMessage = err.Error()
		}
	}

	// ParentSpanId must be the UPSTREAM span (req.ParentSpanId, i.e. the
	// gateway). Self-parenting (mySpanId) creates a cycle the waterfall
	// renderer cannot draw. Status must always be set: '' violates the
	// DB CHECK(status IN (...)) and the span would be rejected.
	utils.EmitSpan(utils.Span{
		SpanId:        mySpanId,
		TraceId:       req.TraceId,
		ParentSpanId:  parentId,
		ServiceName:   "transaction-service",
		OperationName: "ExecuteTransfer",
		StartTime:     startTime,
		EndTime:       time.Now(),
		DurationMs:    time.Since(startTime).Milliseconds(),
		Status:        status,
		ErrorMessage:  errorMessage,
	})
	return &pb.TransactionResponse{
		TransferSuccessful: true,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50052")

	if err != nil {
		log.Fatalf("Failed to listen %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTransactionServiceServer(grpcServer, &server{})

	log.Println("Transaction service running on Port:50052")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Error, failed to serve %v", err)
	}
}
