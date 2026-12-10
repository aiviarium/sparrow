package lru

import "testing"

func TestEvictsLeastRecentlyUsedByCost(t *testing.T) {
	c := New(10, func(s string) int { return len(s) })
	c.Put("a", "1234")
	c.Put("b", "1234")
	if _, ok := c.Get("a"); !ok { // a is now the most recent
		t.Fatal("a missing")
	}
	c.Put("c", "1234") // 12 > 10: b, the least recent, goes
	if _, ok := c.Get("b"); ok {
		t.Fatal("b kept past the limit")
	}
	for _, k := range []string{"a", "c"} {
		if _, ok := c.Get(k); !ok {
			t.Fatalf("%s evicted", k)
		}
	}
}

func TestSkipsWhatCostsMoreThanTheCache(t *testing.T) {
	c := New(3, func(s string) int { return len(s) })
	c.Put("big", "12345")
	if _, ok := c.Get("big"); ok {
		t.Fatal("a value over the limit was kept")
	}
	c.Put("k", "1")
	c.Put("k", "123") // a held key keeps its value
	if v, _ := c.Get("k"); v != "1" {
		t.Fatalf("got %q", v)
	}
}
