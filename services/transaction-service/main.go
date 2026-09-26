package main

import (
	"context"
	"log"
	"math/rand"
	"net"
	"time"

	pb "github.com/RaucousDave/tracing/proto"
	"github.com/RaucousDave/tracing/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type server struct {
	pb.UnimplementedTransactionServiceServer
}

func (s *server) ExecuteTransfer(ctx context.Context, req *pb.TransactionRequest) (res *pb.TransactionResponse, err error) {
	mySpanId := utils.GenerateId()

	startTime := time.Now()

	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("Failed to connect to notification service %v", err)
	}

	defer conn.Close()

	delay := time.Duration(rand.Intn(500)) * time.Millisecond

	time.Sleep(delay)

	span := utils.Span{
		SpanId:        mySpanId,
		TraceId:       req.TraceId,
		ParentSpanId:  req.ParentSpanId,
		ServiceName:   "transaction-service",
		OperationName: "ExecuteTransfer",
		StartTime:     startTime,
		EndTime:       time.Now(),
		DurationMs:    time.Since(startTime).Milliseconds(),
		Status:        utils.StatusOK,
	}

	utils.EmitSpan(span)
	client := pb.NewNotificationServiceClient(conn)

	notifReqForReceiver := &pb.NotificationRequest{
		UserId:       req.ToUserId,
		TraceId:      req.TraceId,
		ParentSpanId: mySpanId,
	}

	notifReqForSender := &pb.NotificationRequest{
		UserId:       req.FromUserId,
		TraceId:      req.TraceId,
		ParentSpanId: req.ParentSpanId,
	}

	notifRes, err := client.SendAlert(context.Background(), notifReqForReceiver)
	resp, err := client.SendAlert(context.Background(), notifReqForSender)

	if err != nil {
		log.Printf("Error calling send alert function %v ", err)
	}

	log.Printf("Notification service replied %v and %v", notifRes, resp)

	return &pb.TransactionResponse{
		TransferSuccessful: true,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", "50052")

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
