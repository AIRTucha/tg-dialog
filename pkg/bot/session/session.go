package session

// Session holds a dialog topic and strongly typed context state.
//
// T represents the type of the dialog context. Using a generic
// session allows compile-time checking of the context type used by
// dialogs and other components.
type Session[T any] struct {
	Topic   string
	Context T
}

// NewSession creates a new typed session for the given topic and context.
func NewSession[T any](topic string, context T) *Session[T] {
	return &Session[T]{topic, context}
}
