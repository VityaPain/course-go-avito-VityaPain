package deliverytimefactory_test

import (
	deliverytimefactory "service-courier/internal/usecase/delivery/delivery_time_factory"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestOnFootStrategy_Deadline(t *testing.T) {
	s := deliverytimefactory.OnFootStrategy{}

	now := time.Now()
	dl := s.Deadline()

	// ожидаемое время: now + 30мин
	expected := now.Add(30 * time.Minute)

	// допускаем расхождение до 50 мс
	assert.WithinDuration(t, expected, dl, 50*time.Millisecond)
}

func TestScooterStrategy_Deadline(t *testing.T) {
	s := deliverytimefactory.ScooterStrategy{}

	now := time.Now()
	dl := s.Deadline()

	expected := now.Add(15 * time.Minute)

	assert.WithinDuration(t, expected, dl, 50*time.Millisecond)
}

func TestCarStrategy_Deadline(t *testing.T) {
	s := deliverytimefactory.CarStrategy{}

	now := time.Now()
	dl := s.Deadline()

	expected := now.Add(5 * time.Minute)

	assert.WithinDuration(t, expected, dl, 50*time.Millisecond)
}
