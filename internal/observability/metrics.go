// Package observability provides metrics, logging, and health check utilities.
package observability

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds all Prometheus metrics for RelayHub.
type Metrics struct {
	// Connection metrics
	ConnectionsActive prometheus.Gauge
	ConnectionsTotal  prometheus.Counter
	ConnectionErrors  prometheus.Counter

	// Message metrics
	MessagesReceived prometheus.Counter
	MessagesSent     prometheus.Counter
	MessagesBroadcast prometheus.Counter
	MessageProcessingDuration prometheus.Histogram

	// Backplane metrics
	BackplanePublished prometheus.Counter
	BackplaneReceived  prometheus.Counter
	BackplaneErrors    prometheus.Counter
	BackplaneLatency   prometheus.Histogram

	// Hub & Group metrics
	HubsActive   prometheus.Gauge
	GroupsActive  prometheus.Gauge
}

// NewMetrics creates and registers all Prometheus metrics.
func NewMetrics() *Metrics {
	m := &Metrics{
		ConnectionsActive: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "relayhub_connections_active",
			Help: "Current number of active WebSocket connections",
		}),
		ConnectionsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_connections_total",
			Help: "Total WebSocket connections since startup",
		}),
		ConnectionErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_connections_errors_total",
			Help: "Total connection errors (auth failures, upgrade failures)",
		}),
		MessagesReceived: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_messages_received_total",
			Help: "Total messages received from clients",
		}),
		MessagesSent: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_messages_sent_total",
			Help: "Total messages sent to clients",
		}),
		MessagesBroadcast: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_messages_broadcast_total",
			Help: "Total broadcast messages",
		}),
		MessageProcessingDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "relayhub_message_processing_duration_seconds",
			Help:    "Time to process and route a message",
			Buckets: prometheus.DefBuckets,
		}),
		BackplanePublished: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_backplane_publish_total",
			Help: "Messages published to backplane",
		}),
		BackplaneReceived: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_backplane_received_total",
			Help: "Messages received from backplane",
		}),
		BackplaneErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "relayhub_backplane_errors_total",
			Help: "Backplane errors",
		}),
		BackplaneLatency: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "relayhub_backplane_latency_seconds",
			Help:    "Backplane publish latency",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
		}),
		HubsActive: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "relayhub_hubs_active",
			Help: "Number of active hubs",
		}),
		GroupsActive: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "relayhub_groups_active",
			Help: "Number of active groups",
		}),
	}

	// Register all metrics
	prometheus.MustRegister(
		m.ConnectionsActive,
		m.ConnectionsTotal,
		m.ConnectionErrors,
		m.MessagesReceived,
		m.MessagesSent,
		m.MessagesBroadcast,
		m.MessageProcessingDuration,
		m.BackplanePublished,
		m.BackplaneReceived,
		m.BackplaneErrors,
		m.BackplaneLatency,
		m.HubsActive,
		m.GroupsActive,
	)

	return m
}

// MetricsHandler returns an HTTP handler for the /metrics endpoint.
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

// Timer is a simple helper for measuring elapsed time.
type Timer struct {
	start time.Time
}

// NewTimer creates a new Timer starting now.
func NewTimer() *Timer {
	return &Timer{start: time.Now()}
}

// Elapsed returns the seconds elapsed since the timer started.
func (t *Timer) Elapsed() float64 {
	return time.Since(t.start).Seconds()
}
