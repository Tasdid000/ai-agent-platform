
package observability

import (
    "github.com/prometheus/client_golang/prometheus"
)

var (
    Requests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "agent_requests_total",
            Help: "Total agent requests",
        },
        []string{"provider"},
    )
)

func InitMetrics() {
    prometheus.MustRegister(Requests)
}
