package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"subscription-service/internal/handler"
)

func handle(h func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h(c); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
	}
}

func SetupRouter(h *handler.SubscriptionsHandler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/subscription", handle(h.CreateSubscription))
		api.GET("/subscription/:id", handle(h.GetSubscriptionByID))
		api.PUT("/subscription/:id", handle(h.UpdateSubscription))
		api.DELETE("/subscription/:id", handle(h.DeleteSubscription))
		api.GET("/subscriptions", handle(h.ListSubscriptions))
		api.GET("/subscriptions/total-cost", handle(h.TotalCost))
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	return r
}
