package grpcx

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	HeaderRequestID = "x-request-id"
	HeaderS2SToken  = "x-s2s-token"
)

func UnaryServerInterceptor(serviceName string, sharedToken string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()

		if sharedToken != "" {
			md, _ := metadata.FromIncomingContext(ctx)
			tok := first(md.Get(HeaderS2SToken))
			if tok != sharedToken {
				return nil, status.Error(codes.Unauthenticated, "invalid s2s token")
			}
		}

		resp, err := handler(ctx, req)

		code := status.Code(err)
		log.Printf("[%s] method=%s code=%s dur=%s err=%v",
			serviceName, info.FullMethod, code.String(), time.Since(start), err)

		return resp, err
	}
}

func UnaryClientInterceptor(serviceName string, sharedToken string) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		// inject metadata S2S
		md, _ := metadata.FromOutgoingContext(ctx)
		md = md.Copy()
		if sharedToken != "" {
			md.Set(HeaderS2SToken, sharedToken)
		}
		ctx = metadata.NewOutgoingContext(ctx, md)

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
