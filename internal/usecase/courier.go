package usecase

import (
	"context"
	"errors"
	"regexp"

	"service-courier/internal/model"
	"service-courier/internal/repository"
)

type CourierUseCase struct {
	repository CourierRepository
}

func NewCourierUseCase(repository CourierRepository) *CourierUseCase {
	return &CourierUseCase{repository: repository}
}

func validatePhone(phone string) error {
	re := regexp.MustCompile(`^\+7\d{10}$`)
	if !re.MatchString(phone) {
		return ErrInvalidPhone
	}
	return nil
}

// GetCourier возвращает данные курьера по id
func (u *CourierUseCase) GetCourier(ctx context.Context, id int) (*model.Сourier, error) {
	courierDB, err := u.repository.GetOneById(ctx, id)

	if err != nil {
		if errors.Is(err, repository.ErrCourierNotFound) {
			return nil, ErrCourierNotFound
		}
		return nil, err
	}

	courier := &model.Сourier{
		ID: courierDB.ID,
		Name: courierDB.Name,
		Phone: courierDB.Phone,
		Status: courierDB.Status,
	}

	return courier, nil
}

// GetСouriers возвращает всех курьеров
func (u *CourierUseCase) GetСouriers(ctx context.Context) ([]model.Сourier, error) {
	couriersDB, err := u.repository.GetAll(ctx)
	if err != nil {
		return nil, err
	}


	var couriers []model.Сourier
	for _, courierDB := range couriersDB {
		courier := model.Сourier{
			ID: courierDB.ID,
			Name: courierDB.Name,
			Phone: courierDB.Phone,
			Status: courierDB.Status,
		}
		couriers = append(couriers, courier)
	}

	if couriers == nil {
		couriers = []model.Сourier{}
	}

	return couriers, nil
}

// CreateCourier создает нового курьера
func (u *CourierUseCase) CreateCourier(ctx context.Context, req *model.CourierCreateRequest) (int, error) {
	if req.Name == "" || req.Phone == "" || req.Status == "" {
		return 0, ErrMissingRequiredFields
	}

	if err := validatePhone(req.Phone); err != nil {
		return 0, ErrInvalidPhone
	}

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
	if req.ID == 0 {
		return ErrInvalidID
	}

	if req.Phone != nil {
		if err := validatePhone(*req.Phone); err != nil {
			return ErrInvalidPhone
		}
	}

	err := u.repository.Update(ctx, req)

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