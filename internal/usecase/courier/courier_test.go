package courier_test

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	model "service-courier/internal/model/courier"
	constants "service-courier/internal/model/delivery"
	"service-courier/internal/repository/courier"
	uc "service-courier/internal/usecase/courier"
	"service-courier/internal/usecase/courier/mocks"
)

var (
	courier1 = &model.CourierDB{
		Name:          "Илья Коробкин",
		Phone:         "+79052227733",
		Status:        model.BusyStatus,
		TransportType: constants.TransportCar,
	}
	courier2 = &model.CourierDB{
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: constants.TransportOnFoot,
	}
	couriers = []model.CourierDB{*courier1, *courier2}
)

func TestGetCourier(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(r *mocks.MockCourierRepository)

	tests := []struct {
		name          string
		inputID       int
		mockBehavior  mockBehavior
		expected      *model.Courier
		expectedError error
	}{
		{
			name:    "Success",
			inputID: 1,
			mockBehavior: func(r *mocks.MockCourierRepository) {
				r.EXPECT().
					GetOneById(gomock.Any(), 1).
					Return(courier1, nil)
			},
			expected: &model.Courier{
				ID:            courier1.ID,
				Name:          courier1.Name,
				Phone:         courier1.Phone,
				Status:        courier1.Status,
				TransportType: courier1.TransportType,
			},
			expectedError: nil,
		},
		{
			name:    "ErrCourierNotFound",
			inputID: 1,
			mockBehavior: func(r *mocks.MockCourierRepository) {
				r.EXPECT().
					GetOneById(ctx, 1).
					Return(nil, courier.ErrCourierNotFound)
			},
			expected:      nil,
			expectedError: uc.ErrCourierNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockCourierRepository(ctrl)
			s := uc.NewCourierUseCase(mockRepo)

			tt.mockBehavior(mockRepo)

			c, err := s.GetCourier(ctx, tt.inputID)

			if tt.expectedError != nil {
				assert.Nil(t, c)
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, c)
			}
		})
	}
}

func TestGetCouriers(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(r *mocks.MockCourierRepository)

	tests := []struct {
		name          string
		mockBehavior  mockBehavior
		expected      []model.Courier
		expectedError error
	}{
		{
			name: "Success",
			mockBehavior: func(r *mocks.MockCourierRepository) {
				r.EXPECT().
					GetAll(gomock.Any()).
					Return(couriers, nil)
			},
			expected: func() []model.Courier {
				var out []model.Courier
				for _, courierDB := range couriers {
					out = append(out, model.Courier{
						ID:            courierDB.ID,
						Name:          courierDB.Name,
						Phone:         courierDB.Phone,
						Status:        courierDB.Status,
						TransportType: courierDB.TransportType,
					})
				}
				return out
			}(),
			expectedError: nil,
		},
		{
			name: "Empty",
			mockBehavior: func(r *mocks.MockCourierRepository) {
				r.EXPECT().
					GetAll(gomock.Any()).
					Return(nil, nil)
			},
			expected:      []model.Courier{},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockCourierRepository(ctrl)
			s := uc.NewCourierUseCase(mockRepo)

			tt.mockBehavior(mockRepo)

			c, err := s.GetCouriers(ctx)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
				assert.Nil(t, c)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, c)
			}
		})
	}
}

func TestCreateCourier(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(r *mocks.MockCourierRepository, req *model.CourierCreateRequest)

	tests := []struct {
		name          string
		input         *model.CourierCreateRequest
		mockBehavior  mockBehavior
		expectedID    int
		expectedError error
	}{
		{
			name: "Success",
			input: &model.CourierCreateRequest{
				Name:          courier1.Name,
				Phone:         courier1.Phone,
				Status:        courier1.Status,
				TransportType: courier1.TransportType,
			},
			mockBehavior: func(r *mocks.MockCourierRepository, req *model.CourierCreateRequest) {
				// convert request to DB model (как в проде)
				r.EXPECT().
					Create(ctx, courier1).
					Return(1, nil)
			},
			expectedID:    1,
			expectedError: nil,
		},
		{
			name: "ErrPhoneExists",
			input: &model.CourierCreateRequest{
				Name:          courier1.Name,
				Phone:         courier1.Phone,
				Status:        courier1.Status,
				TransportType: courier1.TransportType,
			},
			mockBehavior: func(r *mocks.MockCourierRepository, req *model.CourierCreateRequest) {
				r.EXPECT().
					Create(ctx, gomock.Any()).
					Return(0, courier.ErrPhoneExists)
			},
			expectedID:    0,
			expectedError: uc.ErrPhoneExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockCourierRepository(ctrl)
			s := uc.NewCourierUseCase(mockRepo)

			tt.mockBehavior(mockRepo, tt.input)

			id, err := s.CreateCourier(ctx, tt.input)

			if tt.expectedError != nil {
				assert.Equal(t, 0, id)
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, id)
			}
		})
	}
}

func TestUpdateCourier(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(r *mocks.MockCourierRepository, req *model.CourierUpdateRequest)

	tests := []struct {
		name          string
		input         *model.CourierUpdateRequest
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name: "Success",
			input: &model.CourierUpdateRequest{
				ID:            courier1.ID,
				Name:          courier1.Name,
				Phone:         courier1.Phone,
				Status:        courier1.Status,
				TransportType: courier1.TransportType,
			},
			mockBehavior: func(r *mocks.MockCourierRepository, req *model.CourierUpdateRequest) {
				r.EXPECT().
					Update(gomock.Any(), courier1).
					Return(nil)
			},
			expectedError: nil,
		},
		{
			name: "ErrCourierNotFound",
			input: &model.CourierUpdateRequest{
				ID:            courier1.ID,
				Name:          courier1.Name,
				Phone:         courier1.Phone,
				Status:        courier1.Status,
				TransportType: courier1.TransportType,
			},
			mockBehavior: func(r *mocks.MockCourierRepository, req *model.CourierUpdateRequest) {
				r.EXPECT().
					Update(gomock.Any(), courier1).
					Return(courier.ErrCourierNotFound)
			},
			expectedError: uc.ErrCourierNotFound,
		},
		{
			name: "ErrPhoneExists",
			input: &model.CourierUpdateRequest{
				ID:            courier1.ID,
				Name:          courier1.Name,
				Phone:         courier1.Phone,
				Status:        courier1.Status,
				TransportType: courier1.TransportType,
			},
			mockBehavior: func(r *mocks.MockCourierRepository, req *model.CourierUpdateRequest) {
				r.EXPECT().
					Update(gomock.Any(), courier1).
					Return(courier.ErrPhoneExists)
			},
			expectedError: uc.ErrPhoneExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockCourierRepository(ctrl)
			s := uc.NewCourierUseCase(mockRepo)

			tt.mockBehavior(mockRepo, tt.input)

			err := s.UpdateCourier(ctx, tt.input)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestDeleteCourier(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(r *mocks.MockCourierRepository, id int)

	tests := []struct {
		name          string
		inputID       int
		mockBehavior  mockBehavior
		expectedError error
	}{
		{
			name:    "Success",
			inputID: 1,
			mockBehavior: func(r *mocks.MockCourierRepository, id int) {
				r.EXPECT().
					Delete(gomock.Any(), id).
					Return(nil)
			},
			expectedError: nil,
		},
		{
			name:    "ErrCourierNotFound",
			inputID: 1,
			mockBehavior: func(r *mocks.MockCourierRepository, id int) {
				r.EXPECT().
					Delete(gomock.Any(), id).
					Return(courier.ErrCourierNotFound)
			},
			expectedError: uc.ErrCourierNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockCourierRepository(ctrl)
			s := uc.NewCourierUseCase(mockRepo)

			tt.mockBehavior(mockRepo, tt.inputID)

			err := s.DeleteCourier(ctx, tt.inputID)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
