package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	_ "github.com/lib/pq"
	
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"
	"subscription-service/internal/routes"
	"subscription-service/internal/service"
)

func openIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("INTEGRATION_DATABASE_DSN")
	if dsn == "" {
		dsn = os.Getenv("TEST_DATABASE_DSN")
	}
	if dsn == "" {
		t.Skip("set INTEGRATION_DATABASE_DSN or TEST_DATABASE_DSN to run integration tests")
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	require.NoError(t, db.PingContext(ctx))
	require.NoError(t, createTestSchema(ctx, db))

	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	return db
}

func createTestSchema(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TEMP TABLE subscriptions (
			id INT PRIMARY KEY,
			user_id INT NOT NULL,
			service_name TEXT NOT NULL,
			price INT NOT NULL,
			start_date TEXT NOT NULL,
			end_date TEXT NOT NULL
		)
	`)
	return err
}

func newIntegrationRouter(t *testing.T) (*gin.Engine, *sql.DB) {
	t.Helper()

	db := openIntegrationDB(t)
	repo := repository.NewSubscriptionsRepo(db)
	subscriptionService := service.NewSubscriptionService(repo)
	subscriptionHandler := handler.NewSubscriptionsHandler(subscriptionService)

	gin.SetMode(gin.TestMode)
	return routes.SetupRouter(subscriptionHandler), db
}

func performJSONRequest(t *testing.T, router http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()

	requestBody := bytes.NewReader(nil)
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		requestBody = bytes.NewReader(payload)
	}

	request := httptest.NewRequest(method, target, requestBody)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}
