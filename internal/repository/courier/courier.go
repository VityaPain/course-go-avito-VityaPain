package courier

import (
	"context"
	"errors"
	"fmt"
	model "service-courier/internal/model/courier"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/lib/pq"
)


type CourierRepository struct {
	transactionManager manager
}

func NewCourierRepository(tm manager) *CourierRepository {
	return &CourierRepository{transactionManager: tm}
}

// GetOneById возвращает одного курьера по его ID
func (r *CourierRepository) GetOneById(ctx context.Context, id int) (*model.CourierDB, error) {
	var courier model.CourierDB

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return &model.CourierDB{}, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	err = conn.QueryRow(ctx, `
		SELECT id, name, phone, status, transport_type
		FROM couriers
		WHERE id = $1
	`, id).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&courier.Status,
		&courier.TransportType,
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
	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return []model.CourierDB{}, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	rows, err := conn.Query(ctx, `
		SELECT id, name, phone, status, transport_type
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
			&courier.TransportType,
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

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return 0, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	err = conn.QueryRow(ctx, `
		INSERT INTO couriers (name, phone, status, transport_type)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, courier.Name, courier.Phone, courier.Status, courier.TransportType).Scan(&id)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			return 0, ErrPhoneExists
		}

		return 0, fmt.Errorf("database error: %w", err)
	}

	return id, nil
}

func (r *CourierRepository) UpdateStatus(ctx context.Context, courierIDs []int, status string) error {
	if len(courierIDs) == 0 {
		return nil
	}

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return fmt.Errorf("get conn from transaction manager: %w", err)
	}

	_, err = conn.Exec(ctx, `
		UPDATE couriers
		SET status = $1, updated_at = NOW()
		WHERE id = ANY($2)
	`, status, pq.Array(courierIDs))
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	return nil
}

// Update обновляет данные курьера
func (r *CourierRepository) Update(ctx context.Context, courier *model.CourierDB) error {
	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return fmt.Errorf("get conn from transaction manager: %w", err)
	}

	result, err := conn.Exec(ctx, `
		UPDATE couriers
		SET name = $1, phone = $2, status = $3, updated_at = NOW(), transport_type = $4
		WHERE id = $5
	`, courier.Name, courier.Phone, courier.Status, courier.TransportType, courier.ID)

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

// Delete удаляет данные курьера
func (r *CourierRepository) Delete(ctx context.Context, id int) error {
	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return fmt.Errorf("get conn from transaction manager: %w", err)
	}

	result, err := conn.Exec(ctx, `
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

// ReleaseExpired ставит курьера доступным, если дедлайн его заказа завершен
func (r *CourierRepository) ReleaseExpired(ctx context.Context) error {
	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return fmt.Errorf("get conn from transaction manager: %w", err)
	}

    _, err = conn.Exec(ctx, `
		UPDATE couriers c
		SET status = 'available'
		FROM (
			SELECT DISTINCT ON (courier_id)
				courier_id,
				deadline
			FROM delivery
			ORDER BY courier_id, assigned_at DESC
		) d
		WHERE c.id = d.courier_id
		AND d.deadline < (NOW() AT TIME ZONE 'Europe/Moscow')
		AND c.status = 'busy';
    `)

    return err
}

// GetFree получает курьера, у которого меньше всего доставленных заказов
func (r *CourierRepository) GetFree(ctx context.Context) (*model.CourierDB, error) {
	var courier model.CourierDB

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return &model.CourierDB{}, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	err = conn.QueryRow(ctx, `
		SELECT c.id, c.name, c.phone, c.status, c.transport_type
		FROM couriers c
		LEFT JOIN delivery d
			ON d.courier_id = c.id
			AND d.deadline < (NOW() AT TIME ZONE 'Europe/Moscow')
		WHERE c.status = 'available'
		GROUP BY c.id
		ORDER BY COUNT(d.id) ASC, c.id ASC
		LIMIT 1;
	`).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&courier.Status,
		&courier.TransportType,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFreeCourierNotFound;
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	return &courier, nil
}