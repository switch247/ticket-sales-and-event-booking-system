package metrics

import (
	"database/sql"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var (
	tracingOnce sync.Once
	dbStatsOnce sync.Once

	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ticketflow_http_requests_total",
			Help: "Total number of HTTP requests processed.",
		},
		[]string{"method", "route", "status"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "ticketflow_http_request_duration_seconds",
			Help:    "HTTP request latency distribution in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "route"},
	)

	HTTPInFlightRequests = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "ticketflow_http_requests_in_flight",
			Help: "Current number of in-flight HTTP requests.",
		},
	)

	BookingsCreatedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ticketflow_bookings_created_total",
			Help: "Total bookings created by channel.",
		},
		[]string{"channel"},
	)

	PaymentsProcessedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ticketflow_payments_total",
			Help: "Total payment attempts by provider and status.",
		},
		[]string{"provider", "status"},
	)

	CheckInsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ticketflow_checkins_total",
			Help: "Total gate ticket check-in attempts by outcome.",
		},
		[]string{"result"},
	)

	PayoutsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ticketflow_payouts_total",
			Help: "Total payout disbursements by final status.",
		},
		[]string{"status"},
	)
)

// InitTracing configures the global OpenTelemetry tracer provider and W3C TraceContext propagator.
func InitTracing() {
	tracingOnce.Do(func() {
		tp := sdktrace.NewTracerProvider()
		otel.SetTracerProvider(tp)
		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		))
	})
}

// RegisterDBStats registers PostgreSQL connection pool metrics once.
func RegisterDBStats(sqlDB *sql.DB) {
	if sqlDB == nil {
		return
	}
	dbStatsOnce.Do(func() {
		_ = prometheus.Register(collectors.NewDBStatsCollector(sqlDB, "ticketflow"))
	})
}
