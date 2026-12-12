package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	OutcomeOK    = "ok"
	OutcomeError = "error"
)

// downloadBuckets span a cached-size fetch up to the longest download the
// pipeline allows, which the default buckets cap far too early for.
var downloadBuckets = []float64{2, 5, 10, 20, 30, 60, 120, 300, 600}

// Collectors are process-wide on the default registry, following the same
// "initialise once, call via package functions" rule as the logger.
var (
	requestsTotal    = promauto.NewCounter(prometheus.CounterOpts{Name: "songbot_requests_total"})
	requestsRejected = promauto.NewCounter(prometheus.CounterOpts{Name: "songbot_requests_rejected_total"})
	cacheHits        = promauto.NewCounter(prometheus.CounterOpts{Name: "songbot_cache_hits_total"})
	queueDepth       = promauto.NewGauge(prometheus.GaugeOpts{Name: "songbot_queue_depth"})
	errorsTotal      = promauto.NewCounter(prometheus.CounterOpts{Name: "songbot_errors_total"})

	downloadsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "songbot_downloads_total",
	}, []string{"outcome"})
	downloadDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "songbot_download_duration_seconds",
		Buckets: downloadBuckets,
	})

	updatesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "bot_updates_total",
	}, []string{"handler", "outcome"})
	updateDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "bot_update_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"handler"})
)

// IncRequest records a song request accepted from a user.
func IncRequest() { requestsTotal.Inc() }

// IncRejected records a request turned away by rate limiting or a full queue.
func IncRejected() { requestsRejected.Inc() }

// IncCacheHit records a track re-sent from a stored Telegram file ID, which
// skips the download entirely.
func IncCacheHit() { cacheHits.Inc() }

// SetQueueDepth publishes how many jobs are waiting for a worker.
func SetQueueDepth(n int) { queueDepth.Set(float64(n)) }

// IncErrors records an error-level event. Called by the logging hook, not
// directly.
func IncErrors() { errorsTotal.Inc() }

// ObserveDownload records one finished job, from identification to delivery.
func ObserveDownload(start time.Time, err error) {
	downloadsTotal.WithLabelValues(outcome(err)).Inc()
	downloadDuration.Observe(time.Since(start).Seconds())
}

// ObserveUpdate records one handled Telegram update.
func ObserveUpdate(handler string, start time.Time, err error) {
	updatesTotal.WithLabelValues(handler, outcome(err)).Inc()
	updateDuration.WithLabelValues(handler).Observe(time.Since(start).Seconds())
}

// Handler renders every registered collector in Prometheus text format.
func Handler() http.Handler { return promhttp.Handler() }

func outcome(err error) string {
	if err != nil {
		return OutcomeError
	}

	return OutcomeOK
}
