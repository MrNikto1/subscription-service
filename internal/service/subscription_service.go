package service

import (
	"context"
	"subscription-service/internal/domain"
)

type SubscriptionsRepository interface {
	CreateSubscription(ctx context.Context, subscription *domain.Subscription) error
	GetSubscriptionByID(ctx context.Context, id int) (*domain.Subscription, error)
	UpdateSubscription(ctx context.Context, subscription *domain.Subscription) error
	DeleteSubscription(ctx context.Context, id int) error
	ListSubscriptions(ctx context.Context) ([]*domain.Subscription, error)
	TotalCost(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error)
}

type SubscriptionService struct {
	repo SubscriptionsRepository
}

func NewSubscriptionService(repo SubscriptionsRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) CreateSubscription(ctx context.Context, subscription *domain.Subscription) error {
	return s.repo.CreateSubscription(ctx, subscription)
}

func (s *SubscriptionService) GetSubscriptionByID(ctx context.Context, id int) (*domain.Subscription, error) {
	return s.repo.GetSubscriptionByID(ctx, id)
}

func (s *SubscriptionService) UpdateSubscription(ctx context.Context, subscription *domain.Subscription) error {
	return s.repo.UpdateSubscription(ctx, subscription)
}

func (s *SubscriptionService) DeleteSubscription(ctx context.Context, id int) error {
	return s.repo.DeleteSubscription(ctx, id)
}

func (s *SubscriptionService) ListSubscriptions(ctx context.Context) ([]*domain.Subscription, error) {
	return s.repo.ListSubscriptions(ctx)
}

func (s *SubscriptionService) TotalCost(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
	return s.repo.TotalCost(ctx, userID, serviceName, startDate, endDate)
}
