package session

import "github.com/airtucha/tg-dialog.git/pkg/exceptions"

// SessionStore defines storage operations for typed sessions.
// T matches the context type stored within Session[T].
type SessionStore[T any] interface {
	Get(token string) (*Session[T], exceptions.BotError)
	Set(token string, value *Session[T]) exceptions.BotError
	Delete(token string) exceptions.BotError
}
