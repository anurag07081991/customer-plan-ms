package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/rakuten-mobile-bss/cpms/internal/domain"
	"github.com/rakuten-mobile-bss/cpms/internal/service"
	"github.com/rakuten-mobile-bss/cpms/pkg/errors"
)

// PlanHandler exposes HTTP endpoints for plan management.
type PlanHandler struct {
	service service.PlanService
}

func NewPlanHandler(s service.PlanService) *PlanHandler {
	return &PlanHandler{service: s}
}

// utility function for structured response
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// utility function to handle application errors and map them to HTTP status codes
func respondWithError(w http.ResponseWriter, err error) {
	// Default to Internal Server Error
	status := http.StatusInternalServerError
	message := "An internal error occurred."

	if bErr, ok := err.(*errors.BusinessError); ok {
		// Business errors (e.g., plan inactive, limits exceeded)
		status = http.StatusBadRequest
		message = bErr.Message
	} else if nErr, ok := err.(*errors.NotFoundError); ok {
		// Resource not found errors
		status = http.StatusNotFound
		message = nErr.Message
	}
	// Other errors (e.g., database connection issues, validation failures) default to 500

	// Note: In a production system, detailed internal error messages are generally not returned
	// unless necessary for debugging; a correlation ID should be logged instead.

	respondWithJSON(w, status, map[string]string{"error": message})
}

// --- API Handlers ---

type ActivatePlanRequest struct {
	PlanID string `json:"plan_id"`
}

// ActivatePlan handles POST /v1/customers/{customerId}/subscription/activate
func (h *PlanHandler) ActivatePlan(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["customerId"]

	var req ActivatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBusinessError("Invalid request payload"))
		return
	}

	// Basic input validation
	if _, err := uuid.Parse(req.PlanID); err != nil {
		respondWithError(w, errors.NewBusinessError("Invalid Plan ID format"))
		return
	}

	// 1. Call the service layer (business logic)
	sub, err := h.service.ActivatePlan(r.Context(), customerID, req.PlanID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	// 2. Respond (HTTP 202 Accepted, as event publishing is asynchronous)
	respondWithJSON(w, http.StatusAccepted, sub)
}

// ... existing imports and utility functions ...

type ChangePlanRequest struct {
	NewPlanID string `json:"new_plan_id"`
}

// ChangePlan handles PUT /v1/customers/{customerId}/subscription/plan
func (h *PlanHandler) ChangePlan(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["customerId"]

	var req ChangePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBusinessError("Invalid request payload for plan change"))
		return
	}

	// Basic input validation
	if _, err := uuid.Parse(req.NewPlanID); err != nil {
		respondWithError(w, errors.NewBusinessError("Invalid New Plan ID format"))
		return
	}

	// 1. Call the service layer (business logic)
	sub, err := h.service.ChangePlan(r.Context(), customerID, req.NewPlanID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	// 2. Respond (HTTP 202 Accepted, as event publishing is asynchronous)
	respondWithJSON(w, http.StatusAccepted, sub)
}

// ... existing ChangePlan, GetSubscription, CreatePlan handlers ...

// GetSubscription handles GET /v1/customers/{customerId}/subscription
func (h *PlanHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["customerId"]

	// Call the service layer (simplified: usually calls a dedicated ReadService in a larger setup)
	sub, err := h.service.GetSubscription(r.Context(), customerID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, sub)
}

// CreatePlan handles POST /v1/plans (Internal/Admin endpoint)
func (h *PlanHandler) CreatePlan(w http.ResponseWriter, r *http.Request) {
	var req domain.Plan
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBusinessError("Invalid request payload for plan creation"))
		return
	}

	// Assign new UUID and timestamp
	req.PlanID = uuid.New().String()
	req.CreatedAt = time.Now().UTC()

	// Call the service layer
	err := h.service.CreatePlan(r.Context(), &req)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, req)
}
