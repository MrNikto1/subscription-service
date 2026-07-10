package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateSubscription_NilError(t *testing.T) {
	repo := &SubscriptionsRepo{db: nil}
	err := repo.CreateSubscription(context.Background(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "subscription is nil")
}

func TestUpdateSubscription_NilError(t *testing.T) {
	repo := &SubscriptionsRepo{db: nil}
	err := repo.UpdateSubscription(context.Background(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "subscription is nil")
}
