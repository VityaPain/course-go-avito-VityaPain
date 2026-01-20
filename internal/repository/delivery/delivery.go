package delivery

import (
	"context"
	"errors"
	"fmt"
	"service-courier/internal/model/delivery"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)


type DeliveryRepository struct {
	transactionManager manager
}

func NewDeliveryRepository(transactionManager manager) *DeliveryRepository {
	return &DeliveryRepository{transactionManager: transactionManager}
}

func (r *DeliveryRepository) Assign(ctx context.Context, d *delivery.DeliveryDB) (*delivery.DeliveryDB, error) {
	var delivery delivery.DeliveryDB

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return nil, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	err = conn.QueryRow(ctx, `
		INSERT INTO delivery (courier_id, order_id, assigned_at, deadline)
		VALUES ($1, $2, $3, $4)
		RETURNING id, courier_id, order_id, assigned_at, deadline
	`, d.CourierId, d.OrderId, d.AssignedAt, d.DeliveryDeadline).Scan(&delivery.ID, &delivery.CourierId, &delivery.OrderId, &delivery.AssignedAt, &delivery.DeliveryDeadline)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, ErrOrderExists
			}
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	return &delivery, nil
}

func (r *DeliveryRepository) Unassign(ctx context.Context, orderId string) (*delivery.UnassignCourierResponce, error) {
	var responce delivery.UnassignCourierResponce

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return nil, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	err = conn.QueryRow(ctx, `
		DELETE FROM delivery
		WHERE order_id = $1
		RETURNING order_id, courier_id
	`, orderId).Scan(&responce.OrderId, &responce.CourierId)

	
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDeliveryNotFound
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	return &responce, nil

}

func (r *DeliveryRepository) GetOneById(ctx context.Context, orderId string) (*delivery.DeliveryDB, error) {
	var delivery delivery.DeliveryDB

	conn, err := r.transactionManager.GetConn(ctx)
	if err != nil {
		return nil, fmt.Errorf("get conn from transaction manager: %w", err)
	}

	err = conn.QueryRow(ctx, `
		SELECT courier_id, order_id, assigned_at, deadline 
		FROM delivery
		WHERE order_id = $1
	`, orderId).Scan(&delivery.ID, &delivery.CourierId, &delivery.OrderId, &delivery.AssignedAt, &delivery.DeliveryDeadline)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDeliveryNotFound;
		}

		return nil, fmt.Errorf("database error: %w", err)
	}

	return &delivery, nil
}

