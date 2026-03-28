package grpc

import (
	. "client/models"
	"client/pb"
	"client/utils"
	"context"

	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var logc = utils.NewLogger("grpcClient")

func NewClient(tsClient *TailscaleClient, targetNode string) (pb.CoordinatorClient, *grpc.ClientConn, error) {
	dialer := func(ctx context.Context, addr string) (net.Conn, error) {
		return tsClient.Server.Dial(ctx, "tcp", addr)
	}

	retryPolicy := `{
		"methodConfig": [{
			"name": [{"service": "worker.Coordinator"}],
			"retryPolicy": {
				"MaxAttempts": 5,
				"InitialBackoff": "1s",
				"MaxBackoff": "10s",
				"BackoffMultiplier": 2.0,
				"RetryableStatusCodes": ["UNAVAILABLE", "DEADLINE_EXCEEDED"]
			}
		}]
	}`

	conn, err := grpc.NewClient(
		targetNode,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(dialer),
		grpc.WithDefaultServiceConfig(retryPolicy),
	)
	if err != nil {
		logc(Error, "Error during grpc client creation: %s", err)
		return nil, nil, fmt.Errorf("failed to create grpc client: %w", err)
	}

	return pb.NewCoordinatorClient(conn), conn, nil
}
