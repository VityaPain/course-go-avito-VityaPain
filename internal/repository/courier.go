package repository

import (
	"context"
	"errors"
	"fmt"
	"service-courier/internal/model"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)


type CourierRepository struct {
	pool *pgxpool.Pool
}

func NewCourierRepository(pool *pgxpool.Pool) *CourierRepository {
	return &CourierRepository{pool: pool}
}

// GetOneById возвращает одного курьера по его ID
func (r *CourierRepository) GetOneById(ctx context.Context, id int) (*model.CourierDB, error) {
	var courier model.CourierDB
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, phone, status
		FROM couriers
		WHERE id = $1
	`, id).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&courier.Status,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourierNotFound;
		}

		return nil, fmt.Errorf("database error: %w", err)
	}

	return &courier, nil
}

// GetAll возвращает всех курьеров
func (r *CourierRepository) GetAll(ctx context.Context) ([]model.CourierDB, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, phone, status
		FROM couriers
		ORDER BY id
	`)

	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	defer rows.Close()

	var couriers []model.CourierDB
	for rows.Next() {
		var courier model.CourierDB
		err := rows.Scan(
			&courier.ID,
			&courier.Name,
			&courier.Phone,
			&courier.Status,
		)

		if err != nil {
			return nil, fmt.Errorf("error reading data: %w", err)
		}

		couriers = append(couriers, courier)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	if couriers == nil {
		couriers = []model.CourierDB{}
	}

	return couriers, nil
}

// Create создает нового курьера
func (r *CourierRepository) Create(ctx context.Context, courier *model.CourierDB) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO couriers (name, phone, status)
		VALUES ($1, $2, $3)
		RETURNING id
	`, courier.Name, courier.Phone, courier.Status).Scan(&id)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			return 0, ErrPhoneExists
		}

		return 0, fmt.Errorf("database error: %w", err)
	}

	return id, nil
}

// Update обновляет данные курьера
// func (r *CourierRepository) Update(ctx context.Context, courier *model.CourierDB) error {
// 	result, err := r.pool.Exec(ctx, `
// 		UPDATE couriers
// 		SET name = $1, phone = $2, status = $3, updated_at = NOW()
// 		WHERE id = $4
// 	`, courier.Name, courier.Phone, courier.Status, courier.ID)

// 	if err != nil {
// 		if strings.Contains(err.Error(), "duplicate key value") {
// 			return ErrPhoneExists
// 		}
// 		return fmt.Errorf("database error: %w", err)
// 	}

// 	if result.RowsAffected() == 0 {
// 		return ErrCourierNotFound
// 	}

// 	return nil
// }
func (r *CourierRepository) Update(ctx context.Context, req *model.CourierUpdateRequest) error {
	query := "UPDATE couriers SET "
	args := []interface{}{}
	argPos := 1

	if req.Name != nil {
		query += fmt.Sprintf("name = $%d, ", argPos)
		args = append(args, *req.Name)
		argPos++
	}
	if req.Phone != nil {
		query += fmt.Sprintf("phone = $%d, ", argPos)
		args = append(args, *req.Phone)
		argPos++
	}
	if req.Status != nil {
		query += fmt.Sprintf("status = $%d, ", argPos)
		args = append(args, *req.Status)
		argPos++
	}

	if len(args) == 0 {
		// ничего не передано — нечего обновлять
		return nil
	}

	query += "updated_at = NOW() "
	query += fmt.Sprintf("WHERE id = $%d", argPos)
	args = append(args, req.ID)

	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			return ErrPhoneExists
		}
		return fmt.Errorf("database error: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrCourierNotFound
	}

	return nil
}


func (r *CourierRepository) Delete(ctx context.Context, id int) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM couriers 
		WHERE id = $1
	`, id)

	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrCourierNotFound
	}

	return nil
}