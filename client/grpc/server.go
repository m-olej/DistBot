package grpc

import (
	. "client/models"
	"client/pb"
	"client/utils"
	"context"

	"fmt"

	"google.golang.org/grpc"
)

var logs = utils.NewLogger("grpcServer")

type coordinatorServer struct {
	pb.UnimplementedCoordinatorServer // maintaining forward compatibility
}

func (s *coordinatorServer) SendTestPayload(ctx context.Context, req *pb.TestRequest) (*pb.TestResponse, error) {
	logs(Info, "Received 'Test' payload from node: %s (IP: %s)", req.NodeName, req.TailscaleIp)

	return &pb.TestResponse{
		Success:         true,
		Acknowledgement: "Payload received over secure tailnet",
	}, nil
}

func RunServer(ctx context.Context, tsClient *TailscaleClient, port string) error {
	grpcServer := grpc.NewServer()

	pb.RegisterCoordinatorServer(grpcServer, &coordinatorServer{})

	// Limit grpc server to listen only on the Tailscale interface
	listener, err := tsClient.Server.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		logs(Error, "Failed to create gRPC listener: %v", err)
		return err
	}

	logs(Info, "gRPC server is listening on port %s over the Tailscale network", port)

	go func() {
		<-ctx.Done()
		logs(Info, "Shutting down grpc server...")
		grpcServer.GracefulStop()
	}()

	return grpcServer.Serve(listener)
}
