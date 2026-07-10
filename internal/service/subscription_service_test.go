package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"subscription-service/internal/domain"
)

type mockRepo struct {
	createFunc func(ctx context.Context, sub *domain.Subscription) error
	getByIDFunc func(ctx context.Context, id int) (*domain.Subscription, error)
	updateFunc func(ctx context.Context, sub *domain.Subscription) error
	deleteFunc func(ctx context.Context, id int) error
	listFunc func(ctx context.Context) ([]*domain.Subscription, error)
	totalCostFunc func(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error)
}

func (m *mockRepo) GetSubscriptionByID(ctx context.Context, id int) (*domain.Subscription, error) {
	return m.getByIDFunc(ctx, id)
}

func (m *mockRepo) CreateSubscription(ctx context.Context, sub *domain.Subscription) error {
	return m.createFunc(ctx, sub)
}

func (m *mockRepo) UpdateSubscription(ctx context.Context, sub *domain.Subscription) error {
	return m.updateFunc(ctx, sub)
}

func (m *mockRepo) DeleteSubscription(ctx context.Context, id int) error {
	return m.deleteFunc(ctx, id)
}

func (m *mockRepo) ListSubscriptions(ctx context.Context) ([]*domain.Subscription, error) {
	return m.listFunc(ctx)
}

func (m *mockRepo) TotalCost(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
	return m.totalCostFunc(ctx, userID, serviceName, startDate, endDate)
}

func TestCreateSubscription(t *testing.T) {
	repo := &mockRepo{
		createFunc: func(ctx context.Context, sub *domain.Subscription) error {
			return nil
		},
	}
	svc := NewSubscriptionService(repo)
	err := svc.CreateSubscription(context.Background(), &domain.Subscription{UserID: "user-1"})
	assert.NoError(t, err)
}

func TestCreateSubscription_Error(t *testing.T) {
	repo := &mockRepo{
		createFunc: func(ctx context.Context, sub *domain.Subscription) error {
			return errors.New("db error")
		},
	}
	svc := NewSubscriptionService(repo)
	err := svc.CreateSubscription(context.Background(), &domain.Subscription{UserID: "user-1"})
	assert.Error(t, err)
	assert.Equal(t, "db error", err.Error())
}

func TestGetSubscriptionByID(t *testing.T) {
	repo := &mockRepo{
		getByIDFunc: func(ctx context.Context, id int) (*domain.Subscription, error) {
			return &domain.Subscription{ID: id, UserID: "user-1"}, nil
		},
	}
	svc := NewSubscriptionService(repo)
	sub, err := svc.GetSubscriptionByID(context.Background(), 1)
	assert.NoError(t, err)
	assert.Equal(t, 1, sub.ID)
	assert.Equal(t, "user-1", sub.UserID)
}

func TestUpdateSubscription(t *testing.T) {
	repo := &mockRepo{
		updateFunc: func(ctx context.Context, sub *domain.Subscription) error {
			return nil
		},
	}
	svc := NewSubscriptionService(repo)
	err := svc.UpdateSubscription(context.Background(), &domain.Subscription{ID: 1})
	assert.NoError(t, err)
}

func TestDeleteSubscription(t *testing.T) {
	repo := &mockRepo{
		deleteFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}
	svc := NewSubscriptionService(repo)
	err := svc.DeleteSubscription(context.Background(), 1)
	assert.NoError(t, err)
}

func TestListSubscriptions(t *testing.T) {
	repo := &mockRepo{
		listFunc: func(ctx context.Context) ([]*domain.Subscription, error) {
			return []*domain.Subscription{{ID: 1}, {ID: 2}}, nil
		},
	}
	svc := NewSubscriptionService(repo)
	subs, err := svc.ListSubscriptions(context.Background())
	assert.NoError(t, err)
	assert.Len(t, subs, 2)
}

func TestTotalCost(t *testing.T) {
	repo := &mockRepo{
		totalCostFunc: func(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
			return 1498, nil
		},
	}
	svc := NewSubscriptionService(repo)
	total, err := svc.TotalCost(context.Background(), "user-1", "", "01-2025", "12-2025")
	assert.NoError(t, err)
	assert.Equal(t, 1498, total)
}

func TestTotalCost_EmptyResult(t *testing.T) {
	repo := &mockRepo{
		totalCostFunc: func(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
			return 0, nil
		},
	}
	svc := NewSubscriptionService(repo)
	total, err := svc.TotalCost(context.Background(), "nonexistent", "", "01-2025", "12-2025")
	assert.NoError(t, err)
	assert.Equal(t, 0, total)
}
