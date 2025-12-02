package courier

import (
	"context"
	"errors"
	"log"
	"time"

	model "service-courier/internal/model/courier"
	"service-courier/internal/repository/courier"
)

type CourierUseCase struct {
	repository CourierRepository
}

func NewCourierUseCase(repository CourierRepository) *CourierUseCase {
	return &CourierUseCase{repository: repository}
}

// GetCourier возвращает данные курьера по id
func (u *CourierUseCase) GetCourier(ctx context.Context, id int) (*model.Courier, error) {
	courierDB, err := u.repository.GetOneById(ctx, id)

	if err != nil {
		if errors.Is(err, courier.ErrCourierNotFound) {
			return nil, ErrCourierNotFound
		}
		return nil, err
	}

	courier := &model.Courier{
		ID: courierDB.ID,
		Name: courierDB.Name,
		Phone: courierDB.Phone,
		Status: courierDB.Status,
		TransportType: courierDB.TransportType,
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
			TransportType: courierDB.TransportType,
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
		TransportType: req.TransportType,
	}
	id, err := u.repository.Create(ctx, profileDB)

	if err != nil {
		if errors.Is(err, courier.ErrPhoneExists) {
			return 0, ErrPhoneExists
		}
		return 0, err
	}

	return id, nil
}

// UpdateCourier обновляет данные курьера
func (u *CourierUseCase) UpdateCourier(ctx context.Context, req *model.CourierUpdateRequest) error {
	c := &model.CourierDB{
		ID: req.ID,
		Name: req.Name,
		Phone: req.Phone,
		Status: req.Status,
		TransportType: req.TransportType,
	}

	err := u.repository.Update(ctx, c)

	if err != nil {
		switch {
			case errors.Is(err, courier.ErrCourierNotFound):
				return ErrCourierNotFound
			case errors.Is(err, courier.ErrPhoneExists):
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
		if errors.Is(err, courier.ErrCourierNotFound) {
			return ErrCourierNotFound
		}
		return err
	}

	return nil
}

// StartAutoReleaseExpired запускает фоновую задачу для освобождения курьеров
func (u *CourierUseCase) StartAutoReleaseExpired(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)

    go func() {
        defer ticker.Stop()

        for {
            select {
            case <-ticker.C:
                if err := u.repository.ReleaseExpired(ctx); err != nil {
                    log.Printf("failed to release expired couriers: %v", err)
                }
            case <-ctx.Done():
                log.Println("auto-release stopped")
                return
            }
        }
    }()
}