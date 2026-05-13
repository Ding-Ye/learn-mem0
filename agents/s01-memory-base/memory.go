// Package memory implements the smallest slice of the mem0 contract: an
// in-memory store that satisfies the abstract MemoryBase interface from
// upstream mem0/memory/base.py — get / get_all / update / delete / history,
// plus a minimal add() that does NO LLM extraction (we just store raw text).
//
// Everything an LLM is supposed to do (fact extraction, dedup, semantic
// retrieval, namespace filtering) is deferred to later chapters. This
// chapter exists to nail the *data shape*.
package memory

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Record is what the store keeps for each memory. The field set mirrors
// what mem0/memory/main.py returns from get/search, but without the
// vector embedding (that arrives in s02).
type Record struct {
	ID        string         `json:"id"`
	Content   string         `json:"memory"`
	UserID    string         `json:"user_id,omitempty"`
	AgentID   string         `json:"agent_id,omitempty"`
	RunID     string         `json:"run_id,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// Event captures one mutation of a record. mem0 calls this the "history"
// of a memory and stores it in a SQLite sidecar — s03 picks that up; here
// we just keep an in-memory slice per record.
type Event struct {
	MemoryID  string    `json:"memory_id"`
	Op        string    `json:"op"` // "ADD" | "UPDATE" | "DELETE"
	OldValue  string    `json:"old_value,omitempty"`
	NewValue  string    `json:"new_value,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// Scope addresses memories belonging to one (user, agent, run) triple.
// Upstream mem0 lets *any* of the three be empty as a wildcard; we mirror
// that semantics here.
type Scope struct {
	UserID  string
	AgentID string
	RunID   string
}

// ErrNotFound is returned when a memory_id isn't known.
var ErrNotFound = errors.New("memory: not found")

// Store is the s01 in-memory implementation of mem0.memory.base.MemoryBase.
type Store struct {
	mu      sync.RWMutex
	records map[string]*Record
	history map[string][]Event
	now     func() time.Time // injected so tests can pin timestamps
}

// New returns a fresh empty store with real wall-clock time.
func New() *Store {
	return &Store{
		records: map[string]*Record{},
		history: map[string][]Event{},
		now:     time.Now,
	}
}

// Add inserts a new memory. The upstream Memory.add() does much more — it
// uses an LLM to extract facts, embed them, and decide ADD/UPDATE/DELETE
// vs existing memories. Here we just persist the raw content verbatim.
// Returns the assigned ID.
func (s *Store) Add(content string, scope Scope, meta map[string]any) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := uuid.NewString()
	now := s.now()
	rec := &Record{
		ID:        id,
		Content:   content,
		UserID:    scope.UserID,
		AgentID:   scope.AgentID,
		RunID:     scope.RunID,
		Metadata:  cloneMeta(meta),
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.records[id] = rec
	s.history[id] = append(s.history[id], Event{
		MemoryID: id, Op: "ADD", NewValue: content, Timestamp: now,
	})
	return id
}

// Get returns a single memory by ID. Upstream Memory.get() signature.
func (s *Store) Get(id string) (Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.records[id]
	if !ok {
		return Record{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return *rec, nil
}

// GetAll returns every memory matching the given scope, newest first.
// Empty scope fields act as wildcards (same as upstream).
func (s *Store) GetAll(scope Scope) []Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Record
	for _, rec := range s.records {
		if !scope.matches(rec) {
			continue
		}
		out = append(out, *rec)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// Update replaces the content of an existing memory.
func (s *Store) Update(id, newContent string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	now := s.now()
	old := rec.Content
	rec.Content = newContent
	rec.UpdatedAt = now
	s.history[id] = append(s.history[id], Event{
		MemoryID: id, Op: "UPDATE", OldValue: old, NewValue: newContent, Timestamp: now,
	})
	return nil
}

// Delete removes a memory by ID. The history entry is preserved so callers
// can still trace what happened — same as upstream's audit log.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	now := s.now()
	s.history[id] = append(s.history[id], Event{
		MemoryID: id, Op: "DELETE", OldValue: rec.Content, Timestamp: now,
	})
	delete(s.records, id)
	return nil
}

// History returns the audit log for one memory. mem0 keeps this in SQLite;
// we keep it in a slice.
func (s *Store) History(id string) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	events, ok := s.history[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	out := make([]Event, len(events))
	copy(out, events)
	return out, nil
}

func (s Scope) matches(r *Record) bool {
	if s.UserID != "" && r.UserID != s.UserID {
		return false
	}
	if s.AgentID != "" && r.AgentID != s.AgentID {
		return false
	}
	if s.RunID != "" && r.RunID != s.RunID {
		return false
	}
	return true
}

func cloneMeta(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
