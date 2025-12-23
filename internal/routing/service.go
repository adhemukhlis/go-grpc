package routing

import (
	"context"
	pb "go-grpc/gen/go/routing/v1"
)

type Service struct {
	pb.UnimplementedPolylineServiceServer
	L *Limiter
}

func (s *Service) Build(ctx context.Context, req *pb.BuildPolylineRequest) (*pb.BuildPolylineResponse, error) {
	s.L.Acquire()
	defer s.L.Release()
	polyline := "encoded_polyline_here"

	return &pb.BuildPolylineResponse{Polyline: polyline}, nil
}
