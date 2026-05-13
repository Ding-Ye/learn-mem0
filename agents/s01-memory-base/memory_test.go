package memory

import (
	"errors"
	"testing"
	"time"
)

func newStoreAt(t time.Time) *Store {
	s := New()
	s.now = func() time.Time { return t }
	return s
}

func TestAddAndGet(t *testing.T) {
	s := newStoreAt(time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC))
	id := s.Add("user likes oat milk", Scope{UserID: "alice"}, map[string]any{"src": "chat"})

	rec, err := s.Get(id)
	if err != nil {
		t.Fatalf("Get(%s) error: %v", id, err)
	}
	if rec.Content != "user likes oat milk" {
		t.Fatalf("Content = %q", rec.Content)
	}
	if rec.UserID != "alice" {
		t.Fatalf("UserID = %q", rec.UserID)
	}
	if rec.Metadata["src"] != "chat" {
		t.Fatalf("Metadata[src] = %v", rec.Metadata["src"])
	}
	if !rec.CreatedAt.Equal(rec.UpdatedAt) {
		t.Fatalf("CreatedAt should equal UpdatedAt on add")
	}
}

func TestGetMissing(t *testing.T) {
	s := New()
	_, err := s.Get("does-not-exist")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestGetAllScopeFilter(t *testing.T) {
	s := New()
	s.Add("alice fact 1", Scope{UserID: "alice"}, nil)
	s.Add("alice fact 2", Scope{UserID: "alice", AgentID: "support"}, nil)
	s.Add("bob fact", Scope{UserID: "bob"}, nil)

	alice := s.GetAll(Scope{UserID: "alice"})
	if len(alice) != 2 {
		t.Fatalf("alice count = %d, want 2", len(alice))
	}
	aliceSupport := s.GetAll(Scope{UserID: "alice", AgentID: "support"})
	if len(aliceSupport) != 1 {
		t.Fatalf("alice+support count = %d, want 1", len(aliceSupport))
	}
	all := s.GetAll(Scope{})
	if len(all) != 3 {
		t.Fatalf("all count = %d, want 3", len(all))
	}
}

func TestUpdateProducesHistory(t *testing.T) {
	s := newStoreAt(time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC))
	id := s.Add("user likes oat milk", Scope{UserID: "alice"}, nil)

	s.now = func() time.Time { return time.Date(2026, 5, 14, 12, 5, 0, 0, time.UTC) }
	if err := s.Update(id, "user prefers oat milk, allergic to soy"); err != nil {
		t.Fatalf("Update: %v", err)
	}

	rec, _ := s.Get(id)
	if rec.Content != "user prefers oat milk, allergic to soy" {
		t.Fatalf("Content not updated: %q", rec.Content)
	}
	if !rec.UpdatedAt.After(rec.CreatedAt) {
		t.Fatalf("UpdatedAt should be after CreatedAt")
	}

	hist, _ := s.History(id)
	if len(hist) != 2 {
		t.Fatalf("history length = %d, want 2", len(hist))
	}
	if hist[0].Op != "ADD" || hist[1].Op != "UPDATE" {
		t.Fatalf("history ops = %v, %v", hist[0].Op, hist[1].Op)
	}
	if hist[1].OldValue != "user likes oat milk" {
		t.Fatalf("UPDATE.OldValue = %q", hist[1].OldValue)
	}
}

func TestDeletePreservesHistory(t *testing.T) {
	s := New()
	id := s.Add("temporary", Scope{}, nil)
	if err := s.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after Delete should be NotFound, got %v", err)
	}
	hist, err := s.History(id)
	if err != nil {
		t.Fatalf("History after Delete should still work: %v", err)
	}
	if hist[len(hist)-1].Op != "DELETE" {
		t.Fatalf("last op = %q, want DELETE", hist[len(hist)-1].Op)
	}
}

func TestUpdateMissing(t *testing.T) {
	s := New()
	if err := s.Update("nope", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestGetAllSortedDescending(t *testing.T) {
	s := New()
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return t0 }
	id1 := s.Add("oldest", Scope{}, nil)
	s.now = func() time.Time { return t0.Add(time.Hour) }
	id2 := s.Add("newest", Scope{}, nil)

	all := s.GetAll(Scope{})
	if all[0].ID != id2 || all[1].ID != id1 {
		t.Fatalf("GetAll not sorted newest first: %v %v", all[0].ID, all[1].ID)
	}
}
