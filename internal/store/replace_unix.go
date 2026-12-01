//go:build !windows

package store

import "os"

func atomicReplace(tmpPath, targetPath string) error {
	return os.Rename(tmpPath, targetPath)
}
