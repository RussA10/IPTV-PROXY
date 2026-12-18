//go:build windows

package server

import (
	"syscall"
	"unsafe"
)

func getDiskUsage(path string) (totalBytes uint64, usedBytes uint64, usedPct float64) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getDiskFreeSpaceEx := kernel32.NewProc("GetDiskFreeSpaceExW")
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, 0
	}
	var freeBytesAvailable, totalNumberOfBytes, totalNumberOfFreeBytes uint64
	r1, _, _ := getDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(ptr)),
		uintptr(unsafe.Pointer(&freeBytesAvailable)),
		uintptr(unsafe.Pointer(&totalNumberOfBytes)),
		uintptr(unsafe.Pointer(&totalNumberOfFreeBytes)),
	)
	if r1 == 0 || totalNumberOfBytes == 0 {
		return 0, 0, 0
	}
	used := totalNumberOfBytes - totalNumberOfFreeBytes
	return totalNumberOfBytes, used, (float64(used) / float64(totalNumberOfBytes)) * 100.0
}
