// Package jsonfile stores settings in one human-readable JSON object file.
//
// The file maps exact setting names to JSON values. Writes re-read the current
// file, preserve keys the store does not know about, and replace the file by
// writing and syncing a temporary file in the same directory before renaming it
// over the target. The target is never written in place.
//
// There is no interprocess lock or transaction. Sequential writers share the
// file because each write re-reads it, but overlapping writers are
// last-complete-rename-wins and one update can be lost. Go does not promise
// rename atomicity equally on every non-Unix platform or wasm filesystem.
// Applications that need coordinated multi-writer transactions should use the
// SQLite settings store. Browser-hosted wasm also needs a host filesystem; this
// package only guarantees that it compiles there.
package jsonfile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/auron-labs/mygo-framework/v2/settings"
)

// Store serializes access to one JSON settings file. It retains no file handle,
// so it has nothing to close.
type Store struct {
	path   string
	rename func(oldPath, newPath string) error

	mu sync.Mutex
}

var _ settings.Store = (*Store)(nil)

// New constructs a store for path. The parent directory is not created; the
// first write fails if it does not exist.
func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("JSON settings path is required")
	}

	return &Store{path: path, rename: os.Rename}, nil
}

// Read decodes the current file on every call and returns caller-owned bytes.
func (s *Store) Read(ctx context.Context, name string) (json.RawMessage, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, fmt.Errorf("read JSON file setting %q: %w", name, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, false, fmt.Errorf("read JSON file setting %q: %w", name, err)
	}
	object, err := s.loadObject()
	if err != nil {
		return nil, false, fmt.Errorf("read JSON file setting %q: %w", name, err)
	}
	value, found := object[name]
	if !found {
		return nil, false, nil
	}

	return append(json.RawMessage(nil), value...), true, nil
}

// Write validates and persists one JSON value while preserving other keys.
func (s *Store) Write(ctx context.Context, name string, value json.RawMessage) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("write JSON file setting %q: %w", name, err)
	}
	if !json.Valid(value) {
		return fmt.Errorf("write JSON file setting %q: value is not valid JSON", name)
	}
	var compacted bytes.Buffer
	if err := json.Compact(&compacted, value); err != nil {
		return fmt.Errorf("write JSON file setting %q: compact value: %w", name, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("write JSON file setting %q: %w", name, err)
	}
	object, err := s.loadObject()
	if err != nil {
		return fmt.Errorf("write JSON file setting %q: %w", name, err)
	}
	object[name] = append(json.RawMessage(nil), compacted.Bytes()...)
	if err := s.replaceObject(ctx, object); err != nil {
		return fmt.Errorf("write JSON file setting %q: %w", name, err)
	}

	return nil
}

// Delete removes one value. A missing value is already deleted.
func (s *Store) Delete(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("delete JSON file setting %q: %w", name, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("delete JSON file setting %q: %w", name, err)
	}
	object, err := s.loadObject()
	if err != nil {
		return fmt.Errorf("delete JSON file setting %q: %w", name, err)
	}
	if _, found := object[name]; !found {
		return nil
	}
	delete(object, name)
	if err := s.replaceObject(ctx, object); err != nil {
		return fmt.Errorf("delete JSON file setting %q: %w", name, err)
	}

	return nil
}

// loadObject reads the whole object. A missing file contains no values, while
// malformed JSON, null, and non-object JSON are errors rather than input that
// can be silently overwritten.
func (s *Store) loadObject() (map[string]json.RawMessage, error) {
	contents, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read settings file %q: %w", s.path, err)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(contents, &object); err != nil {
		return nil, fmt.Errorf("parse settings file %q: %w", s.path, err)
	}
	if object == nil {
		return nil, fmt.Errorf("parse settings file %q: top level must be a JSON object", s.path)
	}
	for name, value := range object {
		var compacted bytes.Buffer
		if err := json.Compact(&compacted, value); err != nil {
			return nil, fmt.Errorf("parse settings file %q: compact key %q: %w", s.path, name, err)
		}
		object[name] = append(json.RawMessage(nil), compacted.Bytes()...)
	}

	return object, nil
}

// replaceObject encodes the complete object deterministically and atomically
// renames it over the target. encodeObject writes nested values compactly on
// one line so reads return the same bytes that were written.
func (s *Store) replaceObject(ctx context.Context, object map[string]json.RawMessage) error {
	contents := encodeObject(object)
	directory := filepath.Dir(s.path)
	temporary, err := os.CreateTemp(directory, ".mygo-settings-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary settings file: %w", err)
	}
	temporaryPath := temporary.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(temporaryPath)
		}
	}()

	written, err := temporary.Write(contents)
	if err == nil && written != len(contents) {
		err = io.ErrShortWrite
	}
	if err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write temporary settings file: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync temporary settings file: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary settings file: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("commit settings file: %w", err)
	}
	if err := s.rename(temporaryPath, s.path); err != nil {
		return fmt.Errorf("replace settings file %q: %w", s.path, err)
	}
	committed = true

	return nil
}

func encodeObject(object map[string]json.RawMessage) []byte {
	if len(object) == 0 {
		return []byte("{}\n")
	}

	names := make([]string, 0, len(object))
	for name := range object {
		names = append(names, name)
	}
	sort.Strings(names)

	var encoded bytes.Buffer
	encoded.WriteString("{\n")
	for index, name := range names {
		nameJSON, _ := json.Marshal(name)
		encoded.WriteString("  ")
		encoded.Write(nameJSON)
		encoded.WriteString(": ")
		encoded.Write(object[name])
		if index != len(names)-1 {
			encoded.WriteByte(',')
		}
		encoded.WriteByte('\n')
	}
	encoded.WriteString("}\n")

	return encoded.Bytes()
}
