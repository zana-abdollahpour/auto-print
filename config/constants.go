package config

import (
	"os"
	"path/filepath"
)

// getExeDir returns the directory where the executable is located.
// This way all files (printers.txt, template-image.jpg, logs/) are
// resolved relative to the .exe, no matter where it is run from.
func getExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		dir, _ := os.Getwd()
		return dir
	}
	return filepath.Dir(exe)
}

var (
	BaseDir      = getExeDir()
	PrintersFile = filepath.Join(BaseDir, "printers.txt")
	TemplateFile = filepath.Join(BaseDir, "template-image.jpg")
	LogsDir      = filepath.Join(BaseDir, "logs")
)
