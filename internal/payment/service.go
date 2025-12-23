package payment

import (
	"context"
	"fmt"
	pb "go-grpc/gen/go/payment/v1"
	"time"
)

type Service struct {
	pb.UnimplementedPaymentServiceServer
}

func (s *Service) Charge(ctx context.Context, req *pb.ChargeRequest) (*pb.ChargeResponse, error) {
	now := time.Now()
	total := float64(req.GetQuantity()) * req.GetUnitPrice()
	invoiceID := fmt.Sprintf("INV-%s", now.Format("06-01-02"))

	return &pb.ChargeResponse{
		Id:        invoiceID,
		Status:    "SUCCESS",
		Quantity:  req.GetQuantity(),
		UnitPrice: req.GetUnitPrice(),
		Total:     total,
		Timestamp: now.Unix(),
	}, nil
}
