package courier

import (
	"context"
	"errors"

	"service-courier/internal/model"
	"service-courier/internal/repository"
)

type CourierUseCase struct {
	repository courierRepository
}

func NewCourierUseCase(repository courierRepository) *CourierUseCase {
	return &CourierUseCase{repository: repository}
}

// GetCourier возвращает данные курьера по id
func (u *CourierUseCase) GetCourier(ctx context.Context, id int) (*model.Courier, error) {
	courierDB, err := u.repository.GetOneById(ctx, id)

	if err != nil {
		if errors.Is(err, repository.ErrCourierNotFound) {
			return nil, ErrCourierNotFound
		}
		return nil, err
	}

	courier := &model.Courier{
		ID: courierDB.ID,
		Name: courierDB.Name,
		Phone: courierDB.Phone,
		Status: courierDB.Status,
	}

	return courier, nil
}

// GetСouriers возвращает всех курьеров
func (u *CourierUseCase) GetCouriers(ctx context.Context) ([]model.Courier, error) {
	couriersDB, err := u.repository.GetAll(ctx)
	if err != nil {
		return nil, err
	}


	var couriers []model.Courier
	for _, courierDB := range couriersDB {
		courier := model.Courier{
			ID: courierDB.ID,
			Name: courierDB.Name,
			Phone: courierDB.Phone,
			Status: courierDB.Status,
		}
		couriers = append(couriers, courier)
	}

	if couriers == nil {
		couriers = []model.Courier{}
	}

	return couriers, nil
}

// CreateCourier создает нового курьера
func (u *CourierUseCase) CreateCourier(ctx context.Context, req *model.CourierCreateRequest) (int, error) {
	profileDB := &model.CourierDB{
		Name: req.Name,
		Phone: req.Phone,
		Status: req.Status,
	}
	id, err := u.repository.Create(ctx, profileDB)

	if err != nil {
		if errors.Is(err, repository.ErrPhoneExists) {
			return 0, ErrPhoneExists
		}
		return 0, err
	}

	return id, nil
}

// UpdateCourier обновляет данные курьера
func (u *CourierUseCase) UpdateCourier(ctx context.Context, req *model.CourierUpdateRequest) error {
	courier := &model.CourierDB{
		ID: req.ID,
		Name: req.Name,
		Phone: req.Phone,
		Status: req.Status,
	}

	err := u.repository.Update(ctx, courier)

	if err != nil {
		switch {
			case errors.Is(err, repository.ErrCourierNotFound):
				return ErrCourierNotFound
			case errors.Is(err, repository.ErrPhoneExists):
				return ErrPhoneExists
			default:
				return err
		}
	}

	return nil
}

// DeleteCourier удаляет курьера
func (u *CourierUseCase) DeleteCourier(ctx context.Context, id int) error {
	err := u.repository.Delete(ctx, id)

	if err != nil {
		if errors.Is(err, repository.ErrCourierNotFound) {
			return ErrCourierNotFound
		}
		return err
	}

	return nil
}