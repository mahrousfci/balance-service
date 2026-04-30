package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/balance-service/internal/model"
	"github.com/balance-service/internal/repository"
)

// Service is the interface the handler needs.
type Service interface {
	GetBalance(ctx context.Context, userID uint64) (string, error)
	ApplyTransaction(ctx context.Context, userID uint64, req *model.TransactionRequest, sourceType model.SourceType) (string, error)
}

// Handler holds HTTP handler methods.
type Handler struct {
	svc Service
}

func New(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes wires up routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/user/", h.routeUser)
}

// routeUser dispatches based on method and path.
func (h *Handler) routeUser(w http.ResponseWriter, r *http.Request) {
	// Path patterns:
	//   POST /user/{userId}/transaction
	//   GET  /user/{userId}/balance

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	// parts[0] = "user", parts[1] = userId, parts[2] = action
	if len(parts) != 3 || parts[0] != "user" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	userID, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil || userID == 0 {
		writeError(w, http.StatusBadRequest, "userId must be a positive integer")
		return
	}

	action := parts[2]

	switch {
	case r.Method == http.MethodPost && action == "transaction":
		h.postTransaction(w, r, userID)
	case r.Method == http.MethodGet && action == "balance":
		h.getBalance(w, r, userID)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) getBalance(w http.ResponseWriter, r *http.Request, userID uint64) {
	balance, err := h.svc.GetBalance(r.Context(), userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, model.BalanceResponse{
		UserID:  userID,
		Balance: balance,
	})
}

func (h *Handler) postTransaction(w http.ResponseWriter, r *http.Request, userID uint64) {
	// Validate Source-Type header.
	sourceStr := r.Header.Get("Source-Type")
	sourceType := model.SourceType(sourceStr)
	if !sourceType.Valid() {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid Source-Type: %q", sourceStr))
		return
	}

	// Decode body.
	var req model.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Validate fields.
	if !req.State.Valid() {
		writeError(w, http.StatusBadRequest, "state must be 'win' or 'lose'")
		return
	}
	if strings.TrimSpace(req.TransactionID) == "" {
		writeError(w, http.StatusBadRequest, "transactionId is required")
		return
	}
	if strings.TrimSpace(req.Amount) == "" {
		writeError(w, http.StatusBadRequest, "amount is required")
		return
	}

	balance, err := h.svc.ApplyTransaction(r.Context(), userID, &req, sourceType)
	switch {
	case errors.Is(err, repository.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, repository.ErrDuplicateTransaction):
		// Already processed — idempotent success.
		writeJSON(w, http.StatusOK, map[string]string{"message": "transaction already processed"})
	case errors.Is(err, repository.ErrInsufficientBalance):
		writeError(w, http.StatusUnprocessableEntity, "insufficient balance")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, model.TransactionResponse{
			UserID:  userID,
			Balance: balance,
			Message: "ok",
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, model.ErrorResponse{Error: msg})
}
