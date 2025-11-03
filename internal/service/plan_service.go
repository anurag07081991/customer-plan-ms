package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rakuten-mobile-bss/cpms/internal/domain"
	"github.com/rakuten-mobile-bss/cpms/internal/messaging"
	"github.com/rakuten-mobile-bss/cpms/internal/repository"
	"github.com/rakuten-mobile-bss/cpms/pkg/errors"
)

type PlanService interface {
	ActivatePlan(ctx context.Context, customerID, planID string) (*domain.Subscription, error)
	ChangePlan(ctx context.Context, customerID, newPlanID string) (*domain.Subscription, error)
	CreatePlan(ctx context.Context, plan *domain.Plan) error
	GetSubscription(ctx context.Context, customerID string) (*domain.Subscription, error)
}

// PlanService encapsulates business logic for plan operations.
type planService struct {
	repo          repository.PlanRepository
	eventProducer messaging.PlanEventProducer
}

func NewPlanService(repo repository.PlanRepository, eventProducer messaging.PlanEventProducer) *planService {
	return &planService{
		repo:          repo,
		eventProducer: eventProducer,
	}
}

// ActivatePlan creates a new subscription and publishes an event.
func (s *planService) ActivatePlan(ctx context.Context, customerID, planID string) (*domain.Subscription, error) {
	// 1. Check if the plan is valid and active
	plan, err := s.repo.GetPlanByID(ctx, planID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get plan details")
	}
	if !plan.IsActive {
		return nil, errors.NewBusinessError(fmt.Sprintf("Plan %s is currently not active for sale", planID))
	}

	// Check for existing subscription (simplified: assume one active sub per customer)
	// In a real system, this would involve complex state checks.
	existingSub, err := s.repo.GetActiveSubscriptionByCustomerID(ctx, customerID)
	if err == nil && existingSub.Status == domain.StatusActive {
		return nil, errors.NewBusinessError(fmt.Sprintf("Customer %s already has an active subscription: %s", customerID, existingSub.SubscriptionID))
	}

	// 2. Create the new subscription record
	newSub := domain.Subscription{
		SubscriptionID: uuid.New().String(),
		CustomerID:     customerID,
		PlanID:         planID,
		Status:         domain.StatusActive,
		StartDate:      time.Now().UTC(),
	}

	err = s.repo.CreateSubscription(ctx, &newSub)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create subscription in DB")
	}

	// 3. Publish Plan Activated Event (Critical step for downstream systems)
	event := domain.PlanEvent{
		EventType:      "PLAN_ACTIVATED",
		Timestamp:      time.Now().UTC(),
		SubscriptionID: newSub.SubscriptionID,
		CustomerID:     customerID,
		Payload:        map[string]interface{}{"plan_id": planID, "price": plan.PriceUSD},
	}

	if err := s.eventProducer.PublishPlanEvent(ctx, event); err != nil {
		// Log and decide: is this failure blocking (requires transaction rollback) or non-blocking (rely on Kafka retry/DLQ)?
		// For a BSS critical event, it should be blocking, or an immediate alert must be raised.
		// We proceed but log a critical failure.
		fmt.Printf("CRITICAL: Failed to publish PLAN_ACTIVATED event for sub %s: %v\n", newSub.SubscriptionID, err)
	}

	return &newSub, nil
}

// ChangePlan updates an existing subscription and publishes an event.
func (s *planService) ChangePlan(ctx context.Context, customerID, newPlanID string) (*domain.Subscription, error) {
	// Start a transaction (omitted for brevity, but crucial here)

	// 1. Get current subscription
	currentSub, err := s.repo.GetActiveSubscriptionByCustomerID(ctx, customerID)
	if err != nil {
		return nil, errors.Wrap(err, "customer does not have an active subscription")
	}

	// 2. Perform validation (e.g., plan price rules, feature compatibility)
	newPlan, err := s.repo.GetPlanByID(ctx, newPlanID)
	if err != nil || !newPlan.IsActive {
		return nil, errors.NewBusinessError("new plan is invalid or inactive")
	}

	// 3. Update the subscription plan_id in the DB
	err = s.repo.UpdateSubscriptionPlan(ctx, currentSub.SubscriptionID, newPlanID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to update subscription in DB")
	}

	// 4. Publish Plan Changed Event
	event := domain.PlanEvent{
		EventType:      "PLAN_CHANGED",
		Timestamp:      time.Now().UTC(),
		SubscriptionID: currentSub.SubscriptionID,
		CustomerID:     customerID,
		Payload:        map[string]interface{}{"old_plan_id": currentSub.PlanID, "new_plan_id": newPlanID, "new_price": newPlan.PriceUSD},
	}

	if err := s.eventProducer.PublishPlanEvent(ctx, event); err != nil {
		fmt.Printf("CRITICAL: Failed to publish PLAN_CHANGED event for sub %s: %v\n", currentSub.SubscriptionID, err)
	}

	currentSub.PlanID = newPlanID // Update the returned model
	return currentSub, nil
}

func (s *planService) CreatePlan(ctx context.Context, plan *domain.Plan) error {
	if plan == nil {
		return errors.NewBusinessError("plan must not be nil")
	}

	// Validate plan details
	if plan.PriceUSD <= 0 {
		return errors.NewBusinessError("plan price must be greater than 0")
	}

	// Generate UUID if not provided
	if plan.PlanID == "" {
		plan.PlanID = uuid.New().String()
	}

	// Set creation timestamp
	plan.CreatedAt = time.Now().UTC()

	// Create and publish PLAN_CREATED event
	event := domain.PlanEvent{
		EventType:      "PLAN_CREATED",
		Timestamp:      time.Now().UTC(),
		CustomerID:     "", // Empty for plan creation events
		SubscriptionID: "", // Empty for plan creation events
		Payload: map[string]interface{}{
			"plan_id": plan.PlanID,
			"price":   plan.PriceUSD,
			"active":  plan.IsActive,
		},
	}

	if err := s.eventProducer.PublishPlanEvent(ctx, event); err != nil {
		return errors.Wrap(err, "failed to publish plan created event")
	}

	return s.repo.CreatePlan(ctx, plan)
}

func (s *planService) GetSubscription(ctx context.Context, customerID string) (*domain.Subscription, error) {
	if customerID == "" {
		return nil, errors.NewBusinessError("customer ID cannot be empty")
	}

	sub, err := s.repo.GetActiveSubscriptionByCustomerID(ctx, customerID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch subscription")
	}

	return sub, nil
}
