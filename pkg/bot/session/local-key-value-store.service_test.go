package session

import (
	"sync"
	"testing"
)

func TestKeyValueStore(t *testing.T) {
	store := NewLocalSessionStore[string]()

	session := NewSession[string]("test", "ok")
	store.Set("ok", session)
	val, err := store.Get("ok")

	if err != nil {
		t.Error(err)
	}

	if val != session {
		t.Errorf("val is not session but %v", val)
	}

	// Delete and ensure it no longer exists
	if err := store.Delete("ok"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := store.Get("ok"); err == nil {
		t.Fatalf("expected error after delete")
	}
}

func TestLocalSessionStoreConcurrentAccess(t *testing.T) {
	store := NewLocalSessionStore[string]()
	token := "token"
	session := NewSession[string](token, "ctx")

	var wg sync.WaitGroup
	const goroutines = 100
	for i := 0; i < goroutines; i++ {
		wg.Add(3)

		go func() {
			defer wg.Done()
			_ = store.Set(token, session)
		}()

		go func() {
			defer wg.Done()
			store.Get(token)
		}()

		go func() {
			defer wg.Done()
			_ = store.Delete(token)
		}()
	}

	wg.Wait()
}
