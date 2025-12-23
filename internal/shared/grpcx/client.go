package grpcx

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type DialOptions struct {
	ServiceName string
	SharedToken string
	Timeout     time.Duration
}

func Dial(addr string, opt DialOptions) (*grpc.ClientConn, error) {
	to := opt.Timeout
	if to == 0 {
		to = 3 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), to)
	defer cancel()

	return grpc.DialContext(
		ctx,
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // local/dev
		grpc.WithUnaryInterceptor(UnaryClientInterceptor(opt.ServiceName, opt.SharedToken)),
		grpc.WithBlock(),
	)
}
