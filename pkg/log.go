package pkg

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"autoprint/config"
)

// createLogFile ensures the logs/ directory exists and opens a new file
// named by the current date and time, e.g. "2026-02-03_14-30-05.log"
func CreateLogFile() (*os.File, error) {
	if err := os.MkdirAll(config.LogsDir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create logs directory: %w", err)
	}

	name := time.Now().Format("2006-01-02_15-04-05") + ".log"
	path := filepath.Join(config.LogsDir, name)

	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
}
