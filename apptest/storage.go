package apptest

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"sync"

	"github.com/tramhq/tram/storage"
)

// Storage returns the in-memory object store shared with this session's requests.
// As in the app, installing storage.Schema is an explicit database setup step.
func (s *Session) Storage() storage.Store { return s.store }

// FailStorageWrites rejects future uploads in this session. Existing objects
// can still be read and removed.
func (s *Session) FailStorageWrites() {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	s.store.failWrites = true
}

// AssertStored reads the object and verifies its recorded length and digest.
func (s *Session) AssertStored(a storage.Attachment) {
	s.t.Helper()
	if _, _, err := a.Read(s); err != nil {
		s.t.Fatalf("attachment %s[%d].%s: %v", a.Record, a.ID, a.Field, err)
	}
}

type testStore struct {
	mu         sync.Mutex
	objects    map[string][]byte
	failWrites bool
}

func (s *testStore) Put(ctx context.Context, key string, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.failWrites {
		return errors.New("apptest: simulated storage write failure")
	}
	if _, exists := s.objects[key]; exists {
		return fs.ErrExist
	}
	s.objects[key] = bytes.Clone(body)
	return nil
}

func (s *testStore) Get(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, exists := s.objects[key]
	if !exists {
		return nil, fs.ErrNotExist
	}
	if maxBytes <= 0 || int64(len(body)) > maxBytes {
		return nil, errors.New("apptest: invalid object size")
	}
	return bytes.Clone(body), nil
}

func (s *testStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := s.objects[key]; !exists {
		return fs.ErrNotExist
	}
	delete(s.objects, key)
	return nil
}
