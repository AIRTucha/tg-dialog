package session

import (
	"testing"
)

func TestFileSessionStore(t *testing.T) {
	dir := t.TempDir()
	store := NewFileSessionStore[string](dir)

	s := NewSession[string]("topic", "ctx")
	if err := store.Set("token", s); err != nil {
		t.Fatalf("set failed: %v", err)
	}

	got, err := store.Get("token")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.Context != "ctx" || got.Topic != "topic" {
		t.Fatalf("unexpected session: %+v", got)
	}

	if err := store.Delete("token"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := store.Get("token"); err == nil {
		t.Fatalf("expected error after delete")
	}
}
