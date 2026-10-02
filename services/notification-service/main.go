package main

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"net"
	"time"

	pb "github.com/RaucousDave/tracing/proto"
	"github.com/RaucousDave/tracing/utils"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedNotificationServiceServer
}

// simulateError gives SendAlert a small failure rate so the
// transaction notify path can actually exercise its ERROR branch.
// Without this, transaction ERROR spans almost never occur.
func simulateError() error {
	if rand.Intn(100) < 5 {
		return errors.New("notification delivery failed")
	}
	return nil
}

func (s *server) SendAlert(ctx context.Context, req *pb.NotificationRequest) (res *pb.NotificationResponse, error error) {
	startTime := time.Now()

	delay := time.Duration(rand.Intn(100)) * time.Millisecond
	time.Sleep(delay)

	mySpanId := utils.GenerateId()

	var parentId *string

	if req.ParentSpanId != "" {
		parentId = &req.ParentSpanId
	}

	// Failure path: ERROR span first so the trace shows why,
	// then the error so transaction marks its own span ERROR.
	if err := simulateError(); err != nil {
		utils.EmitSpan(utils.Span{
			SpanId:        mySpanId,
			TraceId:       req.TraceId,
			ParentSpanId:  parentId,
			ServiceName:   "notification-service",
			OperationName: "SendAlert",
			StartTime:     startTime,
			EndTime:       time.Now(),
			DurationMs:    time.Since(startTime).Milliseconds(),
			Status:        utils.StatusError,
			ErrorMessage:  err.Error(),
		})
		return nil, err
	}

	span := utils.Span{
		SpanId:        mySpanId,
		TraceId:       req.TraceId,
		ParentSpanId:  parentId,
		ServiceName:   "notification-service",
		OperationName: "SendAlert",
		StartTime:     startTime,
		EndTime:       time.Now(),
		DurationMs:    time.Since(startTime).Milliseconds(),
		Status:        utils.StatusOK,
	}

	utils.EmitSpan(span)

	return &pb.NotificationResponse{
		NotificationMessage: "Alert sent succesfully to user" + req.UserId,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterNotificationServiceServer(grpcServer, &server{})

	log.Println("Notification Service running on Port :50051")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Error failed to serve %v", err)
	}
}
