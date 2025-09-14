package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/airtucha/tg-dialog.git/pkg/exceptions"
)

// FileSessionStore persists sessions to the filesystem, storing one JSON
// file per token. It is suitable for simple single-host deployments.
//
// T corresponds to the context type stored in Session[T].
type FileSessionStore[T any] struct {
	dir string
}

// NewFileSessionStore creates a new FileSessionStore using the provided
// directory. The directory will be created if it does not already exist.
func NewFileSessionStore[T any](dir string) *FileSessionStore[T] {
	_ = os.MkdirAll(dir, 0o755)
	return &FileSessionStore[T]{dir: dir}
}

func (f *FileSessionStore[T]) path(token string) string {
	return filepath.Join(f.dir, token+".json")
}

// Get retrieves a session by token from the filesystem.
func (f *FileSessionStore[T]) Get(token string) (*Session[T], exceptions.BotError) {
	data, err := os.ReadFile(f.path(token))
	if errors.Is(err, os.ErrNotExist) {
		return nil, exceptions.NewNoValueError(token)
	}
	if err != nil {
		return nil, exceptions.NewSystemError(err)
	}
	var sess Session[T]
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, exceptions.NewSystemError(err)
	}
	return &sess, nil
}

// Set writes a session to the filesystem under the given token.
func (f *FileSessionStore[T]) Set(token string, value *Session[T]) exceptions.BotError {
	data, err := json.Marshal(value)
	if err != nil {
		return exceptions.NewSystemError(err)
	}
	if err := os.WriteFile(f.path(token), data, 0o644); err != nil {
		return exceptions.NewSystemError(err)
	}
	return nil
}

// Delete removes a session by token.
func (f *FileSessionStore[T]) Delete(token string) exceptions.BotError {
	err := os.Remove(f.path(token))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return exceptions.NewSystemError(err)
	}
	return nil
}
