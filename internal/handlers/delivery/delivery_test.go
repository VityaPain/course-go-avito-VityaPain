package delivery_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"service-courier/internal/handlers/delivery"
	mock_uc "service-courier/internal/handlers/delivery/mocks"
	model "service-courier/internal/model/delivery"
	uc "service-courier/internal/usecase/delivery"
)

func TestAssignCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)
	body := `{
		"order_id": "ORDER123"
	}`
	reqModel := &model.DeliveryRequest{
		OrderId: "ORDER123",
	}
	deadline, _ := time.Parse(time.RFC3339, "2025-12-01T12:00:00Z")
	respModel := &model.Delivery{
		CourierId:        10,
		OrderId:          "ORDER123",
		TransportType:    model.TransportCar,
		DeliveryDeadline: deadline,
	}
	mockUC.EXPECT().AssignCourier(gomock.Any(), reqModel).Return(respModel, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/assign", handler.AssignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	expected := `{
		"courier_id": 10,
		"order_id": "ORDER123",
		"transport_type": "car",
		"delivery_deadline": "2025-12-01T12:00:00Z"
	}`
	assert.JSONEq(t, expected, rec.Body.String())
}

func TestAssignCourier_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)

	body := `{ bad json }`
	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/assign", handler.AssignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid JSON"}`, rec.Body.String())
}

func TestAssignCourier_MissingOrderId(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)
	body := `{"order_id": ""}`

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/assign", handler.AssignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Missing required fields"}`, rec.Body.String())
}

func TestAssignCourier_ErrOrderExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)
	body := `{"order_id": "ORDER1"}`
	reqModel := &model.DeliveryRequest{OrderId: "ORDER1"}
	mockUC.EXPECT().AssignCourier(gomock.Any(), reqModel).Return(nil, uc.ErrOrderExists)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/assign", handler.AssignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Order already exists"}`, rec.Body.String())
}

func TestAssignCourier_ErrFreeCourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)
	body := `{"order_id": "ORDER1"}`
	reqModel := &model.DeliveryRequest{OrderId: "ORDER1"}
	mockUC.EXPECT().AssignCourier(gomock.Any(), reqModel).Return(nil, uc.ErrFreeCourierNotFound)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/assign", handler.AssignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.JSONEq(t, `{"error": "Free courier not found"}`, rec.Body.String())
}

func TestUnassignCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)

	body := `{
		"order_id": "ORDER1"
	}`

	reqModel := &model.DeliveryRequest{
		OrderId: "ORDER1",
	}

	respModel := &model.UnassignCourierResponce{
		CourierId: 20,
		OrderId:   "ORDER1",
	}

	mockUC.EXPECT().UnassignCourier(gomock.Any(), reqModel).Return(respModel, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/unassign", handler.UnassignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	expected := `{
		"courier_id": 20,
		"order_id": "ORDER1",
		"status": "unassigned"
	}`
	assert.JSONEq(t, expected, rec.Body.String())
}

func TestUnassignCourier_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)
	body := `{ bad json }`

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/unassign", handler.UnassignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Invalid JSON"}`, rec.Body.String())
}

func TestUnassignCourier_MissingOrderId(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)

	body := `{ }`
	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	rec := httptest.NewRecorder()
	r := chi.NewRouter()
	r.Post("/delivery/unassign", handler.UnassignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"error": "Missing required fields"}`, rec.Body.String())
}

func TestUnassignCourier_ErrDeliveryNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockUC := mock_uc.NewMockDeliveryUseCase(ctrl)
	handler := delivery.NewDeliveryController(mockUC)

	body := `{"order_id": "ORDER999"}`

	reqModel := &model.DeliveryRequest{
		OrderId: "ORDER999",
	}

	mockUC.EXPECT().UnassignCourier(gomock.Any(), reqModel).Return(nil, uc.ErrDeliveryNotFound)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(body))
	rec := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Post("/delivery/unassign", handler.UnassignCourier)
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"error": "Delivery not found"}`, rec.Body.String())
}
