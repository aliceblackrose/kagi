// Package jsonfile provides persistent, single-writer permission storage.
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
	"slices"
	"sync"

	"github.com/aliceblackrose/kagi"
	"github.com/aliceblackrose/kagi/provider/memory"
)

const version = 1
const maxSize = 16 << 20

var ErrInvalidFile = errors.New("invalid permission file")

type assignment struct {
	Platform string       `json:"platform"`
	Guild    string       `json:"guild,omitempty"`
	ID       string       `json:"id"`
	Grants   []kagi.Grant `json:"grants"`
}

type document struct {
	Version     int          `json:"version"`
	Assignments []assignment `json:"assignments"`
}

// Store persists validated snapshots before publishing them to readers.
// Open exactly one Store per file; external edits and concurrent processes
// are unsupported. The parent directory must already exist and be trusted.
type Store struct {
	mu      sync.RWMutex
	path    string
	doc     document
	current *memory.Store
}

var _ kagi.Provider = (*Store)(nil)

// Open loads a permission file or starts with an empty store if it is absent.
// A malformed file is never silently replaced.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("%w: empty path", ErrInvalidFile)
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	d := document{Version: version}
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
		if err != nil {
			return nil, err
		}
		if len(data) > maxSize {
			return nil, fmt.Errorf("%w: file too large", ErrInvalidFile)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		d = document{}
		if err := dec.Decode(&d); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidFile, err)
		}
		if err := dec.Decode(new(any)); err != io.EOF {
			return nil, fmt.Errorf("%w: trailing JSON", ErrInvalidFile)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	m, err := materialize(d)
	if err != nil {
		return nil, err
	}
	return &Store{path: path, doc: d, current: m}, nil
}

func materialize(d document) (*memory.Store, error) {
	if d.Version != version {
		return nil, fmt.Errorf("%w: unsupported version %d", ErrInvalidFile, d.Version)
	}
	m := memory.New()
	seen := make(map[[3]string]bool)
	for _, a := range d.Assignments {
		key := [3]string{a.Platform, a.Guild, a.ID}
		if seen[key] || len(a.Grants) == 0 {
			return nil, fmt.Errorf("%w: duplicate or empty assignment", ErrInvalidFile)
		}
		seen[key] = true
		var err error
		if a.Guild == "" {
			err = m.SetUser(a.Platform, a.ID, a.Grants...)
		} else {
			err = m.SetRole(a.Platform, a.Guild, a.ID, a.Grants...)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidFile, err)
		}
	}
	return m, nil
}

// SetUser replaces the user assignment; an empty list deletes it.
func (s *Store) SetUser(platform, id string, grants ...kagi.Grant) error {
	return s.set(assignment{Platform: platform, ID: id, Grants: slices.Clone(grants)})
}

// SetRole replaces the guild role assignment; an empty list deletes it.
func (s *Store) SetRole(platform, guild, id string, grants ...kagi.Grant) error {
	if guild == "" {
		return kagi.ErrInvalidSubject
	}
	return s.set(assignment{Platform: platform, Guild: guild, ID: id, Grants: slices.Clone(grants)})
}

func (s *Store) set(a assignment) error {
	if a.Platform == "" || a.ID == "" {
		return kagi.ErrInvalidSubject
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		return ErrInvalidFile
	}
	next := document{Version: version, Assignments: slices.Clone(s.doc.Assignments)}
	next.Assignments = slices.DeleteFunc(next.Assignments, func(b assignment) bool {
		return a.Platform == b.Platform && a.Guild == b.Guild && a.ID == b.ID
	})
	if len(a.Grants) != 0 {
		next.Assignments = append(next.Assignments, a)
	}
	m, err := materialize(next)
	if err != nil {
		return err
	}
	if err := write(s.path, next); err != nil {
		return err
	}
	s.doc, s.current = next, m
	return nil
}

// Resolve reads a stable snapshot without performing disk I/O.
func (s *Store) Resolve(ctx context.Context, subject kagi.Subject, scope kagi.Scope) ([]kagi.Grant, error) {
	s.mu.RLock()
	m := s.current
	s.mu.RUnlock()
	if m == nil {
		return nil, ErrInvalidFile
	}
	return m.Resolve(ctx, subject, scope)
}

func write(path string, d document) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if len(data) > maxSize {
		return fmt.Errorf("%w: file too large", ErrInvalidFile)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".kagi-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
