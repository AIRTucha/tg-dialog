package session

import (
	"sync"

	"github.com/airtucha/tg-dialog.git/pkg/exceptions"
)

// LocalSessionStore is an in-memory session store implementation
// that keeps sessions in a simple map. It is primarily useful for
// tests or single-process bots.
//
// T corresponds to the context type stored in Session[T].
type LocalSessionStore[T any] struct {
	sync.RWMutex
	store map[string]*Session[T]
}

// Get retrieves a session by token. If the token does not exist, a
// NoValueError is returned.
func (localStor *LocalSessionStore[T]) Get(token string) (*Session[T], exceptions.BotError) {
	localStor.RLock()
	defer localStor.RUnlock()

	value, isOk := localStor.store[token]
	if isOk {
		return value, nil
	}
	return nil, exceptions.NewNoValueError(token)
}

// Set stores a session under the given token.
func (localStor *LocalSessionStore[T]) Set(token string, value *Session[T]) exceptions.BotError {
	localStor.Lock()
	defer localStor.Unlock()

	localStor.store[token] = value
	return nil
}

// Delete removes a session by token. Missing tokens are ignored.
func (localStor *LocalSessionStore[T]) Delete(token string) exceptions.BotError {
	localStor.Lock()
	defer localStor.Unlock()

	delete(localStor.store, token)
	return nil
}

// NewLocalSessionStore creates a new LocalSessionStore instance.
func NewLocalSessionStore[T any]() *LocalSessionStore[T] {
	return &LocalSessionStore[T]{store: make(map[string]*Session[T])}
}
