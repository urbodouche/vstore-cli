package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
)

var (
	ErrEmptyID     = errors.New("id is required")
	ErrDimMismatch = errors.New("vector dimension mismatch")
)

type Entry struct {
	ID     string    `json:"id"`
	Vector []float64 `json:"vector"`
}

type Match struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

type Store struct {
	path    string
	entries map[string]Entry
	dim     int
}

func OpenStore(path string) (*Store, error) {
	s := &Store{path: path, entries: make(map[string]Entry)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read store: %w", err)
	}
	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("decode store: %w", err)
	}
	for _, e := range entries {
		if e.ID == "" {
			return nil, errors.New("decode store: empty id")
		}
		if err := validateVector(e.Vector); err != nil {
			return nil, fmt.Errorf("decode store: %s: %w", e.ID, err)
		}
		if s.dim == 0 {
			s.dim = len(e.Vector)
		} else if len(e.Vector) != s.dim {
			return nil, fmt.Errorf("%w: %s", ErrDimMismatch, e.ID)
		}
		s.entries[e.ID] = Entry{ID: e.ID, Vector: append([]float64(nil), e.Vector...)}
	}
	return s, nil
}

func (s *Store) Put(id string, vec []float64) error {
	if id == "" {
		return ErrEmptyID
	}
	if err := validateVector(vec); err != nil {
		return err
	}
	if s.dim == 0 {
		s.dim = len(vec)
	} else if len(vec) != s.dim {
		return fmt.Errorf("%w: want %d got %d", ErrDimMismatch, s.dim, len(vec))
	}
	s.entries[id] = Entry{ID: id, Vector: append([]float64(nil), vec...)}
	return s.save()
}

func (s *Store) Get(id string) (Entry, bool) {
	e, ok := s.entries[id]
	if !ok {
		return Entry{}, false
	}
	return Entry{ID: e.ID, Vector: append([]float64(nil), e.Vector...)}, true
}

func (s *Store) Delete(id string) (bool, error) {
	if _, ok := s.entries[id]; !ok {
		return false, nil
	}
	delete(s.entries, id)
	if err := s.save(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) List() []Entry {
	out := make([]Entry, 0, len(s.entries))
	for _, e := range s.entries {
		out = append(out, Entry{ID: e.ID, Vector: append([]float64(nil), e.Vector...)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) Search(query []float64, k int) ([]Match, error) {
	if err := validateVector(query); err != nil {
		return nil, err
	}
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	if s.dim != 0 && len(query) != s.dim {
		return nil, fmt.Errorf("%w: want %d got %d", ErrDimMismatch, s.dim, len(query))
	}
	matches := make([]Match, 0, len(s.entries))
	for _, e := range s.entries {
		matches = append(matches, Match{ID: e.ID, Score: cosine(query, e.Vector)})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > k {
		matches = matches[:k]
	}
	return matches, nil
}

func validateVector(vec []float64) error {
	if len(vec) == 0 {
		return errors.New("vector is empty")
	}
	for _, value := range vec {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return errors.New("vector values must be finite")
		}
	}
	return nil
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.List(), "", "  ")
	if err != nil {
		return fmt.Errorf("encode store: %w", err)
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".vstore-*.json")
	if err != nil {
		return fmt.Errorf("create temp store: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp store: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync temp store: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp store: %w", err)
	}
	if err := os.Rename(name, s.path); err != nil {
		return fmt.Errorf("replace store: %w", err)
	}
	return nil
}
