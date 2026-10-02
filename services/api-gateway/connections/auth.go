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

func AuthConnection(c fiber.Ctx, body types.TransferRequest, traceId string, spanId string) error {
	authAddr := os.Getenv("AUTH_ADDR")
	if authAddr == "" {
		authAddr = "localhost:50054"
	}
	authConn, err := grpc.Dial(authAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		if jerr := c.Status(500).JSON(fiber.Map{"error": "Unable to connect to authentication service"}); jerr != nil {
			return jerr
		}
		return errors.New("auth connection failed")
	}

	defer authConn.Close()

	authClient := pb.NewAuthServiceClient(authConn)
	authRes, err := authClient.VerifyUser(context.Background(), &pb.AuthRequest{
		UserId:       body.From,
		TraceId:      traceId,
		ParentSpanId: spanId,
	})

	if err != nil || !authRes.Authenticated {
		if jerr := c.Status(401).JSON(fiber.Map{"error": "Authentication failed"}); jerr != nil {
			return jerr
		}
		return errors.New("authentication failed")
	}

	return nil
}
