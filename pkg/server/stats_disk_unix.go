//go:build !windows

package server

import "syscall"

func getDiskUsage(path string) (totalBytes uint64, usedBytes uint64, usedPct float64) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil || stat.Blocks == 0 {
		return 0, 0, 0
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	used := total - free
	return total, used, (float64(used) / float64(total)) * 100.0
}
