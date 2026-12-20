package windowsapp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxLogEntries = 800

// LogSink receives TiredVPN core log lines. The core logs through one global
// io.Writer; the desktop app installs this sink so the same lines reach the
// UI, a durable file, and normal stdout/stderr diagnostics are not lost.
type LogSink struct {
	mu      sync.Mutex
	seq     int64
	entries []LogEntry
	partial string
	file    *os.File
	also    io.Writer
}

func newLogSink(dataDir string, also io.Writer) (*LogSink, error) {
	dir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "tiredvpn.log")
	if info, err := os.Stat(path); err == nil && info.Size() > 5*1024*1024 {
		_ = os.Rename(path, filepath.Join(dir, "tiredvpn.log.old"))
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &LogSink{file: f, also: also}, nil
}

func (s *LogSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.also != nil {
		_, _ = s.also.Write(p)
	}
	text := s.partial + string(p)
	lines := strings.Split(text, "\n")
	s.partial = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		entry := parseCoreLogLine(line)
		s.appendLocked(entry)
	}
	return len(p), nil
}

func (s *LogSink) Add(level, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendLocked(LogEntry{
		Time:    time.Now().Format(time.RFC3339),
		Level:   strings.ToLower(level),
		Message: msg,
	})
}

func (s *LogSink) appendLocked(entry LogEntry) {
	s.seq++
	entry.Seq = s.seq
	if entry.Time == "" {
		entry.Time = time.Now().Format(time.RFC3339)
	}
	if entry.Level == "" {
		entry.Level = "info"
	}
	s.entries = append(s.entries, entry)
	if len(s.entries) > maxLogEntries {
		s.entries = append([]LogEntry(nil), s.entries[len(s.entries)-maxLogEntries:]...)
	}
	if s.file != nil {
		ts, err := time.Parse(time.RFC3339, entry.Time)
		stamp := entry.Time
		if err == nil {
			stamp = ts.Format("2006-01-02 15:04:05.000")
		}
		_, _ = fmt.Fprintf(s.file, "%s %-5s %s\n", stamp, strings.ToUpper(entry.Level), entry.Message)
	}
}

func (s *LogSink) Entries() []LogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]LogEntry, len(s.entries))
	copy(out, s.entries)
	return out
}

func (s *LogSink) Count() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seq
}

func (s *LogSink) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = nil
	s.seq = 0
}

func (s *LogSink) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file != nil {
		_ = s.file.Sync()
		_ = s.file.Close()
		s.file = nil
	}
}

var coreLevels = map[string]string{
	"DBG": "debug",
	"INF": "info",
	"WRN": "warn",
	"ERR": "error",
}

func parseCoreLogLine(line string) LogEntry {
	// TiredVPN's logger writes "INF 15:04:05.000 [file:line] message" with
	// color disabled. Some third-party lines have no level prefix; keep them
	// rather than dropping diagnostics.
	fields := strings.SplitN(line, " ", 3)
	if len(fields) >= 2 {
		if level, ok := coreLevels[fields[0]]; ok {
			msg := line
			if len(fields) == 3 {
				msg = fields[2]
			}
			return LogEntry{
				Time:    time.Now().Format(time.RFC3339),
				Level:   level,
				Message: strings.TrimSpace(msg),
			}
		}
	}
	return LogEntry{Time: time.Now().Format(time.RFC3339), Level: "info", Message: strings.TrimSpace(line)}
}
