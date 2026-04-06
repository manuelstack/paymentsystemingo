package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"payment-gateway/models"
	"payment-gateway/storage"
)

// Handler holds a reference to the Store
type Handler struct {
	Store *storage.Store
}

// NewHandler creates a new Handler with the given Store
func NewHandler(store *storage.Store) *Handler {
	return &Handler{Store: store}
}

// HandlePayments handles POST /payments (create) and GET /payments (list)
func (h *Handler) HandlePayments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		var payment models.Payment
		if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		// Set defaults
		payment.Status = models.StatusPending
		payment.CreatedAt = time.Now()
		// Add to store
		payment = h.Store.AddPayment(payment)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(payment)
	case http.MethodGet:
		payments := h.Store.ListPayments()
		json.NewEncoder(w).Encode(payments)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandlePaymentActions handles GET /payments/{id} and POST /payments/{id}/{action}
func (h *Handler) HandlePaymentActions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL path: /payments/{id} or /payments/{id}/action
	path := r.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 || parts[0] != "payments" || parts[1] == "" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	id := parts[1]

	// Check if there's an action
	if len(parts) == 2 {
		// No action, handle GET /payments/{id}
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		payment, found := h.Store.GetPayment(id)
		if !found {
			http.Error(w, "Payment not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(payment)
	} else if len(parts) == 3 {
		// Action present
		action := parts[2]
		switch action {
		case "authorize":
			h.handleAuthorize(w, r, id)
		case "capture":
			h.handleCapture(w, r, id)
		case "refund":
			h.handleRefund(w, r, id)
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
		}
	} else {
		http.Error(w, "Invalid path", http.StatusBadRequest)
	}
}

// handleAuthorize handles POST /payments/{id}/authorize
func (h *Handler) handleAuthorize(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	payment, found := h.Store.GetPayment(id)
	if !found {
		http.Error(w, "Payment not found", http.StatusNotFound)
		return
	}

	if payment.Status != models.StatusPending {
		http.Error(w, "Payment must be pending to authorize", http.StatusBadRequest)
		return
	}

	payment.Status = models.StatusAuthorized
	if !h.Store.UpdatePayment(id, payment) {
		http.Error(w, "Failed to update payment", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(payment)
}

// handleCapture handles POST /payments/{id}/capture
func (h *Handler) handleCapture(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	payment, found := h.Store.GetPayment(id)
	if !found {
		http.Error(w, "Payment not found", http.StatusNotFound)
		return
	}

	if payment.Status != models.StatusAuthorized {
		http.Error(w, "Payment must be authorized to capture", http.StatusBadRequest)
		return
	}

	payment.Status = models.StatusCaptured
	if !h.Store.UpdatePayment(id, payment) {
		http.Error(w, "Failed to update payment", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(payment)
}

// handleRefund handles POST /payments/{id}/refund
func (h *Handler) handleRefund(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	payment, found := h.Store.GetPayment(id)
	if !found {
		http.Error(w, "Payment not found", http.StatusNotFound)
		return
	}

	if payment.Status != models.StatusCaptured {
		http.Error(w, "Payment must be captured to refund", http.StatusBadRequest)
		return
	}

	payment.Status = models.StatusRefunded
	if !h.Store.UpdatePayment(id, payment) {
		http.Error(w, "Failed to update payment", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(payment)
}
