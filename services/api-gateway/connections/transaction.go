package connections

import (
	"context"
	"errors"
	"os"

	pb "github.com/RaucousDave/tracing/proto"
	"github.com/RaucousDave/tracing/service/api-gateway/types"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TransactionConnection(c fiber.Ctx, body types.TransferRequest, traceId string, spanId string) error {
	txAddr := os.Getenv("TRANSACTION_ADDR")
	if txAddr == "" {
		txAddr = "localhost:50052"
	}
	txConn, err := grpc.Dial(txAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		if jerr := c.Status(500).JSON(fiber.Map{"error": "Failed to connect to transaction service"}); jerr != nil {
			return jerr
		}
		return errors.New("transaction connection failed")
	}

	defer txConn.Close()

	txClient := pb.NewTransactionServiceClient(txConn)

	_, err = txClient.ExecuteTransfer(context.Background(), &pb.TransactionRequest{
		FromUserId:   body.From,
		ToUserId:     body.To,
		TraceId:      traceId,
		ParentSpanId: spanId,
		Amount:       body.Amount,
	})

	if err != nil {
		if jerr := c.Status(400).JSON(fiber.Map{"error": "Transfer failed"}); jerr != nil {
			return jerr
		}
		return errors.New("transfer failed")
	}

	return nil
}
