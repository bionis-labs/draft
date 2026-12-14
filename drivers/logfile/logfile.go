package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	filePrefix = "draft-"
	fileSuffix = ".log"
	dayLayout  = "2006-01-02"
	dirMode    = 0o755
	fileMode   = 0o644
)

type Writer struct {
	mu      sync.Mutex
	dir     string
	keepFor int
	now     func() time.Time
	day     string
	file    *os.File
}

func Open(dir string, keepDays int, now func() time.Time) (*Writer, error) {
	if keepDays < 1 {
		return nil, fmt.Errorf("logfile: keep at least 1 day, got %d", keepDays)
	}
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return nil, fmt.Errorf("logfile: create %s: %w", dir, err)
	}
	w := &Writer{dir: dir, keepFor: keepDays, now: now}
	if err := w.rollTo(now()); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if today := w.now().Format(dayLayout); today != w.day {
		if err := w.rollTo(w.now()); err != nil {
			return 0, err
		}
	}
	return w.file.Write(p)
}

func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

func (w *Writer) rollTo(at time.Time) error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	day := at.Format(dayLayout)
	path := filepath.Join(w.dir, filePrefix+day+fileSuffix)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, fileMode)
	if err != nil {
		return fmt.Errorf("logfile: open %s: %w", path, err)
	}
	w.file, w.day = file, day
	w.prune(at)
	return nil
}

func (w *Writer) prune(at time.Time) {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	oldestKept := time.Date(at.Year(), at.Month(), at.Day()-(w.keepFor-1), 0, 0, 0, 0, at.Location())
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, filePrefix) || !strings.HasSuffix(name, fileSuffix) {
			continue
		}
		day, err := time.ParseInLocation(dayLayout, strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileSuffix), at.Location())
		if err == nil && day.Before(oldestKept) {
			_ = os.Remove(filepath.Join(w.dir, name))
		}
	}
}
