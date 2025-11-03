package service

import (
	"context"
	"testing"

	"github.com/rakuten-mobile-bss/cpms/internal/domain"
	"github.com/rakuten-mobile-bss/cpms/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock Repository
type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) GetPlanByID(ctx context.Context, planID string) (*domain.Plan, error) {
	args := m.Called(ctx, planID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Plan), args.Error(1)
}

func (m *mockRepository) GetActiveSubscriptionByCustomerID(ctx context.Context, customerID string) (*domain.Subscription, error) {
	args := m.Called(ctx, customerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Subscription), args.Error(1)
}

func (m *mockRepository) CreateSubscription(ctx context.Context, subscription *domain.Subscription) error {
	args := m.Called(ctx, subscription)
	return args.Error(0)
}

func (m *mockRepository) UpdateSubscriptionPlan(ctx context.Context, subscriptionID string, newPlanID string) error {
	args := m.Called(ctx, subscriptionID, newPlanID)
	return args.Error(0)
}

func (m *mockRepository) CreatePlan(ctx context.Context, plan *domain.Plan) error {
	args := m.Called(ctx, plan)
	return args.Error(0)
}

// Mock Event Producer
type mockEventProducer struct {
	mock.Mock
}

func (m *mockEventProducer) PublishPlanEvent(ctx context.Context, event domain.PlanEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *mockEventProducer) Close() {}

func TestActivatePlan(t *testing.T) {
	tests := []struct {
		name          string
		customerID    string
		planID        string
		setupMocks    func(*mockRepository, *mockEventProducer)
		expectedError bool
		errorContains string
	}{
		{
			name:       "successful activation",
			customerID: "customer-123",
			planID:     "plan-123",
			setupMocks: func(repo *mockRepository, producer *mockEventProducer) {
				plan := &domain.Plan{
					PlanID:   "plan-123",
					IsActive: true,
					PriceUSD: 9.99,
				}
				repo.On("GetPlanByID", mock.Anything, "plan-123").Return(plan, nil)
				repo.On("GetActiveSubscriptionByCustomerID", mock.Anything, "customer-123").Return(nil, errors.NewBusinessError("not found"))
				repo.On("CreateSubscription", mock.Anything, mock.AnythingOfType("*domain.Subscription")).Return(nil)
				producer.On("PublishPlanEvent", mock.Anything, mock.AnythingOfType("domain.PlanEvent")).Return(nil)
			},
			expectedError: false,
		},
		{
			name:       "inactive plan",
			customerID: "customer-123",
			planID:     "inactive-plan",
			setupMocks: func(repo *mockRepository, producer *mockEventProducer) {
				plan := &domain.Plan{
					PlanID:   "inactive-plan",
					IsActive: false,
					PriceUSD: 9.99,
				}
				repo.On("GetPlanByID", mock.Anything, "inactive-plan").Return(plan, nil)
			},
			expectedError: true,
			errorContains: "not active for sale",
		},
		{
			name:       "existing active subscription",
			customerID: "customer-456",
			planID:     "plan-123",
			setupMocks: func(repo *mockRepository, producer *mockEventProducer) {
				plan := &domain.Plan{
					PlanID:   "plan-123",
					IsActive: true,
					PriceUSD: 9.99,
				}
				existingSub := &domain.Subscription{
					SubscriptionID: "sub-123",
					CustomerID:     "customer-456",
					Status:         domain.StatusActive,
				}
				repo.On("GetPlanByID", mock.Anything, "plan-123").Return(plan, nil)
				repo.On("GetActiveSubscriptionByCustomerID", mock.Anything, "customer-456").Return(existingSub, nil)
			},
			expectedError: true,
			errorContains: "already has an active subscription",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := new(mockRepository)
			mockProducer := new(mockEventProducer)
			tt.setupMocks(mockRepo, mockProducer)

			service := NewPlanService(mockRepo, mockProducer)

			// Execute
			sub, err := service.ActivatePlan(context.Background(), tt.customerID, tt.planID)

			// Assert
			if tt.expectedError {
				assert.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
				assert.Nil(t, sub)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, sub)
				assert.Equal(t, tt.customerID, sub.CustomerID)
				assert.Equal(t, tt.planID, sub.PlanID)
				assert.Equal(t, domain.StatusActive, sub.Status)
			}

			mockRepo.AssertExpectations(t)
			mockProducer.AssertExpectations(t)
		})
	}
}

// Add more test functions for ChangePlan, CreatePlan, and GetSubscription
