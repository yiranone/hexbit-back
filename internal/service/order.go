package service

import (
	"context"
	"fmt"
	"strings"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/store"
)

func (s *Service) CreateOrder(ctx context.Context, userID uint64, input CreateInstancesInput, idempotencyKey string) (domain.Order, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.OfferingID = strings.TrimSpace(input.OfferingID)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if input.Name == "" || len([]rune(input.Name)) > 100 || input.OfferingID == "" ||
		(input.BillingMode != "hourly" && input.BillingMode != "monthly") || input.Quantity == 0 || input.Quantity > 10 ||
		idempotencyKey == "" || len(idempotencyKey) > 100 {
		return domain.Order{}, domain.ErrInvalidInput
	}
	if input.Duration == 0 {
		input.Duration = 1
	}
	if input.BillingMode == "monthly" && input.Duration > 120 || input.BillingMode == "hourly" && input.Duration > 8760 {
		return domain.Order{}, domain.ErrInvalidInput
	}
	if strings.TrimSpace(input.Image) == "" {
		input.Image = "Ubuntu 24.04 LTS"
	}
	if strings.TrimSpace(input.VPC) == "" {
		input.VPC = "default"
	}
	input.ResourceGroup = strings.TrimSpace(input.ResourceGroup)
	if input.ResourceGroup == "" {
		input.ResourceGroup = "default"
	}
	return s.store.CreateOrder(ctx, store.OrderDraft{
		UserID: userID, PublicID: randomID("ord"), OfferingCode: input.OfferingID, ResourceName: input.Name,
		BillingMode: input.BillingMode, Duration: input.Duration, Quantity: input.Quantity, Image: input.Image,
		VPC: input.VPC, PrivateIP: input.PrivateIP, AutoRenew: input.AutoRenew,
		ResourceGroup: input.ResourceGroup, IdempotencyKey: idempotencyKey,
	})
}

type PaidOrder struct {
	Order     domain.Order      `json:"order"`
	Instances []domain.Instance `json:"instances"`
}

func (s *Service) PayOrder(ctx context.Context, userID uint64, publicID, idempotencyKey string) (PaidOrder, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if strings.TrimSpace(publicID) == "" || idempotencyKey == "" || len(idempotencyKey) > 100 {
		return PaidOrder{}, domain.ErrInvalidInput
	}
	payment, err := s.store.OrderForPayment(ctx, userID, publicID)
	if err != nil {
		return PaidOrder{}, err
	}
	names := make([]string, payment.Quantity)
	ids := make([]string, payment.Quantity)
	for i := range names {
		names[i] = payment.ResourceName
		if payment.Quantity > 1 {
			names[i] = fmt.Sprintf("%s-%02d", payment.ResourceName, i+1)
		}
		ids[i] = randomID("ins")
	}
	purchase := store.Purchase{
		UserID: userID, OrderID: payment.OrderID, OfferingCode: payment.OfferingCode, Names: names, PublicIDs: ids,
		BillingMode: payment.BillingMode, Duration: payment.Duration, Image: payment.Image, VPC: payment.VPC,
		PrivateIP: payment.PrivateIP, AutoRenew: payment.AutoRenew, ResourceGroup: payment.ResourceGroup,
		TransactionID: randomID("txn"), IdempotencyKey: idempotencyKey,
	}
	instances, err := s.purchaseWithProvider(ctx, purchase, CreateInstancesInput{
		OfferingID: payment.OfferingCode, Name: payment.ResourceName, BillingMode: payment.BillingMode,
		Duration: payment.Duration, Quantity: payment.Quantity, Image: payment.Image, VPC: payment.VPC,
		PrivateIP: payment.PrivateIP, AutoRenew: payment.AutoRenew, ResourceGroup: payment.ResourceGroup,
	})
	if err != nil {
		return PaidOrder{}, err
	}
	order, err := s.store.Order(ctx, userID, publicID)
	return PaidOrder{Order: order, Instances: instances}, err
}

func (s *Service) Orders(ctx context.Context, userID uint64, status, query string) ([]domain.Order, error) {
	valid := map[string]bool{"": true, "pending_payment": true, "processing": true, "successful": true, "payment_failed": true, "creation_failed": true, "cancelled": true}
	if !valid[status] {
		return nil, domain.ErrInvalidInput
	}
	return s.store.Orders(ctx, userID, status, strings.TrimSpace(query))
}

func (s *Service) Order(ctx context.Context, userID uint64, publicID string) (domain.Order, error) {
	return s.store.Order(ctx, userID, strings.TrimSpace(publicID))
}
