package measurements_test

import (
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/stretchr/testify/require"
)

func TestSmartAtaAttribute_GetComparableValue(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		attr     measurements.SmartAtaAttribute
		expected int64
	}{
		{
			name:     "normalized display type uses Value",
			attr:     measurements.SmartAtaAttribute{AttributeId: 1, Value: 100, RawValue: 12345, TransformedValue: 7},
			expected: 100,
		},
		{
			name:     "raw display type uses RawValue",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 99, RawValue: 108},
			expected: 108,
		},
		{
			name:     "transformed display type uses TransformedValue",
			attr:     measurements.SmartAtaAttribute{AttributeId: 194, Value: 67, RawValue: 0x1A0021, TransformedValue: 33},
			expected: 33,
		},
		{
			name:     "attribute without metadata uses RawValue",
			attr:     measurements.SmartAtaAttribute{AttributeId: 999, Value: 100, RawValue: 42},
			expected: 42,
		},
		{
			name:     "manufacturer SMART failure uses the normalized Value regardless of display type",
			attr:     measurements.SmartAtaAttribute{AttributeId: 5, Value: 5, Threshold: 10, RawValue: 200, WhenFailed: "now"},
			expected: 5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.attr.GetComparableValue())
		})
	}
}

func TestSmartNvmeAttribute_GetComparableValue(t *testing.T) {
	t.Parallel()
	attr := measurements.SmartNvmeAttribute{AttributeId: "media_errors", Value: 5}
	require.Equal(t, int64(5), attr.GetComparableValue())
}

func TestSmartNvmeAttribute_PopulateAttributeStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		attr     measurements.SmartNvmeAttribute
		expected pkg.AttributeStatus
	}{
		{
			name:     "zero critical warning passes",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "critical_warning", Value: 0, Threshold: 0},
			expected: pkg.AttributeStatusPassed,
		},
		{
			name:     "non-zero critical warning is both a scrutiny and a SMART failure",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "critical_warning", Value: 4, Threshold: 0},
			expected: pkg.AttributeStatusSet(pkg.AttributeStatusFailedScrutiny, pkg.AttributeStatusFailedSmart),
		},
		{
			name:     "other attributes failing their threshold are only a scrutiny failure",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "media_errors", Value: 3, Threshold: 0},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.attr.PopulateAttributeStatus(nil).Status)
		})
	}
}

func TestSmartScsiAttribute_GetComparableValue(t *testing.T) {
	t.Parallel()
	attr := measurements.SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: 12}
	require.Equal(t, int64(12), attr.GetComparableValue())
}

func TestSmartScsiAttribute_PopulateAttributeStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		attr     measurements.SmartScsiAttribute
		expected pkg.AttributeStatus
	}{
		{
			name:     "zero uncorrected errors passes",
			attr:     measurements.SmartScsiAttribute{AttributeId: "read_total_uncorrected_errors", Value: 0, Threshold: 10},
			expected: pkg.AttributeStatusPassed,
		},
		{
			name:     "uncorrected errors at the threshold warn",
			attr:     measurements.SmartScsiAttribute{AttributeId: "read_total_uncorrected_errors", Value: 10, Threshold: 10},
			expected: pkg.AttributeStatusWarningScrutiny,
		},
		{
			name:     "uncorrected errors above the threshold fail",
			attr:     measurements.SmartScsiAttribute{AttributeId: "write_total_uncorrected_errors", Value: 11, Threshold: 10},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "no threshold never fails",
			attr:     measurements.SmartScsiAttribute{AttributeId: "read_errors_corrected_by_rereads_rewrites", Value: 5000, Threshold: -1},
			expected: pkg.AttributeStatusPassed,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.attr.PopulateAttributeStatus(nil).Status)
		})
	}
}

func TestSmartAtaAttribute_PopulateAttributeStatus_WhenFailed(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		whenFailed      string
		failedSmart     bool
		warningScrutiny bool
	}{
		{whenFailed: "now", failedSmart: true},
		{whenFailed: "past", warningScrutiny: true},
		{whenFailed: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.whenFailed, func(t *testing.T) {
			// attr 5 with raw 0 passes Scrutiny's observed thresholds, so only when_failed affects the status
			attr := measurements.SmartAtaAttribute{AttributeId: 5, Value: 5, Threshold: 10, RawValue: 0, WhenFailed: tc.whenFailed}
			attr.PopulateAttributeStatus(nil, false)

			require.Equal(t, tc.failedSmart, pkg.AttributeStatusHas(attr.Status, pkg.AttributeStatusFailedSmart))
			require.Equal(t, tc.warningScrutiny, pkg.AttributeStatusHas(attr.Status, pkg.AttributeStatusWarningScrutiny))
		})
	}
}
