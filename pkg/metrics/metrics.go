package metrics

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/nikogura/terraform-monitor/pkg/drift"
)

// Label constants for Prometheus metrics.
const (
	LabelWorkspace = "workspace"
	LabelDirectory = "directory"
	LabelProject   = "project"
)

var (
	//nolint:gochecknoglobals // Prometheus metric registration pattern.
	driftDetected = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "terraform_drift_detected",
			Help: "Whether drift was detected (1=drift, 0=clean).",
		},
		[]string{LabelWorkspace, LabelDirectory, LabelProject},
	)

	//nolint:gochecknoglobals // Prometheus metric registration pattern.
	driftResources = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "terraform_drift_resources",
			Help: "Number of resources with drift detected.",
		},
		[]string{LabelWorkspace, LabelDirectory, LabelProject},
	)

	//nolint:gochecknoglobals // Prometheus metric registration pattern.
	lastCheckTimestamp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "terraform_drift_last_check_timestamp",
			Help: "Unix timestamp of the last drift check.",
		},
		[]string{LabelWorkspace, LabelDirectory, LabelProject},
	)

	//nolint:gochecknoglobals // Prometheus metric registration pattern.
	planSuccess = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "terraform_plan_success",
			Help: "Whether the last plan succeeded (1=success, 0=error).",
		},
		[]string{LabelWorkspace, LabelDirectory, LabelProject},
	)

	//nolint:gochecknoglobals // Prometheus metric registration pattern.
	planDurationSeconds = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "terraform_plan_duration_seconds",
			Help: "Duration of the last terraform plan in seconds.",
		},
		[]string{LabelWorkspace, LabelDirectory, LabelProject},
	)

	//nolint:gochecknoglobals // Prometheus metric registration pattern.
	driftDetectionsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "terraform_drift_detections_total",
			Help: "Total number of drift detections.",
		},
		[]string{LabelWorkspace, LabelDirectory, LabelProject},
	)
)

//nolint:gochecknoinits // Prometheus metric registration pattern.
func init() {
	prometheus.MustRegister(
		driftDetected,
		driftResources,
		lastCheckTimestamp,
		planSuccess,
		planDurationSeconds,
		driftDetectionsTotal,
	)
}

// RecordResult updates all Prometheus metrics from a DriftResult.
func RecordResult(result drift.DriftResult) {
	labels := result.Project.LabelValues()

	lastCheckTimestamp.WithLabelValues(labels...).Set(float64(result.Timestamp.Unix()))
	planDurationSeconds.WithLabelValues(labels...).Set(result.Duration.Seconds())

	switch result.Outcome {
	case drift.PlanOutcomeClean:
		driftDetected.WithLabelValues(labels...).Set(0)
		driftResources.WithLabelValues(labels...).Set(0)
		planSuccess.WithLabelValues(labels...).Set(1)
	case drift.PlanOutcomeDrift:
		driftDetected.WithLabelValues(labels...).Set(1)
		driftResources.WithLabelValues(labels...).Set(float64(result.ResourceCount()))
		planSuccess.WithLabelValues(labels...).Set(1)
		driftDetectionsTotal.WithLabelValues(labels...).Inc()
	case drift.PlanOutcomeError:
		planSuccess.WithLabelValues(labels...).Set(0)
	}
}
