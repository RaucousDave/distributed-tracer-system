package main

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"net"
	"time"

	"github.com/RaucousDave/tracing/utils"
	"google.golang.org/grpc"

	pb "github.com/RaucousDave/tracing/proto"
)

type server struct {
	pb.UnimplementedAccountServiceServer
}

// simulateError injects a small random failure rate so the dashboard
// has non-auth ERROR traces to show. Keep it lower than auth (5%)
// so auth remains the dominant failure source.
func simulateError() error {
	if rand.Intn(100) < 5 {
		return errors.New("account lookup failed")
	}
	return nil
}

func (s *server) CheckBalance(ctx context.Context, req *pb.AccountRequest) (res *pb.AccountResponse, err error) {
	mySpanId := utils.GenerateId()

	startTime := time.Now()

	delay := time.Duration(rand.Intn(80)) * time.Millisecond
	time.Sleep(delay)

	var parentId *string

	if req.ParentSpanId != "" {
		parentId = &req.ParentSpanId
	}
	// Failure path: emit an ERROR span so the trace still shows up,
	// then return the error so the gateway maps it to 400.
	if err := simulateError(); err != nil {
		utils.EmitSpan(utils.Span{
			SpanId:        mySpanId,
			TraceId:       req.TraceId,
			ParentSpanId:  parentId,
			ServiceName:   "account-service",
			OperationName: "CheckBalance",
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
		ServiceName:   "account-service",
		OperationName: "CheckBalance",
		StartTime:     startTime,
		EndTime:       time.Now(),
		DurationMs:    time.Since(startTime).Milliseconds(),
		Status:        utils.StatusOK,
	}

	utils.EmitSpan(span)

	return &pb.AccountResponse{
		AccountBalance: 10000,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50053")

	if err != nil {
		log.Fatalf("Failed to listen %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAccountServiceServer(grpcServer, &server{})

	log.Println("Account service running on port: 50053")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Error, failed to serve %v", err)
	}
}
