package detect

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/analogj/scrutiny/collector/pkg/common/shell"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/jaypipes/ghw"
	"golang.org/x/sys/unix"
)

func DevicePrefix() string {
	return "/dev/"
}

func (d *Detect) Scan() ([]models.Device, error) {
	d.Shell = shell.Create()
	// call the base/common functionality to get a list of devices
	return d.SmartctlScan()
}

func (d *Detect) Info(detectedDevices []models.Device) ([]models.Device, []DeviceInfoError) {
	//inflate device info for detected devices.
	infoErrors := []DeviceInfoError{}
	for ndx := range detectedDevices {
		if err := d.SmartCtlInfo(&detectedDevices[ndx]); err != nil {
			infoErrors = append(infoErrors, DeviceInfoError{Device: detectedDevices[ndx], Err: err})
		}
		populateUdevInfo(&detectedDevices[ndx]) //ignore errors.
	}

	return detectedDevices, infoErrors
}

// WWN values NVMe and SCSI
func (d *Detect) wwnFallback(detectedDevice *models.Device) {
	block, err := ghw.Block()
	if err == nil {
		kernelName := kernelBlockName(DevicePrefix()+detectedDevice.DeviceName, detectedDevice.DeviceName)
		for _, disk := range block.Disks {
			if disk.Name == kernelName && strings.ToLower(disk.WWN) != "unknown" {
				d.Logger.Debugf("Found matching block device. WWN: %s", disk.WWN)
				detectedDevice.WWN = disk.WWN
				break
			}
		}
	}

	//wwn must always be lowercase.
	detectedDevice.WWN = strings.ToLower(detectedDevice.WWN)
}

// kernelBlockName returns the kernel name of the block device at devicePath,
// as used under /sys/class/block, or fallback if it can't be resolved.
//
// sysfs always uses the host's names, but in a container a device node can be
// mapped from a different host device, e.g. `/dev/disk/by-id/nvme-...:/dev/nvme0n1`
// while that drive is nvme2n1 on the host. Looking sysfs up by the node's name
// would then read another drive's data, so go through its major:minor instead.
func kernelBlockName(devicePath string, fallback string) string {
	var st unix.Stat_t
	if err := unix.Stat(devicePath, &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFBLK {
		return fallback
	}
	rdev := uint64(st.Rdev)
	target, err := os.Readlink(fmt.Sprintf("/sys/dev/block/%d:%d", unix.Major(rdev), unix.Minor(rdev)))
	if err != nil {
		return fallback
	}
	return filepath.Base(target)
}

// as discussed in
// - https://github.com/AnalogJ/scrutiny/issues/225
// - https://github.com/jaypipes/ghw/issues/59#issue-361915216
// udev exposes its data in a standardized way under /run/udev/data/....
func populateUdevInfo(detectedDevice *models.Device) error {
	// Get device major:minor numbers
	// `cat /sys/class/block/sda/dev`
	kernelName := kernelBlockName(DevicePrefix()+detectedDevice.DeviceName, detectedDevice.DeviceName)
	devNo, err := os.ReadFile(filepath.Join("/sys/class/block/", kernelName, "dev"))
	if err != nil {
		return err
	}

	// Look up block device in udev runtime database
	// `cat /run/udev/data/b8:0`
	udevID := "b" + strings.TrimSpace(string(devNo))
	udevBytes, err := os.ReadFile(filepath.Join("/run/udev/data/", udevID))
	if err != nil {
		return err
	}

	deviceMountPaths := []string{}
	udevInfo := make(map[string]string)
	for _, udevLine := range strings.Split(string(udevBytes), "\n") {
		if strings.HasPrefix(udevLine, "E:") {
			if s := strings.SplitN(udevLine[2:], "=", 2); len(s) == 2 {
				udevInfo[s[0]] = s[1]
			}
		} else if strings.HasPrefix(udevLine, "S:") {
			deviceMountPaths = append(deviceMountPaths, udevLine[2:])
		}
	}

	//Set additional device information.
	if deviceLabel, exists := udevInfo["ID_FS_LABEL"]; exists {
		detectedDevice.DeviceLabel = deviceLabel
	}
	if deviceUUID, exists := udevInfo["ID_FS_UUID"]; exists {
		detectedDevice.DeviceUUID = deviceUUID
	}
	if deviceSerialID, exists := udevInfo["ID_SERIAL"]; exists {
		detectedDevice.DeviceSerialID = fmt.Sprintf("%s-%s", udevInfo["ID_BUS"], deviceSerialID)
	}

	return nil
}
