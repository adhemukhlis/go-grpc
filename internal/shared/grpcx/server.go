package grpcx

import (
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Server struct {
	GRPC   *grpc.Server
	Health *health.Server
	Lis    net.Listener
}

func NewServer(listenAddr, serviceName, sharedToken string) (*Server, error) {
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, err
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(UnaryServerInterceptor(serviceName, sharedToken)),
	)

	hs := health.NewServer()
	healthpb.RegisterHealthServer(s, hs)
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	return &Server{GRPC: s, Health: hs, Lis: lis}, nil
}
