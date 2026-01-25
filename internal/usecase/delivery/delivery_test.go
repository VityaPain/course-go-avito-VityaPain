package delivery_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	model "service-courier/internal/model/courier"
	"service-courier/internal/model/delivery"
	ucDelivery "service-courier/internal/usecase/delivery"
	"service-courier/internal/usecase/delivery/mocks"
)

var courier1 = &model.CourierDB{
	ID:            1,
	Name:          "Илья Коробкин",
	Phone:         "+79052227733",
	Status:        model.AvailableStatus,
	TransportType: "car",
}

func TestAssignCourier(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager)

	tests := []struct {
		name          string
		req           *delivery.DeliveryRequest
		mockBehavior  mockBehavior
		expectedError error
		expectedID    int
	}{
		{
			name: "success",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				courierRepo.EXPECT().GetFree(ctx).Return(courier1, nil)

				tm.EXPECT().InTransaction(ctx, nil, gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts interface{}, fn func(context.Context) error) error {
						deliveryDB := &delivery.DeliveryDB{
							ID:               0,
							OrderId:          "order123",
							CourierId:        courier1.ID,
							AssignedAt:       time.Now(),
							DeliveryDeadline: time.Now().Add(1 * time.Hour),
						}

						deliveryRepo.EXPECT().Assign(ctx, gomock.Any()).Return(deliveryDB, nil)
						courierRepo.EXPECT().UpdateStatus(ctx, []int{courier1.ID}, string(model.BusyStatus)).Return(nil)

						return fn(ctx)
					},
				)
			},
			expectedError: nil,
			expectedID:    0,
		},
		{
			name: "no free courier",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				courierRepo.EXPECT().GetFree(ctx).Return(nil, ucDelivery.ErrFreeCourierNotFound)
			},
			expectedError: ucDelivery.ErrFreeCourierNotFound,
		},
		{
			name: "error on GetFree",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				courierRepo.EXPECT().GetFree(ctx).Return(nil, errors.New("db error"))
			},
			expectedError: errors.New("db error"),
		},
		{
			name: "error on UpdateStatus",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				courierRepo.EXPECT().GetFree(ctx).Return(courier1, nil)

				tm.EXPECT().InTransaction(ctx, nil, gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts interface{}, fn func(context.Context) error) error {
						deliveryDB := &delivery.DeliveryDB{
							ID:        1,
							OrderId:   "order123",
							CourierId: courier1.ID,
						}

						deliveryRepo.EXPECT().Assign(ctx, gomock.Any()).Return(deliveryDB, nil)

						courierRepo.EXPECT().UpdateStatus(ctx, []int{courier1.ID}, string(model.BusyStatus)).Return(errors.New("update error"))

						return fn(ctx)
					},
				)
			},
			expectedError: errors.New("update error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDeliveryRepo := mocks.NewMockdeliveryRepository(ctrl)
			mockCourierRepo := mocks.NewMockсourierRepository(ctrl)
			mockTxManager := mocks.NewMocktxManager(ctrl)

			uc := ucDelivery.NewDeliveryUseCase(mockDeliveryRepo, mockCourierRepo, mockTxManager)

			if tt.mockBehavior != nil {
				tt.mockBehavior(mockDeliveryRepo, mockCourierRepo, mockTxManager)
			}

			res, err := uc.AssignCourier(ctx, tt.req)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, res.ID)
			}
		})
	}
}

func TestUnassignCourier(t *testing.T) {
	ctx := context.Background()

	type mockBehavior func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager)

	tests := []struct {
		name          string
		req           *delivery.DeliveryRequest
		mockBehavior  mockBehavior
		expectedError error
		expectedRes   *delivery.UnassignCourierResponce
	}{
		{
			name: "success",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				tm.EXPECT().InTransaction(ctx, nil, gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts interface{}, fn func(context.Context) error) error {
						dbRes := &delivery.UnassignCourierResponce{
							CourierId: 1,
							OrderId:   "order123",
						}

						deliveryRepo.EXPECT().Unassign(ctx, "order123").Return(dbRes, nil)
						courierRepo.EXPECT().UpdateStatus(ctx, []int{dbRes.CourierId}, string(model.AvailableStatus)).Return(nil)

						return fn(ctx)
					},
				)
			},
			expectedError: nil,
			expectedRes: &delivery.UnassignCourierResponce{
				CourierId: 1,
				OrderId:   "order123",
			},
		},
		{
			name: "error in transaction",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				tm.EXPECT().InTransaction(ctx, nil, gomock.Any()).Return(errors.New("tx error"))
			},
			expectedError: errors.New("tx error"),
			expectedRes:   nil,
		},
		{
			name: "error on Unassign",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				tm.EXPECT().InTransaction(ctx, nil, gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts interface{}, fn func(context.Context) error) error {
						deliveryRepo.EXPECT().Unassign(ctx, "order123").Return(nil, errors.New("unassign error"))
						return fn(ctx)
					},
				)
			},
			expectedError: errors.New("unassign error"),
			expectedRes:   nil,
		},
		{
			name: "error on UpdateStatus",
			req:  &delivery.DeliveryRequest{OrderId: "order123"},
			mockBehavior: func(deliveryRepo *mocks.MockdeliveryRepository, courierRepo *mocks.MockсourierRepository, tm *mocks.MocktxManager) {
				tm.EXPECT().InTransaction(ctx, nil, gomock.Any()).DoAndReturn(
					func(ctx context.Context, opts interface{}, fn func(context.Context) error) error {
						dbRes := &delivery.UnassignCourierResponce{
							CourierId: 1,
							OrderId:   "order123",
						}

						deliveryRepo.EXPECT().Unassign(ctx, "order123").Return(dbRes, nil)
						courierRepo.EXPECT().UpdateStatus(ctx, []int{dbRes.CourierId}, string(model.AvailableStatus)).Return(errors.New("update error"))

						return fn(ctx)
					},
				)
			},
			expectedError: errors.New("update error"),
			expectedRes:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockDeliveryRepo := mocks.NewMockdeliveryRepository(ctrl)
			mockCourierRepo := mocks.NewMockсourierRepository(ctrl)
			mockTxManager := mocks.NewMocktxManager(ctrl)

			uc := ucDelivery.NewDeliveryUseCase(mockDeliveryRepo, mockCourierRepo, mockTxManager)

			if tt.mockBehavior != nil {
				tt.mockBehavior(mockDeliveryRepo, mockCourierRepo, mockTxManager)
			}

			res, err := uc.UnassignCourier(ctx, tt.req)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRes, res)
			}
		})
	}
}
