package engine

import "ozevpn/internal/logfile"

const defaultMaxLogBytes = 2 * 1024 * 1024 // 2 MB cap per child process log, including its .1

// newCappedFileWriter starts a child log; the previous run's log is kept as <name>.1.
func newCappedFileWriter(path string, maxBytes int64) (*logfile.Writer, error) {
	return logfile.Create(path, maxBytes)
}
