package handler

import (
	"context"
	"net/http"
	"strconv"
	"subscription-service/internal/domain"

	"github.com/gin-gonic/gin"
)

type SubscriptionsRepository interface {
	// Создание нового подписки в базе данных.
	CreateSubscription(ctx context.Context, subscription *domain.Subscription) error

	// Получение подписки по её ID из базы данных.
	GetSubscriptionByID(ctx context.Context, id int) (*domain.Subscription, error)

	// Обновление существующей подписки в базе данных.
	UpdateSubscription(ctx context.Context, subscription *domain.Subscription) error

	// Удаление подписки по её ID из базы данных.
	DeleteSubscription(ctx context.Context, id int) error

	// Получение всех подписок из базы данных.
	ListSubscriptions(ctx context.Context) ([]*domain.Subscription, error)

	// Получение всех подписок для конкретного пользователя из базы данных.
	TotalCost(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error)
}

type SubscriptionsHandler struct {
	repo SubscriptionsRepository
}

func NewSubscriptionsHandler(repo SubscriptionsRepository) *SubscriptionsHandler {
	return &SubscriptionsHandler{repo: repo}
}

// CreateSubscription godoc
// @Summary      Create a new subscription
// @Description  Adds a new subscription record for a user.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      domain.Subscription  true  "Subscription data"
// @Success      201           {object}  domain.Subscription
// @Failure      400           {object}  map[string]string
// @Router       /subscriptions [post]
func (h *SubscriptionsHandler) CreateSubscription(c *gin.Context) error {
	var subscription domain.Subscription
	if err := c.ShouldBindJSON(&subscription); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return err
	}

	err := h.repo.CreateSubscription(c.Request.Context(), &subscription)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}
	c.JSON(http.StatusCreated, subscription)
	return nil
}

// GetSubscriptionByID godoc
// @Summary      Get subscription by ID
// @Description  Returns a single subscription by its numeric ID.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Subscription ID"
// @Success      200  {object}  domain.Subscription
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /subscription/{id} [get]
func (h *SubscriptionsHandler) GetSubscriptionByID(c *gin.Context) error {
	id := c.Param("id")
	subscriptionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return err
	}

	subscription, err := h.repo.GetSubscriptionByID(c.Request.Context(), int(subscriptionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}

	c.JSON(http.StatusOK, subscription)
	return nil
}

// UpdateSubscription godoc
// @Summary      Update a subscription
// @Description  Updates an existing subscription by its ID.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id            path      int                   true  "Subscription ID"
// @Param        subscription  body      domain.Subscription  true  "Updated subscription data"
// @Success      200           {object}  domain.Subscription
// @Failure      400           {object}  map[string]string
// @Failure      404           {object}  map[string]string
// @Router       /subscription/{id} [put]
func (h *SubscriptionsHandler) UpdateSubscription(c *gin.Context) error {
	id := c.Param("id")
	subscriptionID, err := strconv.ParseInt(id, 10, 64)
	var subscription domain.Subscription

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return err
	}

	if err := c.ShouldBindJSON(&subscription); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return err
	}

	subscription.ID = int(subscriptionID)
	err = h.repo.UpdateSubscription(c.Request.Context(), &subscription)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}
	c.JSON(http.StatusOK, subscription)
	return nil
}

// DeleteSubscription godoc
// @Summary      Delete a subscription
// @Description  Deletes a subscription by its ID.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Subscription ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /subscription/{id} [delete]
func (h *SubscriptionsHandler) DeleteSubscription(c *gin.Context) error {
	id := c.Param("id")
	subscriptionID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return err
	}

	err = h.repo.DeleteSubscription(c.Request.Context(), int(subscriptionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}
	c.JSON(http.StatusOK, gin.H{"message": "Subscription deleted successfully"})
	return nil
}

// ListSubscriptions godoc
// @Summary      List all subscriptions
// @Description  Returns a list of all subscriptions.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Success      200  {array}   domain.Subscription
// @Failure      500  {object}  map[string]string
// @Router       /subscriptions [get]
func (h *SubscriptionsHandler) ListSubscriptions(c *gin.Context) error {
	subscriptions, err := h.repo.ListSubscriptions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}
	c.JSON(http.StatusOK, subscriptions)
	return nil
}

// GetTotalCost godoc
// @Summary      Get total cost of subscriptions
// @Description  Calculates the total cost of a user's subscriptions for a given period.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        user_id       query     string  true  "User ID (UUID)"
// @Param        start_date    query     string  true  "Start date (MM-YYYY)"
// @Param        end_date      query     string  true  "End date (MM-YYYY)"
// @Param        service_name  query     string  false "Filter by service name"
// @Success      200           {object}  map[string]int
// @Failure      400           {object}  map[string]string
// @Router       /subscriptions/total-cost [get]
func (h *SubscriptionsHandler) TotalCost(c *gin.Context) error {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	totalCost, err := h.repo.TotalCost(c.Request.Context(), userID, serviceName, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}
	c.JSON(http.StatusOK, gin.H{"total_cost": totalCost})
	return nil
}
