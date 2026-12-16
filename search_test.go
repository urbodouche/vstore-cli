package main

import "testing"

func TestSearchTieBreakByID(t *testing.T) {
	st, _ := tempStore(t)
	if err := st.Put("b", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := st.Put("a", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	matches, err := st.Search([]float64{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("got %d matches", len(matches))
	}
	if matches[0].ID != "a" || matches[1].ID != "b" {
		t.Fatalf("unexpected order: %+v", matches)
	}
}

func TestSearchEmptyStore(t *testing.T) {
	st, _ := tempStore(t)
	matches, err := st.Search([]float64{1, 0}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("got %d matches", len(matches))
	}
}
