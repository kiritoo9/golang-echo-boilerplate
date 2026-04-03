package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileLogger implements file-based logging with rotation
type FileLogger struct {
	baseLogger  Logger
	filePath    string
	maxSize     int64 // in bytes
	maxBackups  int
	maxAge      time.Duration
	currentSize int64
	mu          sync.Mutex
	stopChan    chan struct{}
}

// NewFileLogger creates a new file logger with rotation
func NewFileLogger(baseLogger Logger, filePath string, maxSize int64, maxBackups int, maxAge time.Duration) *FileLogger {
	fl := &FileLogger{
		baseLogger:  baseLogger,
		filePath:    filePath,
		maxSize:     maxSize,
		maxBackups:  maxBackups,
		maxAge:      maxAge,
		currentSize: 0,
		stopChan:    make(chan struct{}),
	}

	// Start rotation checker goroutine
	go fl.rotationChecker()

	return fl
}

// NewFileLoggerWithDefaults creates a file logger with sensible defaults
func NewFileLoggerWithDefaults(filePath string) *FileLogger {
	return NewFileLogger(
		NewStructuredLoggerWithDefaults(InfoLevel),
		filePath,
		100*1024*1024,   // 100MB max file size
		10,              // Keep 10 backups
		30*24*time.Hour, // 30 days max age
	)
}

// rotationChecker checks periodically if rotation is needed
func (fl *FileLogger) rotationChecker() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-fl.stopChan:
			return
		case <-ticker.C:
			fl.rotateIfNeeded()
		}
	}
}

// rotateIfNeeded checks if rotation is needed and performs it
func (fl *FileLogger) rotateIfNeeded() {
	fl.mu.Lock()
	defer fl.mu.Unlock()

	// Check if file exists
	file, err := os.Stat(fl.filePath)
	if err != nil {
		return
	}

	// Rotate if file size exceeds max size
	if file.Size() >= fl.maxSize {
		fl.rotate()
	}

	// Clean up old backups
	fl.cleanupOldBackups()
}

// rotate performs the actual rotation
func (fl *FileLogger) rotate() {
	timestamp := time.Now().Format("2006-01-02-15-04-05")
	backupPath := fmt.Sprintf("%s.%s", fl.filePath, timestamp)

	// Rename current file
	err := os.Rename(fl.filePath, backupPath)
	if err != nil {
		fl.baseLogger.Error("failed to rotate log file",
			ErrField(err),
			StringField("file_path", fl.filePath),
		)
		return
	}

	// Create new file
	_, err = os.Create(fl.filePath)
	if err != nil {
		fl.baseLogger.Fatal("failed to create new log file",
			ErrField(err),
			StringField("file_path", fl.filePath),
		)
	}

	fl.baseLogger.Info("log file rotated",
		StringField("backup_path", backupPath),
	)
}

// cleanupOldBackups removes old backup files
func (fl *FileLogger) cleanupOldBackups() {
	if fl.maxAge <= 0 {
		return
	}

	dir := filepath.Dir(fl.filePath)
	baseName := filepath.Base(fl.filePath)

	// Read directory
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	now := time.Now()
	backupCount := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Check if it's a backup file
		info, err := entry.Info()
		if err != nil {
			continue
		}

		name := entry.Name()
		if len(name) <= len(baseName) {
			continue
		}

		// Check if it matches backup pattern
		if name[:len(baseName)] != baseName {
			continue
		}

		backupCount++

		// Remove old backups
		if now.Sub(info.ModTime()) > fl.maxAge {
			backupPath := filepath.Join(dir, name)
			os.Remove(backupPath)
			fl.baseLogger.Debug("removed old log backup",
				StringField("backup_path", backupPath),
			)
			backupCount--
		}
	}

	// Remove excess backups if maxBackups is set
	if fl.maxBackups > 0 && backupCount > fl.maxBackups {
		fl.removeExcessBackups(dir, baseName, backupCount-fl.maxBackups)
	}
}

// removeExcessBackups removes the oldest excess backups
func (fl *FileLogger) removeExcessBackups(dir, baseName string, toRemove int) {
	// Get all backup files with their modification times
	type backupInfo struct {
		path    string
		modTime time.Time
	}

	var backups []backupInfo
	entries, _ := os.ReadDir(dir)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if len(name) <= len(baseName) {
			continue
		}

		if name[:len(baseName)] != baseName {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		backups = append(backups, backupInfo{
			path:    filepath.Join(dir, name),
			modTime: info.ModTime(),
		})
	}

	// Sort by modification time (oldest first)
	for i := 0; i < len(backups); i++ {
		for j := i + 1; j < len(backups); j++ {
			if backups[j].modTime.Before(backups[i].modTime) {
				backups[i], backups[j] = backups[j], backups[i]
			}
		}
	}

	// Remove oldest backups
	for i := 0; i < toRemove && i < len(backups); i++ {
		os.Remove(backups[i].path)
		fl.baseLogger.Debug("removed excess log backup",
			StringField("backup_path", backups[i].path),
		)
	}
}

// Close stops the rotation checker
func (fl *FileLogger) Close() {
	close(fl.stopChan)
}

// GetWriter returns a writer for the log file
func (fl *FileLogger) GetWriter() (io.Writer, error) {
	fl.mu.Lock()
	defer fl.mu.Unlock()

	// Ensure directory exists
	dir := filepath.Dir(fl.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	// Open file in append mode
	file, err := os.OpenFile(fl.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	// Get current file size
	info, err := file.Stat()
	if err == nil {
		fl.currentSize = info.Size()
	}

	return file, nil
}
