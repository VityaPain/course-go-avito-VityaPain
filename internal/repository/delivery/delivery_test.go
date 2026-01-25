//go:build integration
// +build integration

package delivery_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"service-courier/internal/model/delivery"
	repository "service-courier/internal/repository/delivery"
	"service-courier/internal/repository/utils/transaction"
)

type testTransactionManager struct {
	pool *pgxpool.Pool
}

func (m *testTransactionManager) GetConn(
	ctx context.Context,
) (transaction.Connection, error) {
	return m.pool, nil
}

type DeliveryRepositorySuit struct {
	suite.Suite
	DB   *pgxpool.Pool
	Repo *repository.DeliveryRepository
	ctx  context.Context

	container testcontainers.Container
}

func (s *DeliveryRepositorySuit) SetupSuite() {
	s.ctx = context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(30 * time.Second),
	}

	container, err := testcontainers.GenericContainer(s.ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	s.Require().NoError(err)
	s.container = container

	host, err := container.Host(s.ctx)
	s.Require().NoError(err)
	port, err := container.MappedPort(s.ctx, "5432")
	s.Require().NoError(err)

	dsn := fmt.Sprintf("postgres://test:test@%s:%s/testdb?sslmode=disable", host, port.Port())
	pool, err := pgxpool.New(s.ctx, dsn)
	s.Require().NoError(err)

	s.DB = pool

	tm := &testTransactionManager{
		pool: pool,
	}

	s.Repo = repository.NewDeliveryRepository(tm)

	s.createTables()

	_, err = s.DB.Exec(s.ctx, `
		INSERT INTO couriers (name, phone, status, transport_type)
		VALUES ('Витя Заблоцкий', '+79052957838', 'available', 'on_foot')
	`)
	s.Require().NoError(err)
}

func (s *DeliveryRepositorySuit) TearDownSuite() {
	s.dropTables()
	s.DB.Close()
	if err := s.container.Terminate(s.ctx); err != nil {
		s.T().Logf("failed to terminate container: %v", err)
	}
}

func (s *DeliveryRepositorySuit) SetupTest() {
	s.cleanTables()
}

func (s *DeliveryRepositorySuit) createTables() {
	_, err := s.DB.Exec(s.ctx, `
		CREATE TABLE IF NOT EXISTS couriers (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			phone TEXT UNIQUE NOT NULL,
			status TEXT NOT NULL DEFAULT 'available',
			transport_type TEXT NOT NULL DEFAULT 'on_foot',
			updated_at TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS delivery (
			id BIGSERIAL PRIMARY KEY,
			courier_id BIGINT NOT NULL,
			order_id VARCHAR(255) NOT NULL UNIQUE,
			assigned_at TIMESTAMP NOT NULL DEFAULT NOW(),
			deadline TIMESTAMP NOT NULL
		);
	`)
	s.Require().NoError(err)
}

func (s *DeliveryRepositorySuit) cleanTables() {
	_, err := s.DB.Exec(s.ctx, `TRUNCATE delivery, couriers RESTART IDENTITY CASCADE`)
	s.Require().NoError(err)
}

func (s *DeliveryRepositorySuit) dropTables() {
	_, _ = s.DB.Exec(s.ctx, `DROP TABLE IF EXISTS delivery;`)
	_, _ = s.DB.Exec(s.ctx, `DROP TABLE IF EXISTS couriers;`)
}

func (s *DeliveryRepositorySuit) TestAssignDelivery() {
	delivery := &delivery.DeliveryDB{
		CourierId:        1,
		OrderId:          "order-1",
		AssignedAt:       time.Now(),
		DeliveryDeadline: time.Now().Add(1 * time.Hour),
	}

	d, err := s.Repo.Assign(s.ctx, delivery)
	s.Require().NoError(err)
	s.Equal(delivery.OrderId, d.OrderId)
	s.Equal(delivery.CourierId, d.CourierId)
}

func (s *DeliveryRepositorySuit) TestAssignDuplicateOrder() {
	d := &delivery.DeliveryDB{
		CourierId:        1,
		OrderId:          "dup-order",
		AssignedAt:       time.Now(),
		DeliveryDeadline: time.Now().Add(1 * time.Hour),
	}

	_, err := s.Repo.Assign(s.ctx, d)
	s.Require().NoError(err)

	_, err = s.Repo.Assign(s.ctx, d)
	s.ErrorIs(err, repository.ErrOrderExists)
}

func (s *DeliveryRepositorySuit) TestUnassignDelivery() {
	_, err := s.DB.Exec(s.ctx, `
		INSERT INTO delivery (courier_id, order_id, assigned_at, deadline)
		VALUES (1, 'order-to-delete', NOW(), NOW() + INTERVAL '1 hour')
	`)
	s.Require().NoError(err)

	res, err := s.Repo.Unassign(s.ctx, "order-to-delete")
	s.Require().NoError(err)
	s.Equal("order-to-delete", res.OrderId)
	s.Equal(int(res.CourierId), 1)
}

func (s *DeliveryRepositorySuit) TestUnassignNonExistentDelivery() {
	_, err := s.Repo.Unassign(s.ctx, "non-existent")
	s.ErrorIs(err, repository.ErrDeliveryNotFound)
}

func TestCourierRepositorySuite(t *testing.T) {
	suite.Run(t, new(DeliveryRepositorySuit))
}
