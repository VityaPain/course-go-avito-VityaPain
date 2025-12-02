package courier_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	courier "service-courier/internal/handlers/courier"
	mock_uc "service-courier/internal/handlers/courier/mocks"
	model "service-courier/internal/model/courier"
	uc "service-courier/internal/usecase/courier"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)


func TestGetCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	courier1 := &model.Courier{
		ID:            1,
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        "available",
		TransportType: "car",
	}
	mockUseCase.EXPECT().GetCourier(gomock.Any(), 1).Return(courier1, nil)

	req := httptest.NewRequest(http.MethodGet, "/courier/1", nil)
	r := chi.NewRouter()
	r.Get("/courier/{id}", handler.Get)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var got model.Courier
	err := json.Unmarshal(rr.Body.Bytes(), &got)
	assert.NoError(t, err)
	assert.Equal(t, courier1, &got)
}

func TestGetCourier_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	mockUseCase.EXPECT().GetCourier(gomock.Any(), 1).Return(nil, errors.New("db error"))

	req := httptest.NewRequest(http.MethodGet, "/courier/1", nil)
	r := chi.NewRouter()
	r.Get("/courier/{id}", handler.Get)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), "Database error")
}

func TestGetCourier_ErrCourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	mockUseCase.EXPECT().GetCourier(gomock.Any(), 42).Return(nil, uc.ErrCourierNotFound)

	req := httptest.NewRequest(http.MethodGet, "/courier/42", nil)
	r := chi.NewRouter()
	r.Get("/courier/{id}", handler.Get)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "Courier not found")
}

func TestGetMany_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	couriers := []model.Courier{
		{ID: 1, Name: "John", Phone: "+71234567890", Status: "active", TransportType: "bike"},
		{ID: 2, Name: "Alice", Phone: "+79876543210", Status: "available", TransportType: "car"},
	}
	mockUseCase.EXPECT().GetCouriers(gomock.Any()).Return(couriers, nil)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	r := chi.NewRouter()
	r.Get("/couriers", handler.GetMany)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var got []model.Courier
	err := json.Unmarshal(rr.Body.Bytes(), &got)
	assert.NoError(t, err)
	assert.Equal(t, couriers, got)
}

func TestGetMany_Error(t *testing.T) {
    ctrl := gomock.NewController(t)
    mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
    handler := courier.NewCourierController(mockUseCase)
    mockUseCase.EXPECT().GetCouriers(gomock.Any()).Return([]model.Courier{}, errors.New("db error"))

    req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
    r := chi.NewRouter()
    r.Get("/couriers", handler.GetMany)
    rr := httptest.NewRecorder()
    r.ServeHTTP(rr, req)

    assert.Equal(t, http.StatusInternalServerError, rr.Code)
    assert.JSONEq(t, `{"error": "Database error"}`, rr.Body.String())
}

func TestCreate_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	body := `{
		"name": "John Doe",
		"phone": "+79052957838",
		"status": "busy",
		"transport_type": "car"
	}`
	reqModel := &model.CourierCreateRequest{
		Name:          "John Doe",
		Phone:         "+79052957838",
		Status:        "busy",
		TransportType: "car",
	}
	mockUseCase.EXPECT().CreateCourier(gomock.Any(), reqModel).Return(10, nil)

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/courier", handler.Create)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.JSONEq(t, `{"id": 10, "message": "Courier created successfully"}`, rec.Body.String())
}

func TestCreate_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader("{invalid json"))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/courier", handler.Create)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid JSON"}`, rec.Body.String())
}

func TestCreate_MissingFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	body := `{"name": ""}`

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/courier", handler.Create)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Missing required fields"}`, rec.Body.String())
}

func TestCreate_InvalidPhone(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	body := `{"name":"John","phone":"123"}`

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/courier", handler.Create)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid phone"}`, rec.Body.String())
}

func TestCreate_ErrPhoneExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUseCase)
	body := `{"name":"John","phone":"+79052957838"}`
	reqModel := &model.CourierCreateRequest{
		Name:          "John",
		Phone:         "+79052957838",
		Status:        "available",
		TransportType: "on_foot",
	}
	mockUseCase.EXPECT().CreateCourier(gomock.Any(), reqModel).Return(0, uc.ErrPhoneExists)

	req := httptest.NewRequest(http.MethodPost, "/couriers", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/couriers", handler.Create)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.JSONEq(t, `{"error": "Courier with this phone already exists"}`, rec.Body.String())
}

func TestUpdate_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	body := `{
		"id": 5,
		"name": "John",
		"phone": "+79052957838",
		"status": "busy",
		"transport_type": "car"
	}`
	reqModel := &model.CourierUpdateRequest{
		ID:            5,
		Name:          "John",
		Phone:         "+79052957838",
		Status:        "busy",
		TransportType: "car",
	}
	mockUC.EXPECT().UpdateCourier(gomock.Any(), reqModel).Return(nil)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Put("/courier", handler.Update)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"message": "Courier updated successfully"}`, rec.Body.String())
}

func TestUpdate_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader("{bad json"))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Put("/courier", handler.Update)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid JSON"}`, rec.Body.String())
}

func TestUpdate_InvalidId(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	body := `{"id": 0, "phone": "+79052957838"}`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Put("/courier", handler.Update)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid id"}`, rec.Body.String())
}

func TestUpdate_InvalidPhone(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	body := `{"id": 5, "phone": "123"}`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Put("/courier", handler.Update)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid phone"}`, rec.Body.String())
}

func TestUpdate_ErrCourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	body := `{
		"id": 5,
		"name": "John",
		"phone": "+79052957838"
	}`
	reqModel := &model.CourierUpdateRequest{
		ID:    5,
		Name:  "John",
		Phone: "+79052957838",
	}
	mockUC.EXPECT().UpdateCourier(gomock.Any(), reqModel).Return(uc.ErrCourierNotFound)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Put("/courier", handler.Update)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"error": "Courier not found"}`, rec.Body.String())
}

func TestUpdate_ErrPhoneExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	body := `{
		"id": 5,
		"name": "John",
		"phone": "+79052957838"
	}`
	reqModel := &model.CourierUpdateRequest{
		ID:    5,
		Name:  "John",
		Phone: "+79052957838",
	}
	mockUC.EXPECT().UpdateCourier(gomock.Any(), reqModel).Return(uc.ErrPhoneExists)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Put("/courier", handler.Update)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.JSONEq(t, `{"error": "Courier with this phone already exists"}`, rec.Body.String())
}

func TestDelete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	mockUC.EXPECT().DeleteCourier(gomock.Any(), 10).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/courier/10", nil)
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Delete("/courier/{id}", handler.Delete)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"message": "Profile deleted successfully"}`, rec.Body.String())
}

func TestDelete_InvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)

	req := httptest.NewRequest(http.MethodDelete, "/courier/abc", nil)
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Delete("/courier/{id}", handler.Delete)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid Profile ID"}`, rec.Body.String())
}

func TestDelete_ErrCourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockCourierUseCase(ctrl)
	handler := courier.NewCourierController(mockUC)
	mockUC.EXPECT().DeleteCourier(gomock.Any(), 7).Return(uc.ErrCourierNotFound)

	req := httptest.NewRequest(http.MethodDelete, "/courier/7", nil)
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Delete("/courier/{id}", handler.Delete)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"error": "Courier not found"}`, rec.Body.String())
}