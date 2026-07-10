package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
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

func (m *mockRepo) CreateSubscription(ctx context.Context, sub *domain.Subscription) error {
	return m.createFunc(ctx, sub)
}

func (m *mockRepo) GetSubscriptionByID(ctx context.Context, id int) (*domain.Subscription, error) {
	return m.getByIDFunc(ctx, id)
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

func setupTest(method, target string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req
	return c, w
}

func TestCreateSubscription_Success(t *testing.T) {
	repo := &mockRepo{
		createFunc: func(ctx context.Context, sub *domain.Subscription) error {
			return nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	body, _ := json.Marshal(domain.Subscription{
		ID: 1, UserID: "user-1", ServiceName: "Netflix", Price: 799,
		StartDate: "01-2025", EndDate: "12-2025",
	})
	c, w := setupTest(http.MethodPost, "/", body)

	err := h.CreateSubscription(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateSubscription_DBError(t *testing.T) {
	repo := &mockRepo{
		createFunc: func(ctx context.Context, sub *domain.Subscription) error {
			return errors.New("db error")
		},
	}
	h := NewSubscriptionsHandler(repo)

	body, _ := json.Marshal(domain.Subscription{ID: 1, UserID: "user-1"})
	c, w := setupTest(http.MethodPost, "/", body)

	err := h.CreateSubscription(c)
	assert.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCreateSubscription_InvalidJSON(t *testing.T) {
	repo := &mockRepo{}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodPost, "/", []byte("invalid json"))

	err := h.CreateSubscription(c)
	assert.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetSubscriptionByID_Success(t *testing.T) {
	repo := &mockRepo{
		getByIDFunc: func(ctx context.Context, id int) (*domain.Subscription, error) {
			return &domain.Subscription{ID: id, UserID: "user-1"}, nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodGet, "/1", nil)
	c.Params = []gin.Param{{Key: "id", Value: "1"}}

	err := h.GetSubscriptionByID(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetSubscriptionByID_NotFound(t *testing.T) {
	repo := &mockRepo{
		getByIDFunc: func(ctx context.Context, id int) (*domain.Subscription, error) {
			return nil, errors.New("subscription not found")
		},
	}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodGet, "/1", nil)
	c.Params = []gin.Param{{Key: "id", Value: "1"}}

	err := h.GetSubscriptionByID(c)
	assert.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestUpdateSubscription_Success(t *testing.T) {
	repo := &mockRepo{
		updateFunc: func(ctx context.Context, sub *domain.Subscription) error {
			return nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	body, _ := json.Marshal(domain.Subscription{
		ID: 1, UserID: "user-1", ServiceName: "Netflix", Price: 999,
	})
	c, w := setupTest(http.MethodPut, "/1", body)
	c.Params = []gin.Param{{Key: "id", Value: "1"}}

	err := h.UpdateSubscription(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDeleteSubscription_Success(t *testing.T) {
	repo := &mockRepo{
		deleteFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodDelete, "/1", nil)
	c.Params = []gin.Param{{Key: "id", Value: "1"}}

	err := h.DeleteSubscription(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestListSubscriptions_Success(t *testing.T) {
	repo := &mockRepo{
		listFunc: func(ctx context.Context) ([]*domain.Subscription, error) {
			return []*domain.Subscription{
				{ID: 1, UserID: "user-1"},
				{ID: 2, UserID: "user-1"},
			}, nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodGet, "/", nil)

	err := h.ListSubscriptions(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTotalCost_Success(t *testing.T) {
	repo := &mockRepo{
		totalCostFunc: func(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
			return 1498, nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodGet, "/total-cost?user_id=user-1&start_date=01-2025&end_date=12-2025", nil)

	err := h.TotalCost(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "1498")
}

func TestTotalCost_EmptyResult(t *testing.T) {
	repo := &mockRepo{
		totalCostFunc: func(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
			return 0, nil
		},
	}
	h := NewSubscriptionsHandler(repo)

	c, w := setupTest(http.MethodGet, "/total-cost?user_id=nonexistent&start_date=01-2025&end_date=12-2025", nil)

	err := h.TotalCost(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "0")
}
