package utils

import "sync"

type PubSub[T any] struct {
	listenerList []func(T)
	mu           sync.RWMutex
}

func (pubsub *PubSub[T]) Sub(listener func(T)) {
	pubsub.mu.Lock()
	defer pubsub.mu.Unlock()
	pubsub.listenerList = append(pubsub.listenerList, listener)
}

func (pubsub *PubSub[T]) Pub(value T) {
	pubsub.mu.RLock()
	defer pubsub.mu.RUnlock()
	for _, listener := range pubsub.listenerList {
		listener(value)
	}
}

func NewPubSub[T any]() *PubSub[T] {
	return &PubSub[T]{listenerList: make([]func(T), 0)}
}
