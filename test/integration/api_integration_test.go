package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"subscription-service/internal/domain"
)

func TestSubscriptionsAPI_CreateSubscription(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		router, db := newIntegrationRouter(t)
		defer db.Close()

		subscription := domain.Subscription{
			ID:          1,
			UserID:      "user-1",
			ServiceName: "Netflix",
			Price:       400,
			StartDate:   "01-2025",
			EndDate:     "12-2025",
		}

		payload, _ := json.Marshal(subscription)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/subscription", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusCreated, recorder.Code)

		var response domain.Subscription
		json.Unmarshal(recorder.Body.Bytes(), &response)
		require.Equal(t, subscription.ID, response.ID)
	})

	t.Run("invalid_json", func(t *testing.T) {
		router, db := newIntegrationRouter(t)
		defer db.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/v1/subscription", bytes.NewBuffer([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		require.Equal(t, http.StatusBadRequest, recorder.Code)
	})
}
