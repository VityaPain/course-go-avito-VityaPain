package deliverytimefactory

import "time"

type OnFootStrategy struct{}
type ScooterStrategy struct{}
type CarStrategy struct{}

func (s OnFootStrategy) Deadline() time.Time {
	return time.Now().Add(30 * time.Minute)
}

func (s ScooterStrategy) Deadline() time.Time {
	return time.Now().Add(15 * time.Minute)
}

func (s CarStrategy) Deadline() time.Time {
	return time.Now().Add(5 * time.Minute)
}
