package deliverytimefactory_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	deliverytimefactory "service-courier/internal/usecase/delivery/delivery_time_factory"
)

func TestDeliveryTimeFactory_OnFoot(t *testing.T) {
	factory := deliverytimefactory.NewDeliveryTimeFactory()

	strategy, err := factory.CreateFactory("on_foot")
	require.NoError(t, err)
	require.NotNil(t, strategy)

	_, ok := strategy.(deliverytimefactory.OnFootStrategy)
	assert.True(t, ok, "expected OnFootStrategy")

	dl := strategy.Deadline()
	assert.WithinDuration(t, time.Now().Add(30*time.Minute), dl, time.Second)
}

func TestDeliveryTimeFactory_Scooter(t *testing.T) {
	factory := deliverytimefactory.NewDeliveryTimeFactory()

	strategy, err := factory.CreateFactory("scooter")
	require.NoError(t, err)
	require.NotNil(t, strategy)

	_, ok := strategy.(deliverytimefactory.ScooterStrategy)
	assert.True(t, ok, "expected ScooterStrategy")

	dl := strategy.Deadline()
	assert.WithinDuration(t, time.Now().Add(15*time.Minute), dl, time.Second)
}

func TestDeliveryTimeFactory_Car(t *testing.T) {
	factory := deliverytimefactory.NewDeliveryTimeFactory()

	strategy, err := factory.CreateFactory("car")
	require.NoError(t, err)
	require.NotNil(t, strategy)

	_, ok := strategy.(deliverytimefactory.CarStrategy)
	assert.True(t, ok, "expected CarStrategy")

	dl := strategy.Deadline()
	assert.WithinDuration(t, time.Now().Add(5*time.Minute), dl, time.Second)
}

func TestDeliveryTimeFactory_Unknown(t *testing.T) {
	factory := deliverytimefactory.NewDeliveryTimeFactory()

	strategy, err := factory.CreateFactory("teleport")
	assert.Error(t, err)
	assert.Nil(t, strategy)
}
