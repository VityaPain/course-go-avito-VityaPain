package courier_test

import (
	"context"
	model "service-courier/internal/model/courier"
	"service-courier/internal/repository/courier"
	"service-courier/internal/usecase/courier/mocks"
	"testing"

	uc "service-courier/internal/usecase/courier"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var (
	courier1 = &model.CourierDB{
		Name:          "Илья Коробкин",
		Phone:         "+79052227733",
		Status:        "busy",
		TransportType: "car",
	}
	courier2 = &model.CourierDB{
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        "available",
		TransportType: "on_foot",
	}
	couriers = []model.CourierDB{*courier1, *courier2}
)

func TestGetCourier_Success(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().GetOneById(gomock.Any(), 1).Return(courier1, nil)

	expectedCourier := &model.Courier{
		ID: courier1.ID,
		Name: courier1.Name,
		Phone: courier1.Phone,
		Status: courier1.Status,
		TransportType: courier1.TransportType,
	}

	c, err := s.GetCourier(ctx, 1)
	
	assert.NoError(t, err)
	assert.Equal(t, expectedCourier, c)
}

func TestGetCourier_ErrCourierNotFound(t *testing.T) {
	ctx := context.Background()

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().GetOneById(ctx, 1).Return(nil, courier.ErrCourierNotFound)

	c, err := s.GetCourier(ctx, 1)

	assert.Nil(t, c)
	assert.ErrorIs(t, err, uc.ErrCourierNotFound)
}

func TestGetCouriers_Success(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().GetAll(gomock.Any()).Return(couriers, nil)

	var expectedCouriers []model.Courier
	for _, courierDB := range couriers {
		courier := model.Courier{
			ID: courierDB.ID,
			Name: courierDB.Name,
			Phone: courierDB.Phone,
			Status: courierDB.Status,
			TransportType: courierDB.TransportType,
		}
		expectedCouriers = append(expectedCouriers, courier)
	}

	c, err := s.GetCouriers(ctx)
		
	assert.NoError(t, err)
	assert.Equal(t, expectedCouriers, c)
}

func TestGetCouriers_Empty(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().GetAll(gomock.Any()).Return(nil, nil)

	c, err := s.GetCouriers(ctx)
		
	assert.NoError(t, err)
	assert.Equal(t, []model.Courier{}, c)
}

func TestCreateCourier(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Create(ctx, courier1).Return(1, nil)

	courier := &model.CourierCreateRequest{
		Name: courier1.Name,
		Phone: courier1.Phone,
		Status: courier1.Status,
		TransportType: courier1.TransportType,
	}
	id, err := s.CreateCourier(ctx, courier)

	assert.NoError(t, err)
	assert.Equal(t, 1, id)
}

func TestCreateCourier_ErrPhoneExists(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(0, courier.ErrPhoneExists)

	courier := &model.CourierCreateRequest{
		Name: courier1.Name,
		Phone: courier1.Phone,
		Status: courier1.Status,
		TransportType: courier1.TransportType,
	}
	id, err := s.CreateCourier(ctx, courier)

	assert.Equal(t, 0, id)
	assert.ErrorIs(t, err, uc.ErrPhoneExists)

}

func TestUpdateCourier_Success(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Update(gomock.Any(), courier1).Return(nil)

	courier := &model.CourierUpdateRequest{
		ID: courier1.ID,
		Name: courier1.Name,
		Phone: courier1.Phone,
		Status: courier1.Status,
		TransportType: courier1.TransportType,
	}
	err := s.UpdateCourier(ctx, courier)

	assert.NoError(t, err)
}

func TestUpdateCourier_ErrCourierNotFound(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Update(gomock.Any(), courier1).Return(courier.ErrCourierNotFound)

	courier := &model.CourierUpdateRequest{
		ID: courier1.ID,
		Name: courier1.Name,
		Phone: courier1.Phone,
		Status: courier1.Status,
		TransportType: courier1.TransportType,
	}
	err := s.UpdateCourier(ctx, courier)

	assert.ErrorIs(t, uc.ErrCourierNotFound, err)
}

func TestUpdateCourier_ErrPhoneExists(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Update(gomock.Any(), courier1).Return(courier.ErrPhoneExists)

	courier := &model.CourierUpdateRequest{
		ID: courier1.ID,
		Name: courier1.Name,
		Phone: courier1.Phone,
		Status: courier1.Status,
		TransportType: courier1.TransportType,
	}
	err := s.UpdateCourier(ctx, courier)

	assert.ErrorIs(t, uc.ErrPhoneExists, err)
}

func TestDeleteCourier_Success(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Delete(gomock.Any(), 1).Return(nil)

	err := s.DeleteCourier(ctx, 1)

	assert.ErrorIs(t, nil, err)
}

func TestDeleteCourier_ErrCourierNotFound(t *testing.T) {
	ctx := context.Background();

	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockCourierRepository(ctrl)
	s := uc.NewCourierUseCase(mockRepo)
	mockRepo.EXPECT().Delete(gomock.Any(), 1).Return(courier.ErrCourierNotFound)

	err := s.DeleteCourier(ctx, 1)

	assert.ErrorIs(t, uc.ErrCourierNotFound, err)
}