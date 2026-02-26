//go:build integration
// +build integration

package courier_test

import (
	"context"
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	model "service-courier/internal/model/courier"
	"service-courier/internal/repository/courier"
	"service-courier/internal/repository/utils/transaction"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

type testTransactionManager struct {
	pool *pgxpool.Pool
}

func (m *testTransactionManager) GetConn(
	ctx context.Context,
) (transaction.Connection, error) {
	return m.pool, nil
}

type CourierRepositorySuite struct {
	suite.Suite
	DB   *pgxpool.Pool
	Repo *courier.CourierRepository
	ctx  context.Context

	container testcontainers.Container
}

func (s *CourierRepositorySuite) SetupSuite() {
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

	s.Repo = courier.NewCourierRepository(tm)

	s.createTables()
}

func (s *CourierRepositorySuite) TearDownSuite() {
	s.dropTables()
	s.DB.Close()
	if err := s.container.Terminate(s.ctx); err != nil {
		s.T().Logf("failed to terminate container: %v", err)
	}
}

func (s *CourierRepositorySuite) createTables() {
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

func (s *CourierRepositorySuite) SetupTest() {
	s.cleanTables()
}

func (s *CourierRepositorySuite) cleanTables() {
	_, err := s.DB.Exec(s.ctx, `TRUNCATE delivery, couriers RESTART IDENTITY`)
	s.Require().NoError(err)
}

func (s *CourierRepositorySuite) dropTables() {
	_, _ = s.DB.Exec(s.ctx, `DROP TABLE IF EXISTS delivery;`)
	_, _ = s.DB.Exec(s.ctx, `DROP TABLE IF EXISTS couriers;`)
}

func (s *CourierRepositorySuite) TestCreate_Success() {
	c := &model.CourierDB{
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "on_foot",
	}

	id, err := s.Repo.Create(s.ctx, c)
	s.Require().NoError(err)
	s.Require().Greater(id, 0)

	got, err := s.Repo.GetOneById(s.ctx, id)
	s.Require().NoError(err)
	s.Equal(c.Name, got.Name)
	s.Equal(c.Phone, got.Phone)
	s.Equal(c.Status, got.Status)
	s.Equal(c.TransportType, got.TransportType)
}

func (s *CourierRepositorySuite) TestCreate_DuplicatePhone() {
	c1 := &model.CourierDB{
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "on_foot",
	}
	_, err := s.Repo.Create(s.ctx, c1)
	s.Require().NoError(err)

	c2 := &model.CourierDB{
		Name:          "Илья Коробкин",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "on_foot",
	}

	_, err = s.Repo.Create(s.ctx, c2)
	s.Require().Error(err)
	s.ErrorIs(err, courier.ErrPhoneExists)
}

func (s *CourierRepositorySuite) TestGetOneById() {
	c := &model.CourierDB{
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "on_foot",
	}

	id, err := s.Repo.Create(s.ctx, c)
	s.Require().NoError(err)

	got, err := s.Repo.GetOneById(s.ctx, id)
	s.Require().NoError(err)
	s.Equal(c.Name, got.Name)
	s.Equal(c.Phone, got.Phone)
}

func (s *CourierRepositorySuite) TestGetAll() {
	c1 := &model.CourierDB{Name: "Витя Заблоцкий", Phone: "+79052957838", Status: model.AvailableStatus, TransportType: "car"}
	c2 := &model.CourierDB{Name: "Илья Коробкин", Phone: "+79112983939", Status: model.AvailableStatus, TransportType: "on_foot"}

	_, _ = s.Repo.Create(s.ctx, c1)
	_, _ = s.Repo.Create(s.ctx, c2)

	all, err := s.Repo.GetAll(s.ctx)
	s.Require().NoError(err)
	s.Len(all, 2)
}

func (s *CourierRepositorySuite) TestUpdate() {
	c := &model.CourierDB{
		Name:          "Витя Заблоцкий",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "on_foot",
	}
	id, _ := s.Repo.Create(s.ctx, c)

	c.ID = id
	c.Name = "Витя Заблоцкий"
	c.Phone = "+79052957838"
	c.Status = model.BusyStatus
	c.TransportType = "on_foot"

	err := s.Repo.Update(s.ctx, c)
	s.Require().NoError(err)

	got, err := s.Repo.GetOneById(s.ctx, id)
	s.Require().NoError(err)
	s.Equal("Витя Заблоцкий", got.Name)
	s.Equal(model.BusyStatus, got.Status)
}

func (s *CourierRepositorySuite) TestUpdate_NotFound() {
	c := &model.CourierDB{
		ID:            99999,
		Name:          "Ghost",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "car",
	}

	err := s.Repo.Update(s.ctx, c)
	s.Require().Error(err)
	s.ErrorIs(err, courier.ErrCourierNotFound)
}

func (s *CourierRepositorySuite) TestUpdate_DuplicatePhone() {
	c1 := &model.CourierDB{
		Name:          "C1",
		Phone:         "+79052957838",
		Status:        model.AvailableStatus,
		TransportType: "car",
	}
	_, err := s.Repo.Create(s.ctx, c1)
	s.Require().NoError(err)

	c2 := &model.CourierDB{
		Name:          "C2",
		Phone:         "+79990001122",
		Status:        model.AvailableStatus,
		TransportType: "on_foot",
	}
	id2, _ := s.Repo.Create(s.ctx, c2)

	c2.ID = id2
	c2.Phone = "+79052957838"

	err = s.Repo.Update(s.ctx, c2)
	s.Require().Error(err)
	s.ErrorIs(err, courier.ErrPhoneExists)
}

func (s *CourierRepositorySuite) TestDelete() {
	c := &model.CourierDB{Name: "Витя Заблоцкий", Phone: "+79052957838", Status: model.AvailableStatus, TransportType: "car"}
	id, _ := s.Repo.Create(s.ctx, c)

	err := s.Repo.Delete(s.ctx, id)
	s.Require().NoError(err)

	_, err = s.Repo.GetOneById(s.ctx, id)
	s.ErrorIs(err, courier.ErrCourierNotFound)
}

func (s *CourierRepositorySuite) TestDelete_NotFound() {
	err := s.Repo.Delete(s.ctx, 999999)
	s.Require().Error(err)
	s.ErrorIs(err, courier.ErrCourierNotFound)
}

func (s *CourierRepositorySuite) TestGetFree() {
	fewOrders := &model.CourierDB{Name: "Free", Phone: "+79052957838", Status: model.AvailableStatus, TransportType: "car"}
	idFewOrders, _ := s.Repo.Create(s.ctx, fewOrders)

	manyOrders := &model.CourierDB{Name: "Busy", Phone: "+79112983939", Status: model.AvailableStatus, TransportType: "on_foot"}
	idManyOrders, _ := s.Repo.Create(s.ctx, manyOrders)

	for i := 0; i < 3; i++ {
		_, err := s.DB.Exec(s.ctx, `
			INSERT INTO delivery (courier_id, order_id, deadline, assigned_at)
			VALUES ($1, $2, NOW() - INTERVAL '1 hour', NOW() - INTERVAL '2 hour')
		`, idManyOrders, fmt.Sprintf("order-%d", idManyOrders))

		s.Require().NoError(err)
	}

	c, err := s.Repo.GetFree(s.ctx)
	s.Require().NoError(err)
	s.Equal(idFewOrders, c.ID)
}

func (s *CourierRepositorySuite) TestGetFree_NoAvailableCouriers() {
	_, err := s.Repo.GetFree(s.ctx)

	s.Require().Error(err)
	s.ErrorIs(err, courier.ErrFreeCourierNotFound)
}

func (s *CourierRepositorySuite) TestGetFree_OrderById() {
	c1 := &model.CourierDB{Name: "C1", Status: model.AvailableStatus, Phone: "1", TransportType: "car"}
	c2 := &model.CourierDB{Name: "C2", Status: model.AvailableStatus, Phone: "2", TransportType: "car"}

	id1, _ := s.Repo.Create(s.ctx, c1)
	id2, _ := s.Repo.Create(s.ctx, c2)

	// одинаковое кол-во: у обоих по одной просроченной доставке
	for _, id := range []int{id1, id2} {
		_, err := s.DB.Exec(s.ctx, `
			INSERT INTO delivery (courier_id, order_id, deadline, assigned_at)
			VALUES ($1, $2, NOW() - INTERVAL '1 hour', NOW() - INTERVAL '2 hour')
		`, id, fmt.Sprintf("order-%d", id))

		s.Require().NoError(err)
	}

	c, err := s.Repo.GetFree(s.ctx)
	s.NoError(err)
	s.Equal(min(id1, id2), c.ID)
}

func (s *CourierRepositorySuite) TestReleaseExpired() {
	c := &model.CourierDB{Name: "Витя Заблоцкий", Phone: "+79052957838", Status: model.BusyStatus, TransportType: "car"}
	id, _ := s.Repo.Create(s.ctx, c)

	orderId := randomString(10)

	_, err := s.DB.Exec(s.ctx, `
		INSERT INTO delivery (courier_id, order_id, deadline, assigned_at)
		VALUES ($1, $2, NOW() - INTERVAL '2 hour', NOW() - INTERVAL '3 hour')
	`, id, orderId)
	s.Require().NoError(err)

	err = s.Repo.ReleaseExpired(s.ctx)
	s.Require().NoError(err)

	got, _ := s.Repo.GetOneById(s.ctx, id)
	s.Equal(model.AvailableStatus, got.Status)
}

func (s *CourierRepositorySuite) TestGetFree_NotLateDeliveriesIgnored() {
	c1 := &model.CourierDB{Name: "Витя Заблоцкий", Phone: "+79052957838", Status: model.AvailableStatus, TransportType: "car"}
	id1, _ := s.Repo.Create(s.ctx, c1)

	_, err := s.DB.Exec(s.ctx, `
		INSERT INTO delivery (courier_id, order_id, deadline, assigned_at)
		VALUES ($1, $2, NOW() + INTERVAL '1 hour', NOW())
	`, id1, fmt.Sprintf("order-%d", id1))
	s.Require().NoError(err)

	c, err := s.Repo.GetFree(s.ctx)
	s.NoError(err)
	s.Equal(id1, c.ID)
}

func TestCourierRepositorySuite(t *testing.T) {
	suite.Run(t, new(CourierRepositorySuite))
}
