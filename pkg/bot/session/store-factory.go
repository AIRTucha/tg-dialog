package session

import "github.com/airtucha/tg-dialog.git/pkg/exceptions"

// StoreKind enumerates supported session store backends.
type StoreKind string

const (
	// StoreKindMemory uses an in-memory map for sessions.
	StoreKindMemory StoreKind = "memory"
	// StoreKindFile stores sessions on the filesystem.
	StoreKindFile StoreKind = "file"
)

// StoreConfig configures construction of a SessionStore implementation.
type StoreConfig struct {
	Kind    StoreKind
	FileDir string
}

// NewStore creates a SessionStore based on the provided configuration.
func NewStore[T any](cfg StoreConfig) (SessionStore[T], exceptions.BotError) {
	switch cfg.Kind {
	case StoreKindFile:
		return NewFileSessionStore[T](cfg.FileDir), nil
	default:
		return NewLocalSessionStore[T](), nil
	}
}
