//go:build !linux

package utils

// SharedFilesystem is only checked on Linux, which aura's Docker image runs on
func SharedFilesystem(folder string) string {
	return ""
}
