package utils

import "testing"

func TestMountTypeOf(t *testing.T) {
	mounts := `overlay / overlay rw,relatime 0 0
proc /proc proc rw 0 0
shfs /config fuse.shfs rw,nosuid,nodev 0 0
host /mac\040config virtiofs rw 0 0
/dev/sda1 /config/local ext4 rw 0 0
`
	for folder, want := range map[string]string{
		"/config":            "fuse.shfs",
		"/config/sub":        "fuse.shfs",
		"/config/local/data": "ext4",
		"/mac config":        "virtiofs",
		"/configs":           "overlay",
		"/app":               "overlay",
	} {
		if got := mountTypeOf(folder, mounts); got != want {
			t.Errorf("mountTypeOf(%q) = %q, want %q", folder, got, want)
		}
	}
}
