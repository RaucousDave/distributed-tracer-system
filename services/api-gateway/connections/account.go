package connections

import (
	"context"
	"errors"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/RaucousDave/tracing/proto"
	"github.com/RaucousDave/tracing/service/api-gateway/types"
	"github.com/gofiber/fiber/v3"
)

func AccountConnection(c fiber.Ctx, body types.TransferRequest, traceId string, spanId string) error {
	accountAddr := os.Getenv("ACCOUNT_ADDR")
	if accountAddr == "" {
		accountAddr = "localhost:50053"
	}
	accountConn, err := grpc.Dial(accountAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		if jerr := c.Status(500).JSON(fiber.Map{"error": "Could not connect to account service"}); jerr != nil {
			return jerr
		}
		return errors.New("account connection failed")
	}
	defer accountConn.Close()

	accountClient := pb.NewAccountServiceClient(accountConn)
	accountRes, err := accountClient.CheckBalance(context.Background(), &pb.AccountRequest{
		UserId:       body.From,
		TraceId:      traceId,
		ParentSpanId: spanId,
	})

	if err != nil || accountRes.AccountBalance < body.Amount {
		if jerr := c.Status(400).JSON(fiber.Map{"error": "Insufficient funds"}); jerr != nil {
			return jerr
		}
		return errors.New("insufficient funds")
	}

	return nil
}
