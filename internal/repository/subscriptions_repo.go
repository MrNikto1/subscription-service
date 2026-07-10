package repository

import (
	"context"
	"database/sql"
	"errors"
	"subscription-service/internal/domain"
)

type SubscriptionsRepo struct {
	db *sql.DB
}

func NewSubscriptionsRepo(db *sql.DB) *SubscriptionsRepo {
	return &SubscriptionsRepo{db: db}
}

func (r *SubscriptionsRepo) CreateSubscription(ctx context.Context, subscription *domain.Subscription) error {
	if subscription == nil {
		return errors.New("subscription is nil")
	}

	query := `
		INSERT INTO subscriptions (id, user_id, service_name, price, start_date, end_date) 
		VALUES ($1, $2, $3, $4, $5, $6)
		`
	_, err := r.db.ExecContext(ctx, query, subscription.ID, subscription.UserID, subscription.ServiceName, subscription.Price, subscription.StartDate, subscription.EndDate)
	return err
}

func (r *SubscriptionsRepo) GetSubscriptionByID(ctx context.Context, id int) (*domain.Subscription, error) {
	query := `
		SELECT id, user_id, service_name, price, start_date, end_date 
		FROM subscriptions WHERE id = $1
		`
	row := r.db.QueryRowContext(ctx, query, id)

	var subscription domain.Subscription
	err := row.Scan(&subscription.ID, &subscription.UserID, &subscription.ServiceName, &subscription.Price, &subscription.StartDate, &subscription.EndDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("subscription not found")
		}
		return nil, err
	}
	return &subscription, nil
}

func (r *SubscriptionsRepo) UpdateSubscription(ctx context.Context, subscription *domain.Subscription) error {
	if subscription == nil {
		return errors.New("subscription is nil")
	}

	query := `
		UPDATE subscriptions 
		SET user_id = $1, service_name = $2, price = $3, start_date = $4, end_date = $5
		WHERE id = $6
		`
	_, err := r.db.ExecContext(ctx, query, subscription.UserID, subscription.ServiceName, subscription.Price, subscription.StartDate, subscription.EndDate, subscription.ID)
	return err
}

func (r *SubscriptionsRepo) DeleteSubscription(ctx context.Context, id int) error {
	query := `
		DELETE FROM subscriptions WHERE id = $1
		`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *SubscriptionsRepo) ListSubscriptions(ctx context.Context) ([]*domain.Subscription, error) {
	query := `
		SELECT id, user_id, service_name, price, start_date, end_date 
		FROM subscriptions
		`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscriptions []*domain.Subscription
	for rows.Next() {
		var subscription domain.Subscription
		err := rows.Scan(&subscription.ID, &subscription.UserID, &subscription.ServiceName, &subscription.Price, &subscription.StartDate, &subscription.EndDate)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, &subscription)
	}
	return subscriptions, nil
}

func (r *SubscriptionsRepo) TotalCost(ctx context.Context, userID, serviceName, startDate, endDate string) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE user_id = $1 AND ($2 = '' OR service_name = $2) AND start_date >= $3 AND end_date <= $4
		`
	row := r.db.QueryRowContext(ctx, query, userID, serviceName, startDate, endDate)

	var totalCost int
	err := row.Scan(&totalCost)
	if err != nil {
		return 0, err
	}
	return totalCost, nil
}
