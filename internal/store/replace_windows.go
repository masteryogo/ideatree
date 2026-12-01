//go:build windows

package store

import (
	"time"

	"golang.org/x/sys/windows"
)

func atomicReplace(tmpPath, targetPath string) error {
	from, err := windows.UTF16PtrFromString(tmpPath)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(targetPath)
	if err != nil {
		return err
	}

	flags := uint32(windows.MOVEFILE_REPLACE_EXISTING | windows.MOVEFILE_WRITE_THROUGH)
	var lastErr error
	for attempt := 0; attempt < 8; attempt++ {
		err = windows.MoveFileEx(from, to, flags)
		if err == nil {
			return nil
		}
		lastErr = err
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	return lastErr
}
