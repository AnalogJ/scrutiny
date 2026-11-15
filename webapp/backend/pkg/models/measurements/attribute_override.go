package measurements

import (
	"math"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"
)

// overrideBuckets turns an ATA override into observed-threshold buckets whose failure rates land on
// ValidateThreshold's non-critical warn (10%) and fail (20%) cut-offs. A warn threshold above the
// fail threshold means a smaller value is worse; otherwise a larger value is worse.
func overrideBuckets(override *pkg.AttributeOverride) []thresholds.ObservedThreshold {
	var bounds []int64
	var rates []float64
	if override.WarnThreshold != nil {
		bounds = append(bounds, *override.WarnThreshold)
		rates = append(rates, 0.10)
	}
	if override.FailThreshold != nil {
		bounds = append(bounds, *override.FailThreshold)
		rates = append(rates, 0.20)
	}
	smallerIsWorse := len(bounds) == 2 && bounds[0] > bounds[1]

	// buckets run from best to worst; since the first match wins, a value equal to a threshold
	// stays in the better bucket
	var buckets []thresholds.ObservedThreshold
	edge, rate := int64(math.MinInt64), 0.0
	if smallerIsWorse {
		edge = math.MaxInt64
	}
	for ndx, bound := range bounds {
		bucket := thresholds.ObservedThreshold{Low: edge, High: bound, AnnualFailureRate: rate}
		if smallerIsWorse {
			bucket.Low, bucket.High = bound, edge
		}
		buckets = append(buckets, bucket)
		edge, rate = bound, rates[ndx]
	}
	last := thresholds.ObservedThreshold{Low: edge, High: math.MaxInt64, AnnualFailureRate: rate}
	if smallerIsWorse {
		last.Low, last.High = math.MinInt64, edge
	}
	return append(buckets, last)
}

// markPassedOverride records that an override let an attribute pass, so the UI can say why
func markPassedOverride(status *pkg.AttributeStatus, statusReason *string, override *pkg.AttributeOverride) {
	if override != nil && *status == pkg.AttributeStatusPassed {
		*status = pkg.AttributeStatusPassedOverride
		*statusReason = "Attribute is within the configured override thresholds"
	}
}
