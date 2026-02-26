package delivery

import (
	"encoding/json"
	"net/http"

	model "service-courier/internal/model/delivery"
	ucDelivery "service-courier/internal/usecase/delivery"
)

type DeliveryController struct {
	useCase DeliveryUseCase
}

func NewDeliveryController(useCase DeliveryUseCase) *DeliveryController {
	return &DeliveryController{useCase: useCase}
}

func (c *DeliveryController) AssignCourier(w http.ResponseWriter, r *http.Request) {
	var req model.DeliveryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if req.OrderId == "" {
		http.Error(w, `{"error": "Missing required fields"}`, http.StatusBadRequest)
		return
	}

	res, err := c.useCase.AssignCourier(r.Context(), &req)

	if err != nil {
		switch err {
		case ucDelivery.ErrOrderExists:
			http.Error(w, `{"error": "Order already exists"}`, http.StatusBadRequest)
		case ucDelivery.ErrFreeCourierNotFound:
			http.Error(w, `{"error": "Free courier not found"}`, http.StatusConflict)
		default:
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		}
		return
	}

	response := map[string]interface{}{
		"courier_id":        res.CourierId,
		"order_id":          res.OrderId,
		"transport_type":    res.TransportType,
		"delivery_deadline": res.DeliveryDeadline,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

func (c *DeliveryController) UnassignCourier(w http.ResponseWriter, r *http.Request) {
	var req model.DeliveryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if req.OrderId == "" {
		http.Error(w, `{"error": "Missing required fields"}`, http.StatusBadRequest)
		return
	}

	res, err := c.useCase.UnassignCourier(r.Context(), &req)

	if err != nil {
		switch err {
		case ucDelivery.ErrDeliveryNotFound:
			http.Error(w, `{"error": "Delivery not found"}`, http.StatusNotFound)
		default:
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		}
		return
	}

	response := map[string]interface{}{
		"courier_id": res.CourierId,
		"order_id":   res.OrderId,
		"status":     "unassigned",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}
