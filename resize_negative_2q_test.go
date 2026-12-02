package lru

import "testing"

func Test2QResizeNegativeSize(t *testing.T) {
	c, err := New2Q[int, int](2)
	if err != nil {
		t.Fatal(err)
	}
	c.Add(1, 1)
	c.Add(2, 2)
	evicted := c.Resize(-1)
	if evicted != 2 {
		t.Fatalf("evicted = %d, want 2", evicted)
	}
	if c.Len() != 0 {
		t.Fatalf("Len = %d, want 0", c.Len())
	}
}
