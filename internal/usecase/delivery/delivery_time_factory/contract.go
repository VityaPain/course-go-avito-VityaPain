package deliverytimefactory

import "time"

type deliveryTimeStrategy interface {
	Deadline() time.Time
}
