package delivery_test

import (
	"service-courier/internal/usecase/delivery"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestOnFootStrategy_Deadline(t *testing.T) {
	s := delivery.OnFootStrategy{}

	now := time.Now()
	dl := s.Deadline()

	// ожидаемое время: now + 30мин
	expected := now.Add(30 * time.Minute)

	// допускаем расхождение до 50 мс
	assert.WithinDuration(t, expected, dl, 50*time.Millisecond)
}

func TestScooterStrategy_Deadline(t *testing.T) {
	s := delivery.ScooterStrategy{}

	now := time.Now()
	dl := s.Deadline()

	expected := now.Add(15 * time.Minute)

	assert.WithinDuration(t, expected, dl, 50*time.Millisecond)
}

func TestCarStrategy_Deadline(t *testing.T) {
	s := delivery.CarStrategy{}

	now := time.Now()
	dl := s.Deadline()

	expected := now.Add(5 * time.Minute)

	assert.WithinDuration(t, expected, dl, 50*time.Millisecond)
}
