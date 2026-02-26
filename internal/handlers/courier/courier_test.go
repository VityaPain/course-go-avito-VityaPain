package courier_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	courier "service-courier/internal/handlers/courier"
	mock_uc "service-courier/internal/handlers/courier/mocks"
	model "service-courier/internal/model/courier"
	uc "service-courier/internal/usecase/courier"
)

func TestGetCourierHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type mockBehavior func(u *mock_uc.MockCourierUseCase, id int)
	tests := []struct {
		name            string
		inputID         int
		mockBehavior    mockBehavior
		expectedCode    int
		expectedBody    string
		expectedCourier *model.Courier
	}{
		{
			name:    "Success",
			inputID: 1,
			mockBehavior: func(u *mock_uc.MockCourierUseCase, id int) {
				courier := &model.Courier{
					ID:            1,
					Name:          "Витя Заблоцкий",
					Phone:         "+79052957838",
					Status:        "available",
					TransportType: "car",
				}
				u.EXPECT().GetCourier(gomock.Any(), id).Return(courier, nil)
			},
			expectedCode: http.StatusOK,
			expectedCourier: &model.Courier{
				ID:            1,
				Name:          "Витя Заблоцкий",
				Phone:         "+79052957838",
				Status:        "available",
				TransportType: "car",
			},
		},
		{
			name:    "DatabaseError",
			inputID: 1,
			mockBehavior: func(u *mock_uc.MockCourierUseCase, id int) {
				u.EXPECT().GetCourier(gomock.Any(), id).Return(nil, errors.New("db error"))
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: "Database error",
		},
		{
			name:    "CourierNotFound",
			inputID: 42,
			mockBehavior: func(u *mock_uc.MockCourierUseCase, id int) {
				u.EXPECT().GetCourier(gomock.Any(), id).Return(nil, uc.ErrCourierNotFound)
			},
			expectedCode: http.StatusNotFound,
			expectedBody: "Courier not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
			handler := courier.NewCourierController(mockUseCase)

			tt.mockBehavior(mockUseCase, tt.inputID)

			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/courier/%d", tt.inputID), nil)
			r := chi.NewRouter()
			r.Get("/courier/{id}", handler.Get)
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedCode, rr.Code)

			if tt.expectedCourier != nil {
				var got model.Courier
				err := json.Unmarshal(rr.Body.Bytes(), &got)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedCourier, &got)
			} else if tt.expectedBody != "" {
				assert.Contains(t, rr.Body.String(), tt.expectedBody)
			}
		})
	}
}

func TestGetManyHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type mockBehavior func(u *mock_uc.MockCourierUseCase)

	tests := []struct {
		name             string
		mockBehavior     mockBehavior
		expectedCode     int
		expectedBody     string
		expectedCouriers []model.Courier
	}{
		{
			name: "Success",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				couriers := []model.Courier{
					{ID: 1, Name: "John", Phone: "+71234567890", Status: "active", TransportType: "bike"},
					{ID: 2, Name: "Alice", Phone: "+79876543210", Status: "available", TransportType: "car"},
				}
				u.EXPECT().GetCouriers(gomock.Any()).Return(couriers, nil)
			},
			expectedCode: http.StatusOK,
			expectedCouriers: []model.Courier{
				{ID: 1, Name: "John", Phone: "+71234567890", Status: "active", TransportType: "bike"},
				{ID: 2, Name: "Alice", Phone: "+79876543210", Status: "available", TransportType: "car"},
			},
		},
		{
			name: "DatabaseError",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				u.EXPECT().GetCouriers(gomock.Any()).Return([]model.Courier{}, errors.New("db error"))
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"error": "Database error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
			handler := courier.NewCourierController(mockUseCase)

			tt.mockBehavior(mockUseCase)

			req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
			r := chi.NewRouter()
			r.Get("/couriers", handler.GetMany)
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedCode, rr.Code)

			if tt.expectedCouriers != nil {
				var got []model.Courier
				err := json.Unmarshal(rr.Body.Bytes(), &got)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedCouriers, got)
			} else if tt.expectedBody != "" {
				assert.JSONEq(t, tt.expectedBody, rr.Body.String())
			}
		})
	}
}

func TestCreateCourierHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type testCase struct {
		name         string
		requestBody  string
		mockBehavior func(u *mock_uc.MockCourierUseCase)
		expectedCode int
		expectedBody string
	}

	tests := []testCase{
		{
			name: "Success",
			requestBody: `{
				"name": "Витя Заблоцкий",
				"phone": "+79052957838",
				"status": "busy",
				"transport_type": "car"
			}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				reqModel := &model.CourierCreateRequest{
					Name:          "Витя Заблоцкий",
					Phone:         "+79052957838",
					Status:        model.BusyStatus,
					TransportType: "car",
				}
				u.EXPECT().CreateCourier(gomock.Any(), reqModel).Return(10, nil)
			},
			expectedCode: http.StatusCreated,
			expectedBody: `{"id": 10, "message": "Courier created successfully"}`,
		},
		{
			name:        "InvalidJSON",
			requestBody: "{invalid json",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Invalid JSON"}`,
		},
		{
			name:        "MissingFields",
			requestBody: `{"name": ""}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Missing required fields"}`,
		},
		{
			name:        "InvalidPhone",
			requestBody: `{"name":"John","phone":"123"}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Invalid phone"}`,
		},
		{
			name:        "ErrPhoneExists",
			requestBody: `{"name":"Витя","phone":"+79052957838"}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				reqModel := &model.CourierCreateRequest{
					Name:          "Витя",
					Phone:         "+79052957838",
					Status:        "available",
					TransportType: "on_foot",
				}
				u.EXPECT().CreateCourier(gomock.Any(), reqModel).Return(0, uc.ErrPhoneExists)
			},
			expectedCode: http.StatusConflict,
			expectedBody: `{"error": "Courier with this phone already exists"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUseCase := mock_uc.NewMockCourierUseCase(ctrl)
			handler := courier.NewCourierController(mockUseCase)

			tt.mockBehavior(mockUseCase)

			req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(tt.requestBody))
			rec := httptest.NewRecorder()
			r := chi.NewRouter()
			r.Post("/courier", handler.Create)
			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedCode, rec.Code)
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}

func TestUpdateCourierHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type testCase struct {
		name         string
		requestBody  string
		mockBehavior func(u *mock_uc.MockCourierUseCase)
		expectedCode int
		expectedBody string
	}

	tests := []testCase{
		{
			name: "Success",
			requestBody: `{
				"id": 5,
				"name": "Витя Заблоцкий",
				"phone": "+79052957838",
				"status": "busy",
				"transport_type": "car"
			}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				reqModel := &model.CourierUpdateRequest{
					ID:            5,
					Name:          "Витя Заблоцкий",
					Phone:         "+79052957838",
					Status:        model.BusyStatus,
					TransportType: "car",
				}
				u.EXPECT().UpdateCourier(gomock.Any(), reqModel).Return(nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: `{"message": "Courier updated successfully"}`,
		},
		{
			name:        "InvalidJSON",
			requestBody: "{bad json",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Invalid JSON"}`,
		},
		{
			name:        "InvalidId",
			requestBody: `{"id": 0, "phone": "+79052957838"}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Invalid id"}`,
		},
		{
			name:        "InvalidPhone",
			requestBody: `{"id": 5, "phone": "123"}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Invalid phone"}`,
		},
		{
			name: "ErrCourierNotFound",
			requestBody: `{
				"id": 5,
				"name": "Витя Заблоцкий",
				"phone": "+79052957838"
			}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				reqModel := &model.CourierUpdateRequest{
					ID:    5,
					Name:  "Витя Заблоцкий",
					Phone: "+79052957838",
				}
				u.EXPECT().UpdateCourier(gomock.Any(), reqModel).Return(uc.ErrCourierNotFound)
			},
			expectedCode: http.StatusNotFound,
			expectedBody: `{"error": "Courier not found"}`,
		},
		{
			name: "ErrPhoneExists",
			requestBody: `{
				"id": 5,
				"name": "Витя Заблоцкий",
				"phone": "+79052957838"
			}`,
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				reqModel := &model.CourierUpdateRequest{
					ID:    5,
					Name:  "Витя Заблоцкий",
					Phone: "+79052957838",
				}
				u.EXPECT().UpdateCourier(gomock.Any(), reqModel).Return(uc.ErrPhoneExists)
			},
			expectedCode: http.StatusConflict,
			expectedBody: `{"error": "Courier with this phone already exists"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUC := mock_uc.NewMockCourierUseCase(ctrl)
			handler := courier.NewCourierController(mockUC)

			tt.mockBehavior(mockUC)

			req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(tt.requestBody))
			rec := httptest.NewRecorder()
			r := chi.NewRouter()
			r.Put("/courier", handler.Update)
			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedCode, rec.Code)
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}

func TestDeleteCourierHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type testCase struct {
		name         string
		url          string
		mockBehavior func(u *mock_uc.MockCourierUseCase)
		expectedCode int
		expectedBody string
	}

	tests := []testCase{
		{
			name: "Success",
			url:  "/courier/10",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				u.EXPECT().DeleteCourier(gomock.Any(), 10).Return(nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: `{"message": "Profile deleted successfully"}`,
		},
		{
			name: "InvalidID",
			url:  "/courier/abc",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
			},
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error": "Invalid Profile ID"}`,
		},
		{
			name: "ErrCourierNotFound",
			url:  "/courier/7",
			mockBehavior: func(u *mock_uc.MockCourierUseCase) {
				u.EXPECT().DeleteCourier(gomock.Any(), 7).Return(uc.ErrCourierNotFound)
			},
			expectedCode: http.StatusNotFound,
			expectedBody: `{"error": "Courier not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUC := mock_uc.NewMockCourierUseCase(ctrl)
			handler := courier.NewCourierController(mockUC)

			tt.mockBehavior(mockUC)

			req := httptest.NewRequest(http.MethodDelete, tt.url, nil)
			rec := httptest.NewRecorder()
			r := chi.NewRouter()
			r.Delete("/courier/{id}", handler.Delete)
			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedCode, rec.Code)
			assert.JSONEq(t, tt.expectedBody, rec.Body.String())
		})
	}
}
