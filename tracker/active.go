package tracker

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type ActiveSession struct {
	Class     string
	StartTime time.Time
}

type activeSessionFile struct {
	Class       string `json:"class"`
	StartUnixMS int64  `json:"start_unix_ms"`
}

type activeStatusWriter interface {
	Set(class string, start time.Time) error
	Clear() error
}

type fileActiveStatus struct{}

func (fileActiveStatus) Set(class string, start time.Time) error {
	if class == "" {
		return ClearActiveSession()
	}
	return WriteActiveSession(ActiveSession{Class: class, StartTime: start})
}

func (fileActiveStatus) Clear() error {
	return ClearActiveSession()
}

func WriteActiveSession(session ActiveSession) error {
	path, err := activeSessionPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create runtime directory: %w", err)
	}

	temp, err := os.CreateTemp(dir, ".active-*.tmp")
	if err != nil {
		return fmt.Errorf("create active session status: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(0600); err != nil {
		temp.Close()
		return fmt.Errorf("set active session status permissions: %w", err)
	}
	if err := json.NewEncoder(temp).Encode(activeSessionFile{
		Class:       session.Class,
		StartUnixMS: session.StartTime.UnixMilli(),
	}); err != nil {
		temp.Close()
		return fmt.Errorf("encode active session status: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close active session status: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace active session status: %w", err)
	}
	return nil
}

func ReadActiveSession() (*ActiveSession, error) {
	path, err := activeSessionPath()
	if err != nil {
		if os.Getenv("XDG_RUNTIME_DIR") == "" {
			return nil, nil
		}
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read active session status: %w", err)
	}

	var status activeSessionFile
	if err := json.Unmarshal(data, &status); err != nil {
		return nil, fmt.Errorf("decode active session status: %w", err)
	}
	if status.Class == "" {
		return nil, nil
	}
	return &ActiveSession{
		Class:     status.Class,
		StartTime: time.UnixMilli(status.StartUnixMS),
	}, nil
}

func ClearActiveSession() error {
	path, err := activeSessionPath()
	if err != nil {
		if os.Getenv("XDG_RUNTIME_DIR") == "" {
			return nil
		}
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove active session status: %w", err)
	}
	return nil
}

func activeSessionPath() (string, error) {
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return "", errors.New("XDG_RUNTIME_DIR is not set")
	}
	if !filepath.IsAbs(runtimeDir) {
		return "", errors.New("XDG_RUNTIME_DIR must be an absolute path")
	}
	return filepath.Join(runtimeDir, "ttracker", "active.json"), nil
}
