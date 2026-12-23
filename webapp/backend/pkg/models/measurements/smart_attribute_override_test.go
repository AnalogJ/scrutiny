package measurements_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/require"
)

func i64(v int64) *int64 { return &v }

// ATA attribute 199 (UltraDMA CRC Error Count) is DisplayType "raw", Ideal "low",
// non-critical. A raw value of 116 lands in the observed 70..130 bucket, whose annual
// failure rate is 22.3% -- over the 20% non-critical fail line -- so with no override it
// fails. These are real values from a drive in my fleet whose CRC counter took a single
// step from 0 to 116 and has not moved since.
func TestSmartAtaAttribute_PopulateAttributeStatus_Override(t *testing.T) {
	tests := []struct {
		name     string
		attr     measurements.SmartAtaAttribute
		override *pkg.AttributeOverride
		expected pkg.AttributeStatus
	}{
		{
			name:     "no override, 199 raw 116 still fails on the observed bucket",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 116},
			override: nil,
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "warn above fail means smaller is worse, and a high value passes",
			attr:     measurements.SmartAtaAttribute{AttributeId: 1, Value: 100, RawValue: 12345},
			override: &pkg.AttributeOverride{WarnThreshold: i64(60), FailThreshold: i64(50)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			name:     "warn above fail means smaller is worse, and a low value fails",
			attr:     measurements.SmartAtaAttribute{AttributeId: 1, Value: 40, RawValue: 12345},
			override: &pkg.AttributeOverride{WarnThreshold: i64(60), FailThreshold: i64(50)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "smaller is worse, value between the thresholds warns",
			attr:     measurements.SmartAtaAttribute{AttributeId: 1, Value: 55, RawValue: 12345},
			override: &pkg.AttributeOverride{WarnThreshold: i64(60), FailThreshold: i64(50)},
			expected: pkg.AttributeStatusWarningScrutiny,
		},
		{
			name:     "a value equal to the fail threshold does not fail",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 100},
			override: &pkg.AttributeOverride{FailThreshold: i64(100)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			name:     "a value equal to the warn threshold does not warn",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 100},
			override: &pkg.AttributeOverride{WarnThreshold: i64(100), FailThreshold: i64(200)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			// critical attributes have no warn tier of their own
			name:     "critical attribute can warn under an override",
			attr:     measurements.SmartAtaAttribute{AttributeId: 5, Value: 100, RawValue: 5},
			override: &pkg.AttributeOverride{WarnThreshold: i64(1), FailThreshold: i64(10)},
			expected: pkg.AttributeStatusWarningScrutiny,
		},
		{
			name:     "attribute without built-in metadata is graded by its override",
			attr:     measurements.SmartAtaAttribute{AttributeId: 254, Value: 100, RawValue: 5},
			override: &pkg.AttributeOverride{FailThreshold: i64(1)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "fail threshold above the value clears the failure",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 116},
			override: &pkg.AttributeOverride{FailThreshold: i64(200)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			name:     "value between warn and fail thresholds warns",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 116},
			override: &pkg.AttributeOverride{WarnThreshold: i64(100), FailThreshold: i64(200)},
			expected: pkg.AttributeStatusWarningScrutiny,
		},
		{
			name:     "value above the fail threshold fails",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 116},
			override: &pkg.AttributeOverride{FailThreshold: i64(100)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "warn threshold alone, value below it, passes",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 5},
			override: &pkg.AttributeOverride{WarnThreshold: i64(100)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			// A zero threshold must be honoured rather than read as "unset", which is why
			// the threshold fields are pointers.
			name:     "explicit zero fail threshold is honoured",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 1},
			override: &pkg.AttributeOverride{FailThreshold: i64(0)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "no override, healthy 188 of 0 passes",
			attr:     measurements.SmartAtaAttribute{AttributeId: 188, Value: 100, RawValue: 0, TransformedValue: 0},
			override: nil,
			expected: pkg.AttributeStatusPassed,
		},
		{
			name:     "override replaces the bucket lookup entirely for 188",
			attr:     measurements.SmartAtaAttribute{AttributeId: 188, Value: 100, RawValue: 0, TransformedValue: 0},
			override: &pkg.AttributeOverride{WarnThreshold: i64(50), FailThreshold: i64(100)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			// An override tunes Scrutiny's own heuristics. It must not mask the drive
			// reporting itself as failing -- that is the manufacturer's verdict, not a
			// statistical guess.
			name:     "override does not mask the drive's own SMART failure",
			attr:     measurements.SmartAtaAttribute{AttributeId: 199, Value: 200, RawValue: 116, WhenFailed: pkg.AttributeWhenFailedFailingNow},
			override: &pkg.AttributeOverride{FailThreshold: i64(9999)},
			expected: pkg.AttributeStatusFailedSmart,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attr := tc.attr
			result := attr.PopulateAttributeStatus(tc.override, false)
			require.Equal(t, tc.expected, result.Status, "status mismatch (reason: %q)", result.StatusReason)
		})
	}
}

// NVMe overrides replace the built-in threshold, which keeps being compared in the direction of
// the attribute's Ideal: for available_spare a *lower* value is worse.
func TestSmartNvmeAttribute_PopulateAttributeStatus_Override_IdealHigh(t *testing.T) {
	tests := []struct {
		name     string
		attr     measurements.SmartNvmeAttribute
		override *pkg.AttributeOverride
		expected pkg.AttributeStatus
	}{
		{
			name:     "no override, spare below the drive's own threshold fails",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "available_spare", Value: 5, Threshold: 10},
			override: nil,
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "override replaces the threshold and a higher spare passes",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "available_spare", Value: 5, Threshold: 10},
			override: &pkg.AttributeOverride{FailThreshold: i64(3)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			name:     "override fails when the value drops below it, not above",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "available_spare", Value: 5, Threshold: -1},
			override: &pkg.AttributeOverride{FailThreshold: i64(10)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "an override never masks a non-zero critical_warning",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "critical_warning", Value: 1, Threshold: 0},
			override: &pkg.AttributeOverride{FailThreshold: i64(10)},
			expected: pkg.AttributeStatusFailedSmart,
		},
		{
			name:     "ideal-low NVMe attribute still compares upwards",
			attr:     measurements.SmartNvmeAttribute{AttributeId: "media_errors", Value: 25, Threshold: -1},
			override: &pkg.AttributeOverride{FailThreshold: i64(10)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attr := tc.attr
			result := attr.PopulateAttributeStatus(tc.override)
			require.Equal(t, tc.expected, result.Status, "status mismatch (reason: %q)", result.StatusReason)
		})
	}
}

// End-to-end through the collector parser: a device that fails Scrutiny's own analysis on
// attribute 199 (raw 108, in the 70..130 bucket at 22.3% AFR) can be brought back to passing
// with an override, and the device status records that an override let it pass.
func TestSmart_FromCollectorSmartInfo_Overrides(t *testing.T) {
	loadFixture := func(t *testing.T) collector.SmartInfo {
		t.Helper()
		raw, err := os.ReadFile("../testdata/smart-ata-failed-scrutiny.json")
		require.NoError(t, err)
		var info collector.SmartInfo
		require.NoError(t, json.Unmarshal(raw, &info))
		// The legacy fixture was captured from an SSD (rotation_rate: 0), which now skips
		// Backblaze observed thresholds; set a spinning rate to exercise HDD override grading.
		rpm := 7200
		info.RotationRate = &rpm
		return info
	}

	tests := []struct {
		name           string
		overrides      pkg.AttributeOverrideSet
		expectedDevice pkg.DeviceStatus
		expectedAttr   pkg.AttributeStatus
	}{
		{
			name:           "no overrides, device fails as before",
			overrides:      nil,
			expectedDevice: pkg.DeviceStatusFailedScrutiny,
			expectedAttr:   pkg.AttributeStatusFailedScrutiny,
		},
		{
			name: "override clears the failure and marks the device as passing by override",
			overrides: pkg.AttributeOverrideSet{
				{Protocol: pkg.DeviceProtocolAta, AttributeID: "199", FailThreshold: i64(200)},
			},
			expectedDevice: pkg.DeviceStatusPassedOverride,
			expectedAttr:   pkg.AttributeStatusPassedOverride,
		},
		{
			name: "override can also fail a device",
			overrides: pkg.AttributeOverrideSet{
				{Protocol: pkg.DeviceProtocolAta, AttributeID: "199", FailThreshold: i64(50)},
			},
			expectedDevice: pkg.DeviceStatusFailedScrutiny,
			expectedAttr:   pkg.AttributeStatusFailedScrutiny,
		},
		{
			name: "an override for another attribute leaves 199 alone",
			overrides: pkg.AttributeOverrideSet{
				{Protocol: pkg.DeviceProtocolAta, AttributeID: "5", FailThreshold: i64(200)},
			},
			expectedDevice: pkg.DeviceStatusFailedScrutiny,
			expectedAttr:   pkg.AttributeStatusFailedScrutiny,
		},
		{
			name: "an override for another protocol does not apply to an ATA device",
			overrides: pkg.AttributeOverrideSet{
				{Protocol: pkg.DeviceProtocolNvme, AttributeID: "199", FailThreshold: i64(200)},
			},
			expectedDevice: pkg.DeviceStatusFailedScrutiny,
			expectedAttr:   pkg.AttributeStatusFailedScrutiny,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			smartMdl := measurements.Smart{}
			err := smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), loadFixture(t), tc.overrides)
			require.NoError(t, err)
			require.Equal(t, tc.expectedDevice, smartMdl.Status)
			require.Equal(t, tc.expectedAttr, smartMdl.Attributes["199"].GetStatus())
		})
	}
}

// SCSI overrides replace the built-in fail threshold and the non-zero warn threshold.
func TestSmartScsiAttribute_PopulateAttributeStatus_Override(t *testing.T) {
	tests := []struct {
		name     string
		attr     measurements.SmartScsiAttribute
		override *pkg.AttributeOverride
		expected pkg.AttributeStatus
	}{
		{
			name:     "no override, value past its threshold fails",
			attr:     measurements.SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: 5, Threshold: 0},
			override: nil,
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "fail threshold alone keeps the built-in non-zero warning",
			attr:     measurements.SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: 5, Threshold: 0},
			override: &pkg.AttributeOverride{FailThreshold: i64(10)},
			expected: pkg.AttributeStatusWarningScrutiny,
		},
		{
			name:     "warn threshold replaces the non-zero warning",
			attr:     measurements.SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: 5, Threshold: 0},
			override: &pkg.AttributeOverride{WarnThreshold: i64(5), FailThreshold: i64(10)},
			expected: pkg.AttributeStatusPassedOverride,
		},
		{
			name:     "override fails when the value exceeds it",
			attr:     measurements.SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: 5, Threshold: 0},
			override: &pkg.AttributeOverride{FailThreshold: i64(3)},
			expected: pkg.AttributeStatusFailedScrutiny,
		},
		{
			name:     "override warns between the thresholds",
			attr:     measurements.SmartScsiAttribute{AttributeId: "read_total_uncorrected_errors", Value: 7, Threshold: -1},
			override: &pkg.AttributeOverride{WarnThreshold: i64(5), FailThreshold: i64(50)},
			expected: pkg.AttributeStatusWarningScrutiny,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attr := tc.attr
			result := attr.PopulateAttributeStatus(tc.override)
			require.Equal(t, tc.expected, result.Status, "status mismatch (reason: %q)", result.StatusReason)
		})
	}
}

func TestSmartAtaAttribute_Override_KeepsPastFailureReason(t *testing.T) {
	attr := measurements.SmartAtaAttribute{AttributeId: 199, RawValue: 5, WhenFailed: pkg.AttributeWhenFailedInThePast}
	attr.PopulateAttributeStatus(&pkg.AttributeOverride{FailThreshold: i64(100)}, false)
	require.Equal(t, pkg.AttributeStatusWarningScrutiny, attr.Status)
	require.Equal(t, "Attribute has previously failed manufacturer SMART threshold", attr.StatusReason)
}

func TestSmart_UnmatchedOverrides(t *testing.T) {
	sm := measurements.Smart{
		DeviceProtocol: pkg.DeviceProtocolAta,
		Attributes:     map[string]measurements.SmartAttribute{"199": &measurements.SmartAtaAttribute{AttributeId: 199}},
	}
	matched := pkg.AttributeOverride{Protocol: "ata", AttributeID: "199"}
	missingAttribute := pkg.AttributeOverride{Protocol: pkg.DeviceProtocolAta, AttributeID: "5"}
	wrongProtocol := pkg.AttributeOverride{Protocol: pkg.DeviceProtocolNvme, AttributeID: "199"}

	require.Equal(t, []pkg.AttributeOverride{missingAttribute, wrongProtocol},
		sm.UnmatchedOverrides(pkg.AttributeOverrideSet{matched, missingAttribute, wrongProtocol}))
}
