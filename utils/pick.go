package utils

type Predicate[T any] func(T) bool
type Handler[T any] func(T)
type variant[T any] struct {
	predicate Predicate[T]
	handler   Handler[T]
}

type Pick[T any] struct {
	options  []variant[T]
	fallback Handler[T]
}

func NewPick[T any](fallback Handler[T]) Pick[T] {
	return Pick[T]{
		[]variant[T]{},
		fallback,
	}
}

func (pick *Pick[T]) AddVariant(
	predicate Predicate[T],
	handler Handler[T],
) *Pick[T] {
	pick.options = append(pick.options, variant[T]{predicate, handler})
	return pick
}

func (pick *Pick[T]) Evaluate(value T) {
	for _, variant := range pick.options {
		isReady := variant.predicate(value)
		if isReady {
			variant.handler(value)
			return
		}
	}
	pick.fallback(value)
}
