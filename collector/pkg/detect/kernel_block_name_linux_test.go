package detect

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

// findBlockDevice returns the name of a block device whose /dev node matches
// its kernel name, or skips the test if there is none (e.g. in a container).
func findBlockDevice(t *testing.T) string {
	entries, err := os.ReadDir("/sys/class/block")
	if err != nil {
		t.Skipf("no /sys/class/block: %v", err)
	}
	for _, entry := range entries {
		var st unix.Stat_t
		if err := unix.Stat(filepath.Join("/dev", entry.Name()), &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFBLK {
			continue
		}
		devNo, err := os.ReadFile(filepath.Join("/sys/class/block", entry.Name(), "dev"))
		if err != nil {
			continue
		}
		rdev := uint64(st.Rdev)
		if strings.TrimSpace(string(devNo)) == fmt.Sprintf("%d:%d", unix.Major(rdev), unix.Minor(rdev)) {
			return entry.Name()
		}
	}
	t.Skip("no block device node available")
	return ""
}

func TestKernelBlockName_NodeNamedAfterAnotherDevice(t *testing.T) {
	// a node whose name isn't the kernel's name for it, like a container
	// started with `--device /dev/disk/by-id/nvme-...:/dev/nvme0n1`
	kernelName := findBlockDevice(t)
	node := filepath.Join(t.TempDir(), "nvme9n9")
	require.NoError(t, os.Symlink(filepath.Join("/dev", kernelName), node))

	require.Equal(t, kernelName, kernelBlockName(node, "nvme9n9"))
}

func TestKernelBlockName_MissingNodeFallsBack(t *testing.T) {
	require.Equal(t, "nvme9n9", kernelBlockName(filepath.Join(t.TempDir(), "nvme9n9"), "nvme9n9"))
}

func TestKernelBlockName_CharDeviceFallsBack(t *testing.T) {
	require.Equal(t, "null", kernelBlockName("/dev/null", "null"))
}
