package metrics

import "github.com/prometheus/client_golang/prometheus"

func NewHTTPMetrics(reg prometheus.Registerer) *prometheus.HistogramVec {
	m := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_requests_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	reg.MustRegister(m)
	return m
}
