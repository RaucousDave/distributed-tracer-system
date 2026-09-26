package main

import (
	"context"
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

func (s *server) CheckBalance(ctx context.Context, req *pb.AccountRequest) (res *pb.AccountResponse, err error) {
	mySpanId := utils.GenerateId()

	startTime := time.Now()

	delay := time.Duration(rand.Intn(80)) * time.Millisecond
	time.Sleep(delay)

	span := utils.Span{
		SpanId:        mySpanId,
		TraceId:       req.TraceId,
		ParentSpanId:  req.ParentSpanId,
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
	listener, err := net.Listen("tcp", "50053")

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
