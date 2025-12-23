package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/sync/errgroup"

	"go-grpc/internal/shared/config"
	"go-grpc/internal/shared/grpcx"
	"go-grpc/internal/shared/httpx"

	"go-grpc/internal/payment"
	"go-grpc/internal/routing"

	paymentv1 "go-grpc/gen/go/payment/v1"
	routingv1 "go-grpc/gen/go/routing/v1"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load("compute-svc")

	gs, err := grpcx.NewServer(cfg.GRPCListen, cfg.ServiceName, cfg.SharedToken)
	if err != nil {
		log.Fatal(err)
	}

	paymentv1.RegisterPaymentServiceServer(gs.GRPC, &payment.Service{})

	routingSvc := &routing.Service{
		L: routing.NewLimiter(8),
	}
	routingv1.RegisterPolylineServiceServer(gs.GRPC, routingSvc)

	admin := httpx.NewAdminApp(cfg.ServiceName)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		log.Println("compute-svc gRPC listening", cfg.GRPCListen)
		return gs.GRPC.Serve(gs.Lis)
	})

	eg.Go(func() error {
		log.Println("compute-svc admin HTTP listening", cfg.HTTPListen)
		if err := admin.Listen(cfg.HTTPListen); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})

	<-ctx.Done()
	log.Println("compute-svc shutting down...")

	done := make(chan struct{})
	go func() {
		gs.GRPC.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		log.Println("gRPC graceful stop timeout; forcing stop")
		gs.GRPC.Stop()
	}

	_ = admin.Shutdown()

	_ = eg.Wait()
}
