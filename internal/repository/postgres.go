package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL driver
	"github.com/rakuten-mobile-bss/cpms/internal/domain"
	"github.com/rakuten-mobile-bss/cpms/pkg/errors"
)

// PlanRepository defines the database interface for plan and subscription management.
type PlanRepository interface {
	GetPlanByID(ctx context.Context, planID string) (*domain.Plan, error)
	CreatePlan(ctx context.Context, plan *domain.Plan) error

	GetActiveSubscriptionByCustomerID(ctx context.Context, customerID string) (*domain.Subscription, error)
	CreateSubscription(ctx context.Context, sub *domain.Subscription) error
	UpdateSubscriptionPlan(ctx context.Context, subID, newPlanID string) error
}

// planRepo implements PlanRepository
type planRepo struct {
	db *sqlx.DB
}

func NewPlanRepository(db *sqlx.DB) PlanRepository {
	return &planRepo{db: db}
}

// NewPostgresDB establishes the database connection.
func NewPostgresDB(ctx context.Context, dsn string) (*sqlx.DB, error) {
	db, err := sqlx.ConnectContext(ctx, "postgres", dsn)
	if err != nil {
		return nil, err
	}
	// Connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err = db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping failed: %w", err)
	}

	// Auto-run schema migration (simplified)
	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("migration failed: %w", err)
	}

	return db, nil
}

// --- Implementation of PlanRepository methods ---

func (r *planRepo) GetPlanByID(ctx context.Context, planID string) (*domain.Plan, error) {
	plan := &domain.Plan{}
	query := "SELECT plan_id, name, data_limit_mb, price_usd, is_active FROM plans WHERE plan_id = $1"
	err := r.db.GetContext(ctx, plan, query, planID)

	if err == sql.ErrNoRows {
		return nil, errors.NewNotFoundError(fmt.Sprintf("Plan %s not found", planID))
	}
	if err != nil {
		return nil, errors.Wrap(err, "DB query failed for plan")
	}
	return plan, nil
}

func (r *planRepo) CreatePlan(ctx context.Context, plan *domain.Plan) error {
	query := "INSERT INTO plans (plan_id, name, data_limit_mb, price_usd, is_active, created_at) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := r.db.ExecContext(ctx, query, plan.PlanID, plan.Name, plan.DataLimitMB, plan.PriceUSD, plan.IsActive, plan.CreatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to insert plan")
	}
	return nil
}

func (r *planRepo) GetActiveSubscriptionByCustomerID(ctx context.Context, customerID string) (*domain.Subscription, error) {
	sub := &domain.Subscription{}
	query := "SELECT subscription_id, customer_id, plan_id, status, start_date FROM customer_subscriptions WHERE customer_id = $1 AND status = $2"
	err := r.db.GetContext(ctx, sub, query, customerID, domain.StatusActive)

	if err == sql.ErrNoRows {
		return nil, errors.NewNotFoundError("no active subscription found for customer")
	}
	if err != nil {
		return nil, errors.Wrap(err, "DB query failed for subscription")
	}
	return sub, nil
}

func (r *planRepo) CreateSubscription(ctx context.Context, sub *domain.Subscription) error {
	query := "INSERT INTO customer_subscriptions (subscription_id, customer_id, plan_id, status, start_date) VALUES ($1, $2, $3, $4, $5)"
	_, err := r.db.ExecContext(ctx, query, sub.SubscriptionID, sub.CustomerID, sub.PlanID, sub.Status, sub.StartDate)
	if err != nil {
		return errors.Wrap(err, "failed to insert subscription")
	}
	return nil
}

func (r *planRepo) UpdateSubscriptionPlan(ctx context.Context, subID, newPlanID string) error {
	query := "UPDATE customer_subscriptions SET plan_id = $1 WHERE subscription_id = $2 AND status = $3"
	result, err := r.db.ExecContext(ctx, query, newPlanID, subID, domain.StatusActive)
	if err != nil {
		return errors.Wrap(err, "failed to update subscription plan")
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.NewNotFoundError(fmt.Sprintf("Active subscription %s not found for update", subID))
	}
	return nil
}

// runMigrations is a simplified function to set up the schema.
func runMigrations(db *sqlx.DB) error {
	log.Println("Running simplified database migrations...")
	schema := `
    CREATE TABLE IF NOT EXISTS plans (
        plan_id UUID PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        data_limit_mb INT NOT NULL,
        price_usd DECIMAL(10, 2) NOT NULL,
        is_active BOOLEAN NOT NULL DEFAULT TRUE,
        created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
    );
    CREATE TABLE IF NOT EXISTS customer_subscriptions (
        subscription_id UUID PRIMARY KEY,
        customer_id UUID NOT NULL,
        plan_id UUID NOT NULL REFERENCES plans(plan_id),
        status VARCHAR(50) NOT NULL,
        start_date TIMESTAMP WITH TIME ZONE NOT NULL,
        end_date TIMESTAMP WITH TIME ZONE
    );
    -- Insert a default plan for testing
    INSERT INTO plans (plan_id, name, data_limit_mb, price_usd) 
    VALUES ('a1b2c3d4-e5f6-7890-1234-567890abcdef', 'Unlimited 50GB', 50000, 49.99)
    ON CONFLICT (plan_id) DO NOTHING;
    `
	_, err := db.Exec(schema)
	return err
}
