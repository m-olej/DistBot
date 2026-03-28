package utils

import (
	. "client/models"
	"os"
	"path/filepath"
	"time"
)

var (
	logu   = NewLogger("utils")
	AppDir = resolveHome(".distbot")
)

func resolveHome(dir string) string {

	homeDir, err := os.UserHomeDir()
	if err != nil {
		logu(Error, "Failed to resolve home directory")
	}

	return filepath.Join(homeDir, dir)
}

// Simple helper to generate a random node suffix
func RandomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		// Note: A real app should use math/rand or crypto/rand for better safety
	}
	return string(b)
}

func CreateFile(dir string, filename string) string {

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		// Create the log file if it doesn't exist
		err := os.MkdirAll(filepath.Dir(dir), os.FileMode(0755))
		if err != nil {
			panic("Failed to create log directory: " + err.Error())
		}
		if _, err := os.Create(filepath.Join(dir, filename)); err != nil {
			panic("Failed to create log file: " + err.Error())
		}
	}
	return filepath.Join(dir, filename)
}
