package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"subscription-service/internal/repository"
)

func TestSubscriptionsRepository_TotalCost(t *testing.T) {
	db := openIntegrationDB(t)
	repo := repository.NewSubscriptionsRepo(db)
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
		INSERT INTO subscriptions (id, user_id, service_name, price, start_date, end_date)
		VALUES
			(201, '700', 'Netflix', 799, '01-2025', '12-2025'),
			(202, '700', 'Yandex Plus', 399, '02-2025', '10-2025'),
			(203, '700', 'Netflix', 299, '03-2025', '08-2025'),
			(204, '701', 'Netflix', 999, '01-2025', '12-2025')
	`)
	require.NoError(t, err)

	total, err := repo.TotalCost(ctx, "700", "", "01-2025", "12-2025")
	require.NoError(t, err)
	assert.Equal(t, 1497, total)

	netflixTotal, err := repo.TotalCost(ctx, "700", "Netflix", "01-2025", "12-2025")
	require.NoError(t, err)
	assert.Equal(t, 1098, netflixTotal)

	missingTotal, err := repo.TotalCost(ctx, "700", "Unknown", "01-2025", "12-2025")
	require.NoError(t, err)
	assert.Equal(t, 0, missingTotal)
}
