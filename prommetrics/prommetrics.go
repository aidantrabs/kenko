package prommetrics

import (
	"errors"

	"github.com/aidantrabs/kenko"
	"github.com/prometheus/client_golang/prometheus"
)

// Option configures a Reporter.
type Option func(*Reporter)

// WithRegistry sets the Prometheus registerer (default prometheus.DefaultRegisterer).
func WithRegistry(r prometheus.Registerer) Option {
	return func(rep *Reporter) { rep.registerer = r }
}

// WithNamespace sets the Prometheus metric namespace prefix.
func WithNamespace(ns string) Option {
	return func(r *Reporter) { r.namespace = ns }
}

// Reporter implements MetricsReporter using Prometheus counters, gauges, and histograms.
type Reporter struct {
	registerer prometheus.Registerer
	namespace  string

	checkDuration *prometheus.HistogramVec
	checkTotal    *prometheus.CounterVec
	targetUp      *prometheus.GaugeVec
}

// New creates a Reporter and registers its metrics with Prometheus.
// Metrics already registered by an earlier Reporter are reused.
func New(opts ...Option) *Reporter {
	r := &Reporter{
		registerer: prometheus.DefaultRegisterer,
	}
	for _, opt := range opts {
		opt(r)
	}

	r.checkDuration = register(r.registerer, prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: r.namespace,
		Name:      "kenko_check_duration_seconds",
		Help:      "duration of health checks",
		Buckets:   []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	}, []string{"target"}))

	r.checkTotal = register(r.registerer, prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: r.namespace,
		Name:      "kenko_check_total",
		Help:      "total number of health checks",
	}, []string{"target", "status"}))

	r.targetUp = register(r.registerer, prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: r.namespace,
		Name:      "kenko_target_up",
		Help:      "whether a target is healthy (1) or not (0)",
	}, []string{"target"}))

	return r
}

func register[C prometheus.Collector](reg prometheus.Registerer, c C) C {
	err := reg.Register(c)
	if err == nil {
		return c
	}

	var are prometheus.AlreadyRegisteredError
	if errors.As(err, &are) {
		if existing, ok := are.ExistingCollector.(C); ok {
			return existing
		}
	}
	panic(err)
}

// ReportCheck records the result of a health check as Prometheus metrics.
func (r *Reporter) ReportCheck(target string, status kenko.Status, latencySeconds float64) {
	r.checkDuration.WithLabelValues(target).Observe(latencySeconds)
	r.checkTotal.WithLabelValues(target, string(status)).Inc()

	if status == kenko.StatusHealthy {
		r.targetUp.WithLabelValues(target).Set(1)
	} else {
		r.targetUp.WithLabelValues(target).Set(0)
	}
}
