package metrics

import "github.com/prometheus/client_golang/prometheus"

func NewRateLimitCounter(reg prometheus.Registerer) prometheus.Counter {
	c := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name:      "rate_limit_exceeded_total",
			Help:      "Total number of requests rejected due to rate limiting",
		},
	)
	reg.MustRegister(c)
	return c
}