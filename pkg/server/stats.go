package server

import (
	"bytes"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const maxSystemLogs = 1000

// SystemLogEntry represents a captured application log line.
type SystemLogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"` // "INFO" | "WARN" | "ERROR"
	Message   string `json:"message"`
}

// SystemLogBuffer captures Go standard logger output into an in-memory ring buffer.
type SystemLogBuffer struct {
	mu      sync.RWMutex
	entries []SystemLogEntry
	head    int
	count   int
	partial []byte
}

// NewSystemLogBuffer creates a ring buffer and tees standard log output into it.
func NewSystemLogBuffer() *SystemLogBuffer {
	lb := &SystemLogBuffer{
		entries: make([]SystemLogEntry, maxSystemLogs),
	}
	log.SetOutput(io.MultiWriter(os.Stderr, lb))
	return lb
}

// Write implements io.Writer for log output capture without repeated string concatenation allocations.
func (lb *SystemLogBuffer) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.partial = append(lb.partial, p...)
	nowTS := ""
	for {
		idx := bytes.IndexByte(lb.partial, '\n')
		if idx < 0 {
			break
		}
		rawLine := bytes.TrimSpace(lb.partial[:idx])
		// Compact partial buffer if drained
		if idx+1 >= len(lb.partial) {
			lb.partial = lb.partial[:0]
		} else {
			lb.partial = lb.partial[idx+1:]
		}
		if len(rawLine) == 0 {
			continue
		}
		line := string(rawLine)
		level := classifyLogLevel(line)
		if nowTS == "" {
			nowTS = time.Now().UTC().Format(time.RFC3339)
		}
		entry := SystemLogEntry{
			Timestamp: nowTS,
			Level:     level,
			Message:   line,
		}
		writeIdx := (lb.head + lb.count) % maxSystemLogs
		if lb.count == maxSystemLogs {
			lb.entries[lb.head] = entry
			lb.head = (lb.head + 1) % maxSystemLogs
		} else {
			lb.entries[writeIdx] = entry
			lb.count++
		}
	}
	if len(lb.partial) == 0 && cap(lb.partial) > 16*1024 {
		lb.partial = nil
	}
	return len(p), nil
}

func classifyLogLevel(line string) string {
	if strings.Contains(line, "[GIN] 5") ||
		containsFoldASCII(line, "ERROR") ||
		containsFoldASCII(line, "FATAL") ||
		containsFoldASCII(line, "FAILED") {
		return "ERROR"
	}
	if strings.Contains(line, "[GIN] 4") ||
		containsFoldASCII(line, "WARN") ||
		containsFoldASCII(line, "TIMEOUT") ||
		containsFoldASCII(line, "SLOW") {
		return "WARN"
	}
	return "INFO"
}

func containsFoldASCII(s, needleUpper string) bool {
	nLen := len(needleUpper)
	if len(s) < nLen {
		return false
	}
	firstLo := needleUpper[0] + ('a' - 'A')
	firstUp := needleUpper[0]
	limit := len(s) - nLen
	for i := 0; i <= limit; i++ {
		c := s[i]
		if c != firstUp && c != firstLo {
			continue
		}
		match := true
		for j := 1; j < nLen; j++ {
			sc := s[i+j]
			if sc >= 'a' && sc <= 'z' {
				sc -= 'a' - 'A'
			}
			if sc != needleUpper[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// TailLines returns the last N raw log message lines in chronological order.
func (lb *SystemLogBuffer) TailLines(n int) []string {
	if lb == nil {
		return nil
	}
	entries := lb.Tail(n, "ALL")
	lines := make([]string, len(entries))
	for i, e := range entries {
		lines[i] = e.Message
	}
	return lines
}

// Tail returns the last N entries optionally filtered by level.
func (lb *SystemLogBuffer) Tail(n int, levelFilter string) []SystemLogEntry {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	if n <= 0 {
		n = 200
	}
	levelFilter = strings.ToUpper(strings.TrimSpace(levelFilter))

	out := make([]SystemLogEntry, 0, n)
	for offset := lb.count - 1; offset >= 0 && len(out) < n; offset-- {
		e := lb.entries[(lb.head+offset)%maxSystemLogs]
		if levelFilter != "" && levelFilter != "ALL" && e.Level != levelFilter {
			continue
		}
		out = append(out, e)
	}
	// Reverse to chronological order
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// getSystemHealth returns real-time server CPU/RAM/disk metrics.
func (c *Config) getSystemHealth() map[string]interface{} {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	dataPath := "."
	if c != nil && c.dataDir != "" {
		dataPath = c.dataDir
	}
	absPath, err := filepath.Abs(dataPath)
	if err != nil {
		absPath = dataPath
	}
	diskTotal, diskUsed, diskPct := getDiskUsage(absPath)

	var uptimeSec int64
	if c != nil && !c.startedAt.IsZero() {
		uptimeSec = int64(time.Since(c.startedAt).Seconds())
	}

	return map[string]interface{}{
		"uptime_sec":    uptimeSec,
		"go_version":    runtime.Version(),
		"os":            runtime.GOOS,
		"arch":          runtime.GOARCH,
		"num_cpu":       runtime.NumCPU(),
		"goroutines":    runtime.NumGoroutine(),
		"heap_alloc_mb": float64(mem.Alloc) / (1024 * 1024),
		"heap_sys_mb":   float64(mem.Sys) / (1024 * 1024),
		"disk_total_gb": float64(diskTotal) / (1024 * 1024 * 1024),
		"disk_used_gb":  float64(diskUsed) / (1024 * 1024 * 1024),
		"disk_used_pct": diskPct,
		"data_dir":      absPath,
	}
}
