package measurements

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"
	"github.com/gofrs/uuid/v5"
)

type Smart struct {
	Date           time.Time `json:"date"`
	DeviceWWN      string    `json:"device_wwn"`    // deprecated
	ScrutinyUUID   uuid.UUID `json:"scrutiny_uuid"` //(tag)
	DeviceProtocol string    `json:"device_protocol"`

	//Metrics (fields)
	Temp            int64 `json:"temp"`
	PowerOnHours    int64 `json:"power_on_hours"`
	PowerCycleCount int64 `json:"power_cycle_count"`
	// nil when the device doesn't report a unit-safe source for these totals
	TotalBytesRead    *int64 `json:"total_bytes_read,omitempty"`
	TotalBytesWritten *int64 `json:"total_bytes_written,omitempty"`

	//Attributes (fields)
	Attributes map[string]SmartAttribute `json:"attrs"`

	//status
	Status pkg.DeviceStatus
}

func (sm *Smart) Flatten() (tags map[string]string, fields map[string]interface{}) {
	tags = map[string]string{
		"scrutiny_uuid":   sm.ScrutinyUUID.String(),
		"device_protocol": sm.DeviceProtocol,
	}

	fields = map[string]interface{}{
		"temp":              sm.Temp,
		"power_on_hours":    sm.PowerOnHours,
		"power_cycle_count": sm.PowerCycleCount,
	}
	if sm.TotalBytesRead != nil {
		fields["total_bytes_read"] = *sm.TotalBytesRead
	}
	if sm.TotalBytesWritten != nil {
		fields["total_bytes_written"] = *sm.TotalBytesWritten
	}

	for _, attr := range sm.Attributes {
		for attrKey, attrVal := range attr.Flatten() {
			fields[attrKey] = attrVal
		}
	}

	return tags, fields
}

func NewSmartFromInfluxDB(attrs map[string]interface{}) (*Smart, error) {
	//go though the massive map returned from influxdb. If a key is associated with the Smart struct, assign it. If it starts with "attr.*" group it by attributeId, and pass to attribute inflate.

	scrutiny_uuid, err := uuid.FromString(attrs["scrutiny_uuid"].(string))
	if err != nil {
		return nil, err
	}

	sm := Smart{
		//required fields
		Date:           attrs["_time"].(time.Time),
		ScrutinyUUID:   scrutiny_uuid,
		DeviceProtocol: attrs["device_protocol"].(string),

		Attributes: map[string]SmartAttribute{},
	}

	for key, val := range attrs {
		switch key {
		case "temp":
			temp, tempOk := val.(int64)
			if tempOk {
				sm.Temp = temp
			} else {
				log.Printf("unable to parse temp information: %v", val)
			}

		case "power_on_hours":
			powerOn, powerOnOk := val.(int64)
			if powerOnOk {
				sm.PowerOnHours = powerOn
			} else {
				log.Printf("unable to parse power_on_hours information: %v", val)
			}
		case "power_cycle_count":
			powerCycle, powerCycleOk := val.(int64)
			if powerCycleOk {
				sm.PowerCycleCount = powerCycle
			} else {
				log.Printf("unable to parse power_cycle_count information: %v", val)
			}
		case "total_bytes_read":
			totalRead, totalReadOk := val.(int64)
			if totalReadOk {
				sm.TotalBytesRead = &totalRead
			} else {
				log.Printf("unable to parse total_bytes_read information: %v", val)
			}
		case "total_bytes_written":
			totalWritten, totalWrittenOk := val.(int64)
			if totalWrittenOk {
				sm.TotalBytesWritten = &totalWritten
			} else {
				log.Printf("unable to parse total_bytes_written information: %v", val)
			}
		default:
			// this key is unknown.
			if !strings.HasPrefix(key, "attr.") {
				continue
			}
			//this is a attribute, lets group it with its related "siblings", populating a SmartAttribute object
			keyParts := strings.Split(key, ".")
			attributeId := keyParts[1]
			if _, ok := sm.Attributes[attributeId]; !ok {
				// init the attribute group
				if sm.DeviceProtocol == pkg.DeviceProtocolAta {
					sm.Attributes[attributeId] = &SmartAtaAttribute{}
				} else if sm.DeviceProtocol == pkg.DeviceProtocolNvme {
					sm.Attributes[attributeId] = &SmartNvmeAttribute{}
				} else if sm.DeviceProtocol == pkg.DeviceProtocolScsi {
					sm.Attributes[attributeId] = &SmartScsiAttribute{}
				} else {
					return nil, fmt.Errorf("unknown Device Protocol: %s", sm.DeviceProtocol)
				}
			}

			sm.Attributes[attributeId].Inflate(key, val)
		}

	}

	log.Printf("Found Smart Device (%s) Attributes (%v)", sm.ScrutinyUUID, len(sm.Attributes))

	return &sm, nil
}

// Parse Collector SMART data results and create Smart object (and associated SmartAtaAttribute entries)
func (sm *Smart) FromCollectorSmartInfo(scrutiny_uuid uuid.UUID, info collector.SmartInfo, overrides pkg.AttributeOverrideSet) error {
	sm.ScrutinyUUID = scrutiny_uuid
	sm.Date = time.Unix(info.LocalTime.TimeT, 0)

	//smart metrics
	sm.Temp, _ = info.CurrentTemperature()
	sm.PowerCycleCount = info.PowerCycleCount
	sm.PowerOnHours = info.PowerOnTime.Hours
	if !info.SmartStatus.Passed {
		sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedSmart)
	}

	sm.DeviceProtocol = info.Device.Protocol
	// process ATA/NVME/SCSI protocol data
	sm.Attributes = map[string]SmartAttribute{}
	switch sm.DeviceProtocol {
	case pkg.DeviceProtocolAta:
		sm.processAtaSmartInfo(info.AtaSmartAttributes.Table, overrides, info.IsSolidState())
		sm.TotalBytesRead = ataDeviceStatisticBytes(info, ataStatLogicalSectorsRead)
		sm.TotalBytesWritten = ataDeviceStatisticBytes(info, ataStatLogicalSectorsWritten)
	case pkg.DeviceProtocolNvme:
		sm.ProcessNvmeSmartInfo(info.NvmeSmartHealthInformationLog, overrides)
		read := info.NvmeSmartHealthInformationLog.DataUnitsRead * nvmeDataUnitBytes
		written := info.NvmeSmartHealthInformationLog.DataUnitsWritten * nvmeDataUnitBytes
		sm.TotalBytesRead, sm.TotalBytesWritten = &read, &written
	case pkg.DeviceProtocolScsi:
		sm.ProcessScsiSmartInfo(info.ScsiGrownDefectList, info.ScsiErrorCounterLog, overrides)
		sm.TotalBytesRead = scsiGigabytesToBytes(info.ScsiErrorCounterLog.Read.GigabytesProcessed)
		sm.TotalBytesWritten = scsiGigabytesToBytes(info.ScsiErrorCounterLog.Write.GigabytesProcessed)
	}

	return nil
}

// Offsets into ATA Device Statistics (log 0x04) page 1, "General Statistics".
// Unlike attributes 241/242, these are defined by ACS in logical sectors.
const (
	ataStatLogicalSectorsWritten = 0x18
	ataStatLogicalSectorsRead    = 0x28
)

// NVMe data units are 1000 units of 512 bytes.
const nvmeDataUnitBytes = 1000 * 512

func ataDeviceStatisticBytes(info collector.SmartInfo, offset int) *int64 {
	if info.LogicalBlockSize <= 0 {
		return nil
	}
	for _, page := range info.AtaDeviceStatistics.Pages {
		if page.Number != 1 {
			continue
		}
		for _, stat := range page.Table {
			if stat.Offset == offset && stat.Flags.Valid {
				bytes := stat.Value * int64(info.LogicalBlockSize)
				return &bytes
			}
		}
	}
	return nil
}

// smartctl reports SCSI gigabytes processed as a decimal string in units of 10^9 bytes.
func scsiGigabytesToBytes(gigabytes string) *int64 {
	gb, err := strconv.ParseFloat(gigabytes, 64)
	if err != nil {
		return nil
	}
	bytes := int64(math.Round(gb * 1e9))
	return &bytes
}

// generate SmartAtaAttribute entries from Scrutiny Collector Smart data.
func (sm *Smart) ProcessAtaSmartInfo(tableItems []collector.AtaSmartAttributesTableItem, overrides pkg.AttributeOverrideSet) {
	sm.processAtaSmartInfo(tableItems, overrides, false)
}

func (sm *Smart) processAtaSmartInfo(tableItems []collector.AtaSmartAttributesTableItem, overrides pkg.AttributeOverrideSet, isSolidState bool) {
	for _, collectorAttr := range tableItems {
		attrModel := SmartAtaAttribute{
			AttributeId: collectorAttr.ID,
			Value:       collectorAttr.Value,
			Worst:       collectorAttr.Worst,
			Threshold:   collectorAttr.Thresh,
			RawValue:    collectorAttr.Raw.Value,
			RawString:   collectorAttr.Raw.String,
			WhenFailed:  collectorAttr.WhenFailed,
		}

		//now that we've parsed the data from the smartctl response, lets match it against our metadata rules and add additional Scrutiny specific data.
		if smartMetadata, ok := thresholds.AtaMetadata[collectorAttr.ID]; ok {
			if smartMetadata.Transform != nil {
				attrModel.TransformedValue = smartMetadata.Transform(attrModel.Value, attrModel.RawValue, attrModel.RawString)
			}
		}
		attributeId := strconv.Itoa(collectorAttr.ID)
		attrModel.populateAttributeStatus(overrides.Find(pkg.DeviceProtocolAta, attributeId), isSolidState)
		sm.Attributes[attributeId] = &attrModel

		sm.applyAttributeStatusToDevice(attrModel.Status)
	}

	sm.finalizeDeviceStatus()
}

// generate SmartNvmeAttribute entries from Scrutiny Collector Smart data.
func (sm *Smart) ProcessNvmeSmartInfo(nvmeSmartHealthInformationLog collector.NvmeSmartHealthInformationLog, overrides pkg.AttributeOverrideSet) {

	sm.Attributes = map[string]SmartAttribute{
		"critical_warning":     (&SmartNvmeAttribute{AttributeId: "critical_warning", Value: nvmeSmartHealthInformationLog.CriticalWarning, Threshold: 0}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "critical_warning")),
		"temperature":          (&SmartNvmeAttribute{AttributeId: "temperature", Value: nvmeSmartHealthInformationLog.Temperature, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "temperature")),
		"available_spare":      (&SmartNvmeAttribute{AttributeId: "available_spare", Value: nvmeSmartHealthInformationLog.AvailableSpare, Threshold: nvmeSmartHealthInformationLog.AvailableSpareThreshold}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "available_spare")),
		"percentage_used":      (&SmartNvmeAttribute{AttributeId: "percentage_used", Value: nvmeSmartHealthInformationLog.PercentageUsed, Threshold: 100}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "percentage_used")),
		"data_units_read":      (&SmartNvmeAttribute{AttributeId: "data_units_read", Value: nvmeSmartHealthInformationLog.DataUnitsRead, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "data_units_read")),
		"data_units_written":   (&SmartNvmeAttribute{AttributeId: "data_units_written", Value: nvmeSmartHealthInformationLog.DataUnitsWritten, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "data_units_written")),
		"host_reads":           (&SmartNvmeAttribute{AttributeId: "host_reads", Value: nvmeSmartHealthInformationLog.HostReads, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "host_reads")),
		"host_writes":          (&SmartNvmeAttribute{AttributeId: "host_writes", Value: nvmeSmartHealthInformationLog.HostWrites, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "host_writes")),
		"controller_busy_time": (&SmartNvmeAttribute{AttributeId: "controller_busy_time", Value: nvmeSmartHealthInformationLog.ControllerBusyTime, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "controller_busy_time")),
		"power_cycles":         (&SmartNvmeAttribute{AttributeId: "power_cycles", Value: nvmeSmartHealthInformationLog.PowerCycles, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "power_cycles")),
		"power_on_hours":       (&SmartNvmeAttribute{AttributeId: "power_on_hours", Value: nvmeSmartHealthInformationLog.PowerOnHours, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "power_on_hours")),
		"unsafe_shutdowns":     (&SmartNvmeAttribute{AttributeId: "unsafe_shutdowns", Value: nvmeSmartHealthInformationLog.UnsafeShutdowns, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "unsafe_shutdowns")),
		"media_errors":         (&SmartNvmeAttribute{AttributeId: "media_errors", Value: nvmeSmartHealthInformationLog.MediaErrors, Threshold: 0}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "media_errors")),
		"num_err_log_entries":  (&SmartNvmeAttribute{AttributeId: "num_err_log_entries", Value: nvmeSmartHealthInformationLog.NumErrLogEntries, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "num_err_log_entries")),
		"warning_temp_time":    (&SmartNvmeAttribute{AttributeId: "warning_temp_time", Value: nvmeSmartHealthInformationLog.WarningTempTime, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "warning_temp_time")),
		"critical_comp_time":   (&SmartNvmeAttribute{AttributeId: "critical_comp_time", Value: nvmeSmartHealthInformationLog.CriticalCompTime, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolNvme, "critical_comp_time")),
	}

	//find analyzed attribute status
	for _, val := range sm.Attributes {
		sm.applyAttributeStatusToDevice(val.GetStatus())
	}

	sm.finalizeDeviceStatus()
}

// this is an arbitrary cutoff...
const scsiUncorrectedErrorsThreshold = 10

// from https://github.com/thomas-krenn/check_smart_attributes
const scsiGrownDefectsThreshold = 40

// generate SmartScsiAttribute entries from Scrutiny Collector Smart data.
func (sm *Smart) ProcessScsiSmartInfo(defectGrownList int64, scsiErrorCounterLog collector.ScsiErrorCounterLog, overrides pkg.AttributeOverrideSet) {
	sm.Attributes = map[string]SmartAttribute{
		"scsi_grown_defect_list":                     (&SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: defectGrownList, Threshold: scsiGrownDefectsThreshold}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "scsi_grown_defect_list")),
		"read_errors_corrected_by_eccfast":           (&SmartScsiAttribute{AttributeId: "read_errors_corrected_by_eccfast", Value: scsiErrorCounterLog.Read.ErrorsCorrectedByEccfast, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "read_errors_corrected_by_eccfast")),
		"read_errors_corrected_by_eccdelayed":        (&SmartScsiAttribute{AttributeId: "read_errors_corrected_by_eccdelayed", Value: scsiErrorCounterLog.Read.ErrorsCorrectedByEccdelayed, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "read_errors_corrected_by_eccdelayed")),
		"read_errors_corrected_by_rereads_rewrites":  (&SmartScsiAttribute{AttributeId: "read_errors_corrected_by_rereads_rewrites", Value: scsiErrorCounterLog.Read.ErrorsCorrectedByRereadsRewrites, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "read_errors_corrected_by_rereads_rewrites")),
		"read_total_errors_corrected":                (&SmartScsiAttribute{AttributeId: "read_total_errors_corrected", Value: scsiErrorCounterLog.Read.TotalErrorsCorrected, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "read_total_errors_corrected")),
		"read_correction_algorithm_invocations":      (&SmartScsiAttribute{AttributeId: "read_correction_algorithm_invocations", Value: scsiErrorCounterLog.Read.CorrectionAlgorithmInvocations, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "read_correction_algorithm_invocations")),
		"read_total_uncorrected_errors":              (&SmartScsiAttribute{AttributeId: "read_total_uncorrected_errors", Value: scsiErrorCounterLog.Read.TotalUncorrectedErrors, Threshold: scsiUncorrectedErrorsThreshold}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "read_total_uncorrected_errors")),
		"write_errors_corrected_by_eccfast":          (&SmartScsiAttribute{AttributeId: "write_errors_corrected_by_eccfast", Value: scsiErrorCounterLog.Write.ErrorsCorrectedByEccfast, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "write_errors_corrected_by_eccfast")),
		"write_errors_corrected_by_eccdelayed":       (&SmartScsiAttribute{AttributeId: "write_errors_corrected_by_eccdelayed", Value: scsiErrorCounterLog.Write.ErrorsCorrectedByEccdelayed, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "write_errors_corrected_by_eccdelayed")),
		"write_errors_corrected_by_rereads_rewrites": (&SmartScsiAttribute{AttributeId: "write_errors_corrected_by_rereads_rewrites", Value: scsiErrorCounterLog.Write.ErrorsCorrectedByRereadsRewrites, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "write_errors_corrected_by_rereads_rewrites")),
		"write_total_errors_corrected":               (&SmartScsiAttribute{AttributeId: "write_total_errors_corrected", Value: scsiErrorCounterLog.Write.TotalErrorsCorrected, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "write_total_errors_corrected")),
		"write_correction_algorithm_invocations":     (&SmartScsiAttribute{AttributeId: "write_correction_algorithm_invocations", Value: scsiErrorCounterLog.Write.CorrectionAlgorithmInvocations, Threshold: -1}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "write_correction_algorithm_invocations")),
		"write_total_uncorrected_errors":             (&SmartScsiAttribute{AttributeId: "write_total_uncorrected_errors", Value: scsiErrorCounterLog.Write.TotalUncorrectedErrors, Threshold: scsiUncorrectedErrorsThreshold}).PopulateAttributeStatus(overrides.Find(pkg.DeviceProtocolScsi, "write_total_uncorrected_errors")),
	}

	//find analyzed attribute status
	for _, val := range sm.Attributes {
		sm.applyAttributeStatusToDevice(val.GetStatus())
	}

	sm.finalizeDeviceStatus()
}

// UnmatchedOverrides returns the overrides that matched no attribute of this device, because of
// a wrong protocol or an attribute_id the device doesn't report.
func (sm *Smart) UnmatchedOverrides(overrides pkg.AttributeOverrideSet) []pkg.AttributeOverride {
	var unmatched []pkg.AttributeOverride
	for _, override := range overrides {
		_, ok := sm.Attributes[override.AttributeID]
		if !ok || !strings.EqualFold(override.Protocol, sm.DeviceProtocol) {
			unmatched = append(unmatched, override)
		}
	}
	return unmatched
}

// applyAttributeStatusToDevice rolls a single attribute's status up into the device status,
// recording when an override let an attribute pass so the frontend can show it.
//
// DeviceStatusPassedOverride means "an override let at least one attribute pass and the device
// is not failing" -- it does not attempt to prove the device *would* have failed
// without the override. finalizeDeviceStatus enforces the "not failing" half.
func (sm *Smart) applyAttributeStatusToDevice(attributeStatus pkg.AttributeStatus) {
	if pkg.AttributeStatusHas(attributeStatus, pkg.AttributeStatusFailedScrutiny) {
		sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
	}
	if pkg.AttributeStatusHas(attributeStatus, pkg.AttributeStatusPassedOverride) {
		sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusPassedOverride)
	}
}

// finalizeDeviceStatus resolves flags that only make sense once every attribute has been seen.
// A device that is failing is not "passing because of an override", even if an override cleared
// some other attribute, so the passed-override flag is dropped in that case.
func (sm *Smart) finalizeDeviceStatus() {
	failing := pkg.DeviceStatusHas(sm.Status, pkg.DeviceStatusFailedSmart) ||
		pkg.DeviceStatusHas(sm.Status, pkg.DeviceStatusFailedScrutiny)
	if failing {
		sm.Status = pkg.DeviceStatusClear(sm.Status, pkg.DeviceStatusPassedOverride)
	}
}
