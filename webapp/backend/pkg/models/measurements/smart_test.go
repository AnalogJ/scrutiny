package measurements_test

import (
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/require"
)

func TestSmart_Flatten(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	smart := measurements.Smart{
		Date:            timeNow,
		ScrutinyUUID:    smartUUID,
		DeviceProtocol:  pkg.DeviceProtocolAta,
		Temp:            50,
		PowerOnHours:    10,
		PowerCycleCount: 10,
		Attributes:      nil,
		Status:          0,
	}

	//test
	tags, fields := smart.Flatten()

	//assert
	require.Equal(t, map[string]string{"device_protocol": "ATA", "scrutiny_uuid": smartUUID.String()}, tags)
	require.Equal(t, map[string]interface{}{"power_cycle_count": int64(10), "power_on_hours": int64(10), "temp": int64(50)}, fields)
}

func TestSmart_Flatten_TotalBytes(t *testing.T) {
	//setup
	read, written := int64(1000), int64(2000)
	smart := measurements.Smart{
		ScrutinyUUID:      uuid.Must(uuid.NewV4()),
		DeviceProtocol:    pkg.DeviceProtocolAta,
		TotalBytesRead:    &read,
		TotalBytesWritten: &written,
	}

	//test
	_, fields := smart.Flatten()

	//assert
	require.Equal(t, int64(1000), fields["total_bytes_read"])
	require.Equal(t, int64(2000), fields["total_bytes_written"])
}

func TestSmart_Flatten_ATA(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	smart := measurements.Smart{
		Date:            timeNow,
		ScrutinyUUID:    smartUUID,
		DeviceProtocol:  pkg.DeviceProtocolAta,
		Temp:            50,
		PowerOnHours:    10,
		PowerCycleCount: 10,
		Status:          0,
		Attributes: map[string]measurements.SmartAttribute{
			"1": &measurements.SmartAtaAttribute{
				AttributeId: 1,
				Value:       100,
				Threshold:   1,
				Worst:       100,
				RawValue:    0,
				RawString:   "0",
				WhenFailed:  "",
			},
			"2": &measurements.SmartAtaAttribute{
				AttributeId: 2,
				Value:       135,
				Threshold:   54,
				Worst:       135,
				RawValue:    108,
				RawString:   "108",
				WhenFailed:  "",
			},
		},
	}

	//test
	tags, fields := smart.Flatten()

	//assert
	require.Equal(t, map[string]string{"device_protocol": "ATA", "scrutiny_uuid": smartUUID.String()}, tags)
	require.Equal(t, map[string]interface{}{
		"attr.1.attribute_id":      "1",
		"attr.1.failure_rate":      float64(0),
		"attr.1.raw_string":        "0",
		"attr.1.raw_value":         int64(0),
		"attr.1.status":            int64(0),
		"attr.1.status_reason":     "",
		"attr.1.thresh":            int64(1),
		"attr.1.transformed_value": int64(0),
		"attr.1.value":             int64(100),
		"attr.1.when_failed":       "",
		"attr.1.worst":             int64(100),

		"attr.2.attribute_id":      "2",
		"attr.2.failure_rate":      float64(0),
		"attr.2.raw_string":        "108",
		"attr.2.raw_value":         int64(108),
		"attr.2.status":            int64(0),
		"attr.2.status_reason":     "",
		"attr.2.thresh":            int64(54),
		"attr.2.transformed_value": int64(0),
		"attr.2.value":             int64(135),
		"attr.2.when_failed":       "",
		"attr.2.worst":             int64(135),

		"power_cycle_count": int64(10),
		"power_on_hours":    int64(10),
		"temp":              int64(50),
	}, fields)
}

func TestSmart_Flatten_SCSI(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	smart := measurements.Smart{
		Date:            timeNow,
		ScrutinyUUID:    smartUUID,
		DeviceProtocol:  pkg.DeviceProtocolScsi,
		Temp:            50,
		PowerOnHours:    10,
		PowerCycleCount: 10,
		Status:          0,
		Attributes: map[string]measurements.SmartAttribute{
			"read_errors_corrected_by_eccfast": &measurements.SmartScsiAttribute{
				AttributeId: "read_errors_corrected_by_eccfast",
				Value:       int64(300357663),
			},
		},
	}

	//test
	tags, fields := smart.Flatten()

	//assert
	require.Equal(t, map[string]string{"device_protocol": "SCSI", "scrutiny_uuid": smartUUID.String()}, tags)
	require.Equal(t, map[string]interface{}{
		"attr.read_errors_corrected_by_eccfast.attribute_id":      "read_errors_corrected_by_eccfast",
		"attr.read_errors_corrected_by_eccfast.failure_rate":      float64(0),
		"attr.read_errors_corrected_by_eccfast.status":            int64(0),
		"attr.read_errors_corrected_by_eccfast.status_reason":     "",
		"attr.read_errors_corrected_by_eccfast.thresh":            int64(0),
		"attr.read_errors_corrected_by_eccfast.transformed_value": int64(0),
		"attr.read_errors_corrected_by_eccfast.value":             int64(300357663),
		"power_cycle_count": int64(10),
		"power_on_hours":    int64(10),
		"temp":              int64(50)},
		fields)
}

func TestSmart_Flatten_NVMe(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	smart := measurements.Smart{
		Date:            timeNow,
		ScrutinyUUID:    smartUUID,
		DeviceProtocol:  pkg.DeviceProtocolNvme,
		Temp:            50,
		PowerOnHours:    10,
		PowerCycleCount: 10,
		Status:          0,
		Attributes: map[string]measurements.SmartAttribute{
			"available_spare": &measurements.SmartNvmeAttribute{
				AttributeId: "available_spare",
				Value:       int64(100),
			},
		},
	}

	//test
	tags, fields := smart.Flatten()

	//assert
	require.Equal(t, map[string]string{"device_protocol": "NVMe", "scrutiny_uuid": smartUUID.String()}, tags)
	require.Equal(t, map[string]interface{}{
		"attr.available_spare.attribute_id":      "available_spare",
		"attr.available_spare.failure_rate":      float64(0),
		"attr.available_spare.status":            int64(0),
		"attr.available_spare.status_reason":     "",
		"attr.available_spare.thresh":            int64(0),
		"attr.available_spare.transformed_value": int64(0),
		"attr.available_spare.value":             int64(100),
		"power_cycle_count":                      int64(10),
		"power_on_hours":                         int64(10),
		"temp":                                   int64(50)}, fields)
}

func TestNewSmartFromInfluxDB_ATA(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	attrs := map[string]interface{}{
		"_time":                    timeNow,
		"scrutiny_uuid":            smartUUID.String(),
		"device_protocol":          pkg.DeviceProtocolAta,
		"attr.1.attribute_id":      "1",
		"attr.1.failure_rate":      float64(0),
		"attr.1.raw_string":        "108",
		"attr.1.raw_value":         int64(108),
		"attr.1.status":            int64(0),
		"attr.1.status_reason":     "",
		"attr.1.thresh":            int64(54),
		"attr.1.transformed_value": int64(0),
		"attr.1.value":             int64(135),
		"attr.1.when_failed":       "",
		"attr.1.worst":             int64(135),
		"power_cycle_count":        int64(10),
		"power_on_hours":           int64(10),
		"temp":                     int64(50),
		"total_bytes_read":         int64(1000),
		"total_bytes_written":      int64(2000),
	}

	//test
	smart, err := measurements.NewSmartFromInfluxDB(attrs)

	//assert
	require.NoError(t, err)
	read, written := int64(1000), int64(2000)
	require.Equal(t, &measurements.Smart{
		Date:              timeNow,
		ScrutinyUUID:      smartUUID,
		DeviceProtocol:    "ATA",
		Temp:              50,
		PowerOnHours:      10,
		PowerCycleCount:   10,
		TotalBytesRead:    &read,
		TotalBytesWritten: &written,
		Attributes: map[string]measurements.SmartAttribute{
			"1": &measurements.SmartAtaAttribute{
				AttributeId: 1,
				Value:       135,
				Threshold:   54,
				Worst:       135,
				RawValue:    108,
				RawString:   "108",
				WhenFailed:  "",
			},
		}, Status: 0}, smart)
}

func TestNewSmartFromInfluxDB_NVMe(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	attrs := map[string]interface{}{
		"_time":                                  timeNow,
		"scrutiny_uuid":                          smartUUID.String(),
		"device_protocol":                        pkg.DeviceProtocolNvme,
		"attr.available_spare.attribute_id":      "available_spare",
		"attr.available_spare.failure_rate":      float64(0),
		"attr.available_spare.status":            int64(0),
		"attr.available_spare.status_reason":     "",
		"attr.available_spare.thresh":            int64(0),
		"attr.available_spare.transformed_value": int64(0),
		"attr.available_spare.value":             int64(100),
		"power_cycle_count":                      int64(10),
		"power_on_hours":                         int64(10),
		"temp":                                   int64(50),
	}

	//test
	smart, err := measurements.NewSmartFromInfluxDB(attrs)

	//assert
	require.NoError(t, err)
	require.Equal(t, &measurements.Smart{
		Date:            timeNow,
		ScrutinyUUID:    smartUUID,
		DeviceProtocol:  "NVMe",
		Temp:            50,
		PowerOnHours:    10,
		PowerCycleCount: 10,
		Attributes: map[string]measurements.SmartAttribute{
			"available_spare": &measurements.SmartNvmeAttribute{
				AttributeId: "available_spare",
				Value:       int64(100),
			},
		}, Status: 0}, smart)
}

func TestNewSmartFromInfluxDB_SCSI(t *testing.T) {
	//setup
	timeNow := time.Now()
	smartUUID := uuid.Must(uuid.NewV4())
	attrs := map[string]interface{}{
		"_time":           timeNow,
		"scrutiny_uuid":   smartUUID.String(),
		"device_protocol": pkg.DeviceProtocolScsi,
		"attr.read_errors_corrected_by_eccfast.attribute_id":      "read_errors_corrected_by_eccfast",
		"attr.read_errors_corrected_by_eccfast.failure_rate":      float64(0),
		"attr.read_errors_corrected_by_eccfast.status":            int64(0),
		"attr.read_errors_corrected_by_eccfast.status_reason":     "",
		"attr.read_errors_corrected_by_eccfast.thresh":            int64(0),
		"attr.read_errors_corrected_by_eccfast.transformed_value": int64(0),
		"attr.read_errors_corrected_by_eccfast.value":             int64(300357663),
		"power_cycle_count": int64(10),
		"power_on_hours":    int64(10),
		"temp":              int64(50),
	}

	//test
	smart, err := measurements.NewSmartFromInfluxDB(attrs)

	//assert
	require.NoError(t, err)
	require.Equal(t, &measurements.Smart{
		Date:            timeNow,
		ScrutinyUUID:    smartUUID,
		DeviceProtocol:  "SCSI",
		Temp:            50,
		PowerOnHours:    10,
		PowerCycleCount: 10,
		Attributes: map[string]measurements.SmartAttribute{
			"read_errors_corrected_by_eccfast": &measurements.SmartScsiAttribute{
				AttributeId: "read_errors_corrected_by_eccfast",
				Value:       int64(300357663),
			},
		}, Status: 0}, smart)
}

func TestFromCollectorSmartInfo(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-ata.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusPassed, smartMdl.Status)
	require.Equal(t, 18, len(smartMdl.Attributes))
	require.Equal(t, int64(32), smartMdl.Temp)

	//check that temperature was correctly parsed
	require.Equal(t, int64(163210330144), smartMdl.Attributes["194"].(*measurements.SmartAtaAttribute).RawValue)
	require.Equal(t, int64(32), smartMdl.Attributes["194"].(*measurements.SmartAtaAttribute).TransformedValue)

	//ensure that Scrutiny warning for a non critical attribute does not set device status to failed.
	require.Equal(t, pkg.AttributeStatusWarningScrutiny, smartMdl.Attributes["3"].GetStatus())

	//no device statistics log, so totals are unknown
	require.Nil(t, smartMdl.TotalBytesRead)
	require.Nil(t, smartMdl.TotalBytesWritten)
}

func TestFromCollectorSmartInfo_AtaDeviceStatistics(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-ata-full.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	err = smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, int64(34909544344*512), *smartMdl.TotalBytesRead)
	require.Equal(t, int64(64777770148*512), *smartMdl.TotalBytesWritten)

	//an unknown logical block size makes the totals unknown
	smartJson.LogicalBlockSize = 0
	err = smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), smartJson, nil)
	require.NoError(t, err)
	require.Nil(t, smartMdl.TotalBytesRead)
	require.Nil(t, smartMdl.TotalBytesWritten)
}

func TestFromCollectorSmartInfo_Fail_Smart(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-fail.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusFailedSmart, smartMdl.Status)
	require.Equal(t, 0, len(smartMdl.Attributes))
}

func TestFromCollectorSmartInfo_Fail_ScrutinySmart(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-fail2.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusFailedScrutiny|pkg.DeviceStatusFailedSmart, smartMdl.Status)
	require.Equal(t, 17, len(smartMdl.Attributes))
	require.True(t, pkg.AttributeStatusHas(smartMdl.Attributes["5"].GetStatus(), pkg.AttributeStatusFailedSmart))
	require.Equal(t, int64(1), smartMdl.Attributes["5"].GetComparableValue())
}

func TestFromCollectorSmartInfo_Fail_ScrutinyNonCriticalFailed(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-ata-failed-scrutiny.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)
	// The legacy fixture was captured from an SSD (rotation_rate: 0), which now skips
	// Backblaze observed thresholds; set a spinning rate to test HDD non-critical failure.
	rpm := 7200
	smartJson.RotationRate = &rpm

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusFailedScrutiny, smartMdl.Status)
	require.Equal(t, pkg.AttributeStatusFailedScrutiny, smartMdl.Attributes["199"].GetStatus(),
		"scrutiny should detect that %d failed (status: %d, %s)",
		smartMdl.Attributes["199"].(*measurements.SmartAtaAttribute).AttributeId,
		smartMdl.Attributes["199"].GetStatus(), smartMdl.Attributes["199"].(*measurements.SmartAtaAttribute).StatusReason,
	)

	require.Equal(t, 14, len(smartMdl.Attributes))
}

//TODO: Scrutiny Warn
//TODO: Smart + Scrutiny Warn

func TestFromCollectorSmartInfo_NVMe_Fail_Scrutiny(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-nvme-failed.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusFailedScrutiny, smartMdl.Status)
	require.Equal(t, pkg.AttributeStatusFailedScrutiny, smartMdl.Attributes["media_errors"].GetStatus(),
		"scrutiny should detect that %s failed (status: %d, %s)",
		smartMdl.Attributes["media_errors"].(*measurements.SmartNvmeAttribute).AttributeId,
		smartMdl.Attributes["media_errors"].GetStatus(),
		smartMdl.Attributes["media_errors"].(*measurements.SmartNvmeAttribute).StatusReason,
	)

	require.Equal(t, 16, len(smartMdl.Attributes))
}

func TestFromCollectorSmartInfo_Nvme(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-nvme.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusPassed, smartMdl.Status)
	require.Equal(t, 16, len(smartMdl.Attributes))
	require.Equal(t, int64(36), smartMdl.Temp)

	require.Equal(t, int64(111303174), smartMdl.Attributes["host_reads"].(*measurements.SmartNvmeAttribute).Value)
	require.Equal(t, int64(83170961), smartMdl.Attributes["host_writes"].(*measurements.SmartNvmeAttribute).Value)

	require.Equal(t, int64(9511859*1000*512), *smartMdl.TotalBytesRead)
	require.Equal(t, int64(7773431*1000*512), *smartMdl.TotalBytesWritten)
}

func TestFromCollectorSmartInfo_Scsi(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-scsi.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, smartUUID, smartMdl.ScrutinyUUID)
	require.Equal(t, pkg.DeviceStatusFailedScrutiny, smartMdl.Status)
	require.Equal(t, 13, len(smartMdl.Attributes))
	require.Equal(t, int64(34), smartMdl.Temp)

	require.Equal(t, int64(56), smartMdl.Attributes["scsi_grown_defect_list"].(*measurements.SmartScsiAttribute).Value)
	require.Equal(t, pkg.AttributeStatusFailedScrutiny, smartMdl.Attributes["scsi_grown_defect_list"].GetStatus())
	require.Equal(t, int64(300357663), smartMdl.Attributes["read_errors_corrected_by_eccfast"].(*measurements.SmartScsiAttribute).Value) //total_errors_corrected

	//gigabytes_processed "176987.332" and "86472.611"
	require.Equal(t, int64(176987332000000), *smartMdl.TotalBytesRead)
	require.Equal(t, int64(86472611000000), *smartMdl.TotalBytesWritten)
}

// Some SAS drives (e.g. SPC-5) only report temperature via the Environmental
// Reporting log page, so smartctl omits the top-level temperature object.
func TestFromCollectorSmartInfo_Scsi_EnvironmentalTemperature(t *testing.T) {
	//setup
	smartDataFile, err := os.Open("../testdata/smart-scsi-environmental-temp.json")
	require.NoError(t, err)
	defer smartDataFile.Close()

	var smartJson collector.SmartInfo

	smartDataBytes, err := io.ReadAll(smartDataFile)
	require.NoError(t, err)
	err = json.Unmarshal(smartDataBytes, &smartJson)
	require.NoError(t, err)

	//test
	smartMdl := measurements.Smart{}
	smartUUID := uuid.Must(uuid.NewV4())
	err = smartMdl.FromCollectorSmartInfo(smartUUID, smartJson, nil)

	//assert
	require.NoError(t, err)
	require.Equal(t, pkg.DeviceProtocolScsi, smartMdl.DeviceProtocol)
	require.Equal(t, int64(25), smartMdl.Temp)
	require.Equal(t, int64(43549), smartMdl.PowerOnHours)
	require.Equal(t, 13, len(smartMdl.Attributes))
}

func TestSmartAtaAttribute_ValidateThreshold_BucketBoundaries(t *testing.T) {
	//setup
	testCases := []struct {
		name             string
		attributeId      int
		value            int64
		transformedValue int64
		rawValue         int64
		expectedStatus   pkg.AttributeStatus
		expectedRate     float64
	}{
		//https://github.com/AnalogJ/scrutiny/issues/1072 - transformed value 0 falls in the [0, 100] bucket
		{"attr 188 transformed value 0", 188, 100, 0, 0, pkg.AttributeStatusPassed, 0.024893587674442153},
		{"attr 188 transformed value 100", 188, 100, 100, 0, pkg.AttributeStatusPassed, 0.024893587674442153},
		{"attr 188 transformed value 101", 188, 100, 101, 0, pkg.AttributeStatusFailedScrutiny, 0.10044174089362015},
		//raw value 1 falls in the [1, 4] bucket rather than between buckets
		{"attr 5 raw value 0", 5, 100, 0, 0, pkg.AttributeStatusPassed, 0.025169175350572493},
		{"attr 5 raw value 1", 5, 100, 0, 1, pkg.AttributeStatusPassed, 0.027432608477803388},
		{"attr 5 raw value 5", 5, 100, 0, 5, pkg.AttributeStatusPassed, 0.07501976284584981},
		{"attr 5 raw value 17", 5, 100, 0, 17, pkg.AttributeStatusFailedScrutiny, 0.23589260654405794},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			//test
			attribute := measurements.SmartAtaAttribute{
				AttributeId:      testCase.attributeId,
				Value:            testCase.value,
				RawValue:         testCase.rawValue,
				TransformedValue: testCase.transformedValue,
			}
			attribute.ValidateThreshold(nil)

			//assert
			require.Equal(t, testCase.expectedStatus, attribute.Status)
			require.Equal(t, testCase.expectedRate, attribute.FailureRate)
		})
	}
}

func TestFromCollectorSmartInfo_AtaSsd(t *testing.T) {
	loadFixture := func(t *testing.T) collector.SmartInfo {
		t.Helper()
		raw, err := os.ReadFile("../testdata/smart-ata-ssd-attr188.json")
		require.NoError(t, err)
		var info collector.SmartInfo
		require.NoError(t, json.Unmarshal(raw, &info))
		return info
	}

	findAttr := func(t *testing.T, info *collector.SmartInfo, id int) *collector.AtaSmartAttributesTableItem {
		t.Helper()
		for i := range info.AtaSmartAttributes.Table {
			if info.AtaSmartAttributes.Table[i].ID == id {
				return &info.AtaSmartAttributes.Table[i]
			}
		}
		t.Fatalf("attribute %d missing from fixture", id)
		return nil
	}

	addHighRawValues := func(t *testing.T, info *collector.SmartInfo) {
		t.Helper()
		// 188 already has raw 160 in the fixture; raise critical attr 5, non-critical attr 199,
		// and add critical attr 197 (Current_Pending_Sector) above Backblaze HDD fail buckets.
		attr5 := findAttr(t, info, 5)
		attr5.Raw.Value = 50
		attr5.Raw.String = "50"
		attr199 := findAttr(t, info, 199)
		attr199.Raw.Value = 120
		attr199.Raw.String = "120"
		info.AtaSmartAttributes.Table = append(info.AtaSmartAttributes.Table, collector.AtaSmartAttributesTableItem{
			ID:     197,
			Name:   "Current_Pending_Sector",
			Value:  100,
			Worst:  100,
			Thresh: 0,
			Raw: struct {
				Value  int64  `json:"value"`
				String string `json:"string"`
			}{Value: 50, String: "50"},
		})
	}

	t.Run("SSD with high raw values on 188, 197, 5 and 199 passes when manufacturer thresholds pass", func(t *testing.T) {
		info := loadFixture(t)
		addHighRawValues(t, &info)
		require.True(t, info.IsSolidState())

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, nil))

		require.Equal(t, pkg.DeviceStatusPassed, smartMdl.Status)
		for _, id := range []string{"5", "188", "197", "199", "201"} {
			attr := smartMdl.Attributes[id].(*measurements.SmartAtaAttribute)
			require.Equal(t, pkg.AttributeStatusPassed, attr.Status, "attr %s", id)
			require.Equal(t, float64(0), attr.FailureRate, "attr %s", id)
			require.Empty(t, attr.StatusReason, "attr %s", id)
		}
	})

	t.Run("SSD failing manufacturer SMART threshold still fails", func(t *testing.T) {
		info := loadFixture(t)
		info.SmartStatus.Passed = false
		item := findAttr(t, &info, 5)
		item.Value = 5
		item.Thresh = 10
		item.WhenFailed = pkg.AttributeWhenFailedFailingNow

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, nil))

		require.Equal(t, pkg.DeviceStatusFailedSmart, smartMdl.Status)
		attr5 := smartMdl.Attributes["5"].(*measurements.SmartAtaAttribute)
		require.Equal(t, pkg.AttributeStatusFailedSmart, attr5.Status)
		require.Equal(t, int64(5), attr5.GetComparableValue())
	})

	t.Run("SSD manufacturer SMART failure is not masked by an override", func(t *testing.T) {
		info := loadFixture(t)
		info.SmartStatus.Passed = false
		item := findAttr(t, &info, 188)
		item.WhenFailed = pkg.AttributeWhenFailedFailingNow
		failAt := int64(9999)
		overrides := pkg.AttributeOverrideSet{
			{Protocol: pkg.DeviceProtocolAta, AttributeID: "188", FailThreshold: &failAt},
		}

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, overrides))

		require.Equal(t, pkg.DeviceStatusFailedSmart, smartMdl.Status)
		require.Equal(t, pkg.AttributeStatusFailedSmart, smartMdl.Attributes["188"].GetStatus())
	})

	t.Run("SSD with attribute failing in the past warns", func(t *testing.T) {
		info := loadFixture(t)
		item := findAttr(t, &info, 188)
		item.WhenFailed = pkg.AttributeWhenFailedInThePast

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, nil))

		require.Equal(t, pkg.DeviceStatusPassed, smartMdl.Status)
		attr188 := smartMdl.Attributes["188"].(*measurements.SmartAtaAttribute)
		require.Equal(t, pkg.AttributeStatusWarningScrutiny, attr188.Status)
	})

	t.Run("SSD with explicit per-device override still applies override without enabling HDD buckets elsewhere", func(t *testing.T) {
		info := loadFixture(t)
		addHighRawValues(t, &info)
		failAt := int64(100)
		overrides := pkg.AttributeOverrideSet{
			{Protocol: pkg.DeviceProtocolAta, AttributeID: "188", FailThreshold: &failAt},
		}

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, overrides))

		require.Equal(t, pkg.DeviceStatusFailedScrutiny, smartMdl.Status)
		require.Equal(t, pkg.AttributeStatusFailedScrutiny, smartMdl.Attributes["188"].GetStatus())
		require.Equal(t, pkg.AttributeStatusPassed, smartMdl.Attributes["197"].GetStatus())
		require.Equal(t, pkg.AttributeStatusPassed, smartMdl.Attributes["5"].GetStatus())
	})

	t.Run("SSD passing explicit per-device override marks passed override", func(t *testing.T) {
		info := loadFixture(t)
		addHighRawValues(t, &info)
		failAt := int64(200)
		overrides := pkg.AttributeOverrideSet{
			{Protocol: pkg.DeviceProtocolAta, AttributeID: "188", FailThreshold: &failAt},
		}

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, overrides))

		require.Equal(t, pkg.DeviceStatusPassedOverride, smartMdl.Status)
		require.Equal(t, pkg.AttributeStatusPassedOverride, smartMdl.Attributes["188"].GetStatus())
		require.Equal(t, pkg.AttributeStatusPassed, smartMdl.Attributes["197"].GetStatus())
	})

	t.Run("HDD with rotation_rate > 0 still applies Backblaze thresholds", func(t *testing.T) {
		info := loadFixture(t)
		addHighRawValues(t, &info)
		rpm := 7200
		info.RotationRate = &rpm
		require.False(t, info.IsSolidState())

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, nil))

		require.Equal(t, pkg.DeviceStatusFailedScrutiny, smartMdl.Status)
		for _, id := range []string{"5", "188", "197", "199"} {
			require.Equal(t, pkg.AttributeStatusFailedScrutiny, smartMdl.Attributes[id].GetStatus(), "attr %s", id)
		}
	})

	t.Run("drive with omitted rotation_rate is treated as HDD", func(t *testing.T) {
		info := loadFixture(t)
		addHighRawValues(t, &info)
		info.RotationRate = nil
		require.False(t, info.IsSolidState())

		smartMdl := measurements.Smart{}
		require.NoError(t, smartMdl.FromCollectorSmartInfo(uuid.Must(uuid.NewV4()), info, nil))

		require.Equal(t, pkg.DeviceStatusFailedScrutiny, smartMdl.Status)
		for _, id := range []string{"5", "188", "197", "199"} {
			require.Equal(t, pkg.AttributeStatusFailedScrutiny, smartMdl.Attributes[id].GetStatus(), "attr %s", id)
		}
	})
}
