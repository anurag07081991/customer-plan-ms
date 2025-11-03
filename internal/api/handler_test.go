package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/rakuten-mobile-bss/cpms/internal/domain"
	pkgerrors "github.com/rakuten-mobile-bss/cpms/pkg/errors"
)

// mockService implements service.PlanService for tests
type mockService struct {
	mock.Mock
}

func (m *mockService) ActivatePlan(ctx context.Context, customerID, planID string) (*domain.Subscription, error) {
	args := m.Called(ctx, customerID, planID)
	sub := args.Get(0)
	if sub == nil {
		return nil, args.Error(1)
	}
	return sub.(*domain.Subscription), args.Error(1)
}

func (m *mockService) ChangePlan(ctx context.Context, customerID, newPlanID string) (*domain.Subscription, error) {
	args := m.Called(ctx, customerID, newPlanID)
	sub := args.Get(0)
	if sub == nil {
		return nil, args.Error(1)
	}
	return sub.(*domain.Subscription), args.Error(1)
}

func (m *mockService) CreatePlan(ctx context.Context, plan *domain.Plan) error {
	args := m.Called(ctx, plan)
	return args.Error(0)
}

func (m *mockService) GetSubscription(ctx context.Context, customerID string) (*domain.Subscription, error) {
	args := m.Called(ctx, customerID)
	sub := args.Get(0)
	if sub == nil {
		return nil, args.Error(1)
	}
	return sub.(*domain.Subscription), args.Error(1)
}

func TestActivatePlan_Handler(t *testing.T) {
	customerID := uuid.New().String()
	planID := uuid.New().String()

	svc := new(mockService)
	h := NewPlanHandler(svc)

	reqBody, _ := json.Marshal(map[string]string{"plan_id": planID})
	req := httptest.NewRequest(http.MethodPost, "/v1/customers/"+customerID+"/subscription/activate", bytes.NewReader(reqBody))
	req = mux.SetURLVars(req, map[string]string{"customerId": customerID})

	expectedSub := &domain.Subscription{
		SubscriptionID: uuid.New().String(),
		CustomerID:     customerID,
		PlanID:         planID,
		Status:         domain.StatusActive,
		StartDate:      time.Now().UTC(),
	}
	svc.On("ActivatePlan", mock.Anything, customerID, planID).Return(expectedSub, nil)

	rr := httptest.NewRecorder()
	h.ActivatePlan(rr, req)

	assert.Equal(t, http.StatusAccepted, rr.Code)
	var got domain.Subscription
	err := json.Unmarshal(rr.Body.Bytes(), &got)
	assert.NoError(t, err)
	assert.Equal(t, expectedSub.SubscriptionID, got.SubscriptionID)
	svc.AssertExpectations(t)
}

func TestActivatePlan_InvalidPayload(t *testing.T) {
	customerID := uuid.New().String()
	mock := new(mockService)
	h := NewPlanHandler(mock)

	req := httptest.NewRequest(http.MethodPost, "/v1/customers/"+customerID+"/subscription/activate", bytes.NewReader([]byte("not-json")))
	req = mux.SetURLVars(req, map[string]string{"customerId": customerID})

	rr := httptest.NewRecorder()
	h.ActivatePlan(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestChangePlan_Handler(t *testing.T) {
	customerID := uuid.New().String()
	newPlanID := uuid.New().String()

	svc := new(mockService)
	h := NewPlanHandler(svc)

	reqBody, _ := json.Marshal(map[string]string{"new_plan_id": newPlanID})
	req := httptest.NewRequest(http.MethodPut, "/v1/customers/"+customerID+"/subscription/plan", bytes.NewReader(reqBody))
	req = mux.SetURLVars(req, map[string]string{"customerId": customerID})

	expectedSub := &domain.Subscription{
		SubscriptionID: uuid.New().String(),
		CustomerID:     customerID,
		PlanID:         newPlanID,
		Status:         domain.StatusActive,
		StartDate:      time.Now().UTC(),
	}
	svc.On("ChangePlan", mock.Anything, customerID, newPlanID).Return(expectedSub, nil)

	rr := httptest.NewRecorder()
	h.ChangePlan(rr, req)

	assert.Equal(t, http.StatusAccepted, rr.Code)
	var got domain.Subscription
	err := json.Unmarshal(rr.Body.Bytes(), &got)
	assert.NoError(t, err)
	assert.Equal(t, expectedSub.PlanID, got.PlanID)
	svc.AssertExpectations(t)
}

func TestGetSubscription_Handler(t *testing.T) {
	customerID := uuid.New().String()
	svc := new(mockService)
	h := NewPlanHandler(svc)

	expectedSub := &domain.Subscription{
		SubscriptionID: uuid.New().String(),
		CustomerID:     customerID,
		PlanID:         uuid.New().String(),
		Status:         domain.StatusActive,
		StartDate:      time.Now().UTC(),
	}
	svc.On("GetSubscription", mock.Anything, customerID).Return(expectedSub, nil)

	req := httptest.NewRequest(http.MethodGet, "/v1/customers/"+customerID+"/subscription", nil)
	req = mux.SetURLVars(req, map[string]string{"customerId": customerID})
	rr := httptest.NewRecorder()

	h.GetSubscription(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var got domain.Subscription
	err := json.Unmarshal(rr.Body.Bytes(), &got)
	assert.NoError(t, err)
	assert.Equal(t, expectedSub.SubscriptionID, got.SubscriptionID)
	svc.AssertExpectations(t)
}

func TestGetSubscription_NotFound(t *testing.T) {
	customerID := uuid.New().String()
	svc := new(mockService)
	h := NewPlanHandler(svc)

	svc.On("GetSubscription", mock.Anything, customerID).Return(nil, pkgerrors.NewNotFoundError("not found"))

	req := httptest.NewRequest(http.MethodGet, "/v1/customers/"+customerID+"/subscription", nil)
	req = mux.SetURLVars(req, map[string]string{"customerId": customerID})
	rr := httptest.NewRecorder()

	h.GetSubscription(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	svc.AssertExpectations(t)
}

func TestCreatePlan_Handler(t *testing.T) {
	svc := new(mockService)
	h := NewPlanHandler(svc)

	newPlan := domain.Plan{
		Name:     "test-plan",
		PriceUSD: 12.5,
		IsActive: true,
	}
	body, _ := json.Marshal(newPlan)
	req := httptest.NewRequest(http.MethodPost, "/v1/plans", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	// Expect CreatePlan to be called with a plan (handler populates PlanID and CreatedAt)
	svc.On("CreatePlan", mock.Anything, mock.AnythingOfType("*domain.Plan")).Return(nil)

	h.CreatePlan(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	var got domain.Plan
	err := json.Unmarshal(rr.Body.Bytes(), &got)
	assert.NoError(t, err)
	assert.NotEmpty(t, got.PlanID)
	assert.False(t, got.CreatedAt.IsZero())
	svc.AssertExpectations(t)
}
