package handlers

import (
	"encoding/json"
	"net/http"
	"service-courier/internal/model"
	"service-courier/internal/usecase"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type CourierController struct {
	useCase *usecase.CourierUseCase
}

func NewCourierController(useCase *usecase.CourierUseCase) *CourierController {
	return &CourierController{useCase: useCase}
}

// Get обработчик получения конкретного курьера
func (c *CourierController) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid profile ID"}`, http.StatusBadRequest)
		return
	}

	var courier *model.Сourier
	courier, err = c.useCase.GetCourier(r.Context(), id)

	if err != nil {
		switch err {
			case usecase.ErrCourierNotFound:
				http.Error(w, `{"error": "Courier not found"}`, http.StatusNotFound)
			default:
				http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
			}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(courier)
}

// GetMany обработчик получения всех курьеров
func (c *CourierController) GetMany(w http.ResponseWriter, r *http.Request) {
	couriers, err := c.useCase.GetСouriers(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(couriers)
}

func (c *CourierController) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CourierCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	id, err := c.useCase.CreateCourier(r.Context(), &req)

	if err != nil {
		switch err {
		case usecase.ErrMissingRequiredFields:
			http.Error(w, `{"error": "Missing required fields"}`, http.StatusBadRequest)
		case usecase.ErrInvalidPhone:
			http.Error(w, `{"error": "Invalid phone"}`, http.StatusBadRequest)
		case usecase.ErrPhoneExists:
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
	json.NewEncoder(w).Encode(response)
}

// Update обработчик обновления данных курьера
func (c *CourierController) Update(w http.ResponseWriter, r *http.Request) {
	var req model.CourierUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	err := c.useCase.UpdateCourier(r.Context(), &req)


	if err != nil {
		switch err {
			case usecase.ErrCourierNotFound:
				http.Error(w, `{"error": "Courier not found"}`, http.StatusBadRequest)
			case usecase.ErrMissingRequiredFields:
				http.Error(w, `{"error": "Missing required fields"}`, http.StatusBadRequest)
			case usecase.ErrInvalidPhone:
				http.Error(w, `{"error": "Invalid phone"}`, http.StatusBadRequest)
			case usecase.ErrPhoneExists:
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
	json.NewEncoder(w).Encode(response)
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
		case usecase.ErrCourierNotFound:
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
	json.NewEncoder(w).Encode(response)
}