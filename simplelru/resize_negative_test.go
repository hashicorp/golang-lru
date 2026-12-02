package simplelru

import "testing"

func TestLRUResizeNegativeSize(t *testing.T) {
	l, err := NewLRU[int, int](2, nil)
	if err != nil {
		t.Fatal(err)
	}
	l.Add(1, 1)
	l.Add(2, 2)
	evicted := l.Resize(-1)
	if evicted != 2 {
		t.Fatalf("evicted = %d, want 2", evicted)
	}
	if l.Len() != 0 {
		t.Fatalf("Len = %d, want 0", l.Len())
	}
	if _, ok := l.Get(1); ok {
		t.Error("key 1 still present after Resize(-1)")
	}
}
