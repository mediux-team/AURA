package utils

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Filesystems that SQLite's WAL mode can't use safely, by the type statfs returns
var sharedFilesystems = map[uint32]string{
	0x6969:     "NFS",
	0x517B:     "SMB",
	0xFF534D42: "SMB",
	0xFE534D42: "SMB",
	0x65735546: "FUSE",
	0x01021997: "9P",
}

// SharedFilesystem names the network or FUSE filesystem a folder is on, like Unraid's /mnt/user, empty when it's a local disk
func SharedFilesystem(folder string) string {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(folder, &stat); err != nil {
		return ""
	}
	name := sharedFilesystems[uint32(stat.Type)]
	if name != "FUSE" {
		return name
	}

	// Docker Desktop shares folders with virtiofs, which is FUSE underneath and fine for one program
	mounts, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		return name
	}
	mountType := mountTypeOf(folder, string(mounts))
	switch {
	case mountType == "virtiofs":
		return ""
	case strings.HasPrefix(mountType, "fuse."):
		return "FUSE (" + strings.TrimPrefix(mountType, "fuse.") + ")"
	}
	return name
}

// mountTypeOf returns the type of the mount a folder is in, from the lines of /proc/self/mounts
func mountTypeOf(folder, mounts string) string {
	if abs, err := filepath.Abs(folder); err == nil {
		folder = abs
	}
	best, bestType := "", ""
	for line := range strings.SplitSeq(mounts, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		// Spaces in mount points are written as \040
		point := strings.ReplaceAll(fields[1], `\040`, " ")
		inside := folder == point || strings.HasPrefix(folder, strings.TrimSuffix(point, "/")+"/")
		if inside && len(point) >= len(best) {
			best, bestType = point, fields[2]
		}
	}
	return bestType
}
