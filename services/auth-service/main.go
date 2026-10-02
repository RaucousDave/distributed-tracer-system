package main

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"net"
	"time"

	"google.golang.org/grpc"

	pb "github.com/RaucousDave/tracing/proto"
	"github.com/RaucousDave/tracing/utils"
)

type server struct {
	pb.UnimplementedAuthServiceServer
}

func simulateError() error {
	randErr := rand.Intn(100)

	if randErr < 10 {
		return errors.New("User verification failed")
	}
	return nil
}

func (s *server) VerifyUser(ctx context.Context, req *pb.AuthRequest) (res *pb.AuthResponse, err error) {
	startTime := time.Now()
	mySpanId := utils.GenerateId()

	var parentId *string
	if req.ParentSpanId != "" {
		parentId = &req.ParentSpanId
	}

	status := utils.StatusOK
	span := utils.Span{
		SpanId:        mySpanId,
		TraceId:       req.TraceId,
		ParentSpanId:  parentId,
		ServiceName:   "auth-service",
		OperationName: "VerifyUser",
		StartTime:     startTime,
		EndTime:       time.Now(),
		Status:        status,
		DurationMs:    time.Since(startTime).Milliseconds(),
	}
	if err := simulateError(); err != nil {
		span.Status = utils.StatusError
		span.ErrorMessage = err.Error()
		span.EndTime = time.Now()
		span.DurationMs = time.Since(startTime).Milliseconds()
		utils.EmitSpan(span)
		return nil, err
	}

	span.EndTime = time.Now()
	span.DurationMs = time.Since(startTime).Milliseconds()

	utils.EmitSpan(span)

	return &pb.AuthResponse{
		Authenticated: true,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatalf("Failed to listen %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, &server{})
	log.Println("Auth service running on port: 50054")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Error, failed to serve %v", err)
	}
}
