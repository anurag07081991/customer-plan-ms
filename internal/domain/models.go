package domain

import (
	"time"
)

// SubscriptionStatus represents the current state of a customer's subscription.
type SubscriptionStatus string

const (
	StatusActive            SubscriptionStatus = "ACTIVE"
	StatusPendingActivation SubscriptionStatus = "PENDING_ACTIVATION"
	StatusCanceled          SubscriptionStatus = "CANCELED"
)

// Plan represents a master plan in the catalog.
type Plan struct {
	PlanID      string    `json:"plan_id"`
	Name        string    `json:"name"`
	DataLimitMB int       `json:"data_limit_mb"`
	PriceUSD    float64   `json:"price_usd"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

// Subscription represents a customer's current active plan.
type Subscription struct {
	SubscriptionID string             `json:"subscription_id"`
	CustomerID     string             `json:"customer_id"`
	PlanID         string             `json:"plan_id"`
	Status         SubscriptionStatus `json:"status"`
	StartDate      time.Time          `json:"start_date"`
	EndDate        *time.Time         `json:"end_date,omitempty"`
}

// PlanEvent represents an event published to Kafka.
type PlanEvent struct {
	EventType      string      `json:"event_type"` // e.g., "PLAN_ACTIVATED", "PLAN_CHANGED"
	Timestamp      time.Time   `json:"timestamp"`
	SubscriptionID string      `json:"subscription_id"`
	CustomerID     string      `json:"customer_id"`
	Payload        interface{} `json:"payload"` // Details about the change
}
