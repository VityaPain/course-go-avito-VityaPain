package metrics

import "github.com/prometheus/client_golang/prometheus"

var GatewayRetries = prometheus.NewCounter(
    prometheus.CounterOpts{
        Name: "gateway_retries_total",
        Help: "Total number of retries performed in Gateway",
    },
)

func init() {
    prometheus.MustRegister(GatewayRetries)
}