package main

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
)

const applicationLogLimit = 256 << 10

type applicationLog struct {
	mu   sync.Mutex
	path string
}

func (log *applicationLog) Write(data []byte) (int, error) {
	log.mu.Lock()
	defer log.mu.Unlock()
	originalSize := len(data)
	if len(data) > applicationLogLimit {
		data = data[:applicationLogLimit]
	}
	if info, err := os.Stat(log.path); err == nil && info.Size()+int64(len(data)) > applicationLogLimit {
		if err := os.Rename(log.path, log.path+".previous"); err != nil {
			return 0, err
		}
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	file, err := os.OpenFile(log.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return 0, err
	}
	n, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		return n, errors.Join(writeErr, closeErr)
	}
	return originalSize, nil
}

func configureApplicationDiagnostics(directory string) error {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	crashPath := filepath.Join(directory, "crash.log")
	if info, err := os.Stat(crashPath); err == nil && info.Size() > 0 {
		// Preserve the last crash across subsequent successful launches.
		if err := os.Rename(crashPath, crashPath+".previous"); err != nil {
			return err
		}
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.OpenFile(crashPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	err = debug.SetCrashOutput(file, debug.CrashOptions{})
	closeErr := file.Close() // SetCrashOutput owns a duplicate descriptor.
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	writer := &applicationLog{path: filepath.Join(directory, "application.log")}
	slog.SetDefault(slog.New(slog.NewTextHandler(io.MultiWriter(writer, os.Stderr), nil)).With("pid", os.Getpid()))
	return nil
}
