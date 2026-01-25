package courier

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"github.com/go-chi/chi/v5"

	model "service-courier/internal/model/courier"
	constantsDelivery "service-courier/internal/model/delivery"
	"service-courier/internal/usecase/courier"
)

type CourierController struct {
	useCase CourierUseCase
}

func NewCourierController(useCase CourierUseCase) *CourierController {
	return &CourierController{useCase: useCase}
}

func validatePhone(phone string) error {
	re := regexp.MustCompile(`^\+7\d{10}$`)
	if !re.MatchString(phone) {
		return courier.ErrInvalidPhone
	}
	return nil
}

// Get обработчик получения конкретного курьера
func (c *CourierController) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid profile ID"}`, http.StatusBadRequest)
		return
	}

	var courierModel *model.Courier
	courierModel, err = c.useCase.GetCourier(r.Context(), id)

	if err != nil {
		switch err {
		case courier.ErrCourierNotFound:
			http.Error(w, `{"error": "Courier not found"}`, http.StatusNotFound)
		default:
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(courierModel); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

// GetMany обработчик получения всех курьеров
func (c *CourierController) GetMany(w http.ResponseWriter, r *http.Request) {
	couriers, err := c.useCase.GetCouriers(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(couriers); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

func (c *CourierController) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CourierCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Phone == "" {
		http.Error(w, `{"error": "Missing required fields"}`, http.StatusBadRequest)
		return
	}

	if err := validatePhone(req.Phone); err != nil {
		http.Error(w, `{"error": "Invalid phone"}`, http.StatusBadRequest)
		return
	}

	if req.Status == "" {
		req.Status = model.AvailableStatus
	}

	if req.TransportType == "" {
		req.TransportType = constantsDelivery.TransportOnFoot
	}

	id, err := c.useCase.CreateCourier(r.Context(), &req)

	if err != nil {
		switch err {
		case courier.ErrPhoneExists:
			http.Error(w, `{"error": "Courier with this phone already exists"}`, http.StatusConflict)
		default:
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		}
		return
	}

	response := map[string]interface{}{
		"id":      id,
		"message": "Courier created successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

// Update обработчик обновления данных курьера
func (c *CourierController) Update(w http.ResponseWriter, r *http.Request) {
	var req model.CourierUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if req.ID == 0 {
		http.Error(w, `{"error": "Invalid id"}`, http.StatusBadRequest)
		return
	}

	if err := validatePhone(req.Phone); err != nil {
		http.Error(w, `{"error": "Invalid phone"}`, http.StatusBadRequest)
		return
	}

	err := c.useCase.UpdateCourier(r.Context(), &req)

	if err != nil {
		switch err {
		case courier.ErrCourierNotFound:
			http.Error(w, `{"error": "Courier not found"}`, http.StatusNotFound)
		case courier.ErrPhoneExists:
			http.Error(w, `{"error": "Courier with this phone already exists"}`, http.StatusConflict)
		default:
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		}
		return
	}

	response := map[string]string{
		"message": "Courier updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

// Delete обработчик удаления курьера
func (c *CourierController) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid Profile ID"}`, http.StatusBadRequest)
		return
	}

	err = c.useCase.DeleteCourier(r.Context(), id)

	if err != nil {
		switch err {
		case courier.ErrCourierNotFound:
			http.Error(w, `{"error": "Courier not found"}`, http.StatusNotFound)
		default:
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		}
		return
	}

	response := map[string]string{
		"message": "Profile deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}
