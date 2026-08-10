package main

import (
	"errors"
	"math"
	"path/filepath"
	"testing"
)

func tempStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	st, err := OpenStore(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return st, path
}

func TestPutGetRoundTrip(t *testing.T) {
	st, path := tempStore(t)
	if err := st.Put("alpha", []float64{1, 0}); err != nil {
		t.Fatalf("put: %v", err)
	}
	entry, ok := st.Get("alpha")
	if !ok || len(entry.Vector) != 2 {
		t.Fatalf("unexpected entry: %+v ok=%v", entry, ok)
	}
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if _, ok := reopened.Get("alpha"); !ok {
		t.Fatal("entry did not persist")
	}
}

func TestDimensionMismatch(t *testing.T) {
	st, _ := tempStore(t)
	if err := st.Put("a", []float64{1, 0}); err != nil {
		t.Fatalf("put a: %v", err)
	}
	err := st.Put("b", []float64{1, 0, 0})
	if !errors.Is(err, ErrDimMismatch) {
		t.Fatalf("want dimension error, got %v", err)
	}
}

func TestSearchOrdersByCosine(t *testing.T) {
	st, _ := tempStore(t)
	for id, vec := range map[string][]float64{
		"alpha": {1, 0},
		"beta":  {0.9, 0.1},
		"gamma": {0, 1},
	} {
		if err := st.Put(id, vec); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}
	matches, err := st.Search([]float64{1, 0}, 2)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(matches) != 2 || matches[0].ID != "alpha" || matches[1].ID != "beta" {
		t.Fatalf("unexpected matches: %+v", matches)
	}
	if math.Abs(matches[0].Score-1) > 1e-9 {
		t.Fatalf("unexpected top score: %f", matches[0].Score)
	}
}

func TestDeletePersists(t *testing.T) {
	st, path := tempStore(t)
	if err := st.Put("alpha", []float64{1}); err != nil {
		t.Fatalf("put: %v", err)
	}
	removed, err := st.Delete("alpha")
	if err != nil || !removed {
		t.Fatalf("delete: removed=%v err=%v", removed, err)
	}
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if _, ok := reopened.Get("alpha"); ok {
		t.Fatal("entry remained after delete")
	}
}

func TestSearchRejectsBadK(t *testing.T) {
	st, _ := tempStore(t)
	if err := st.Put("a", []float64{1}); err != nil {
		t.Fatalf("put: %v", err)
	}
	if _, err := st.Search([]float64{1}, 0); err == nil {
		t.Fatal("expected error for k=0")
	}
}
