package memcache

import (
	"testing"
	"time"
)

func TestGetSetDelete(t *testing.T) {
	c := New[string, int](10, time.Minute)

	if _, ok := c.Get("a"); ok {
		t.Error("empty cache should miss")
	}
	c.Set("a", 1)
	c.Set("a", 2)
	if v, ok := c.Get("a"); !ok || v != 2 {
		t.Errorf("got (%d, %t), want (2, true)", v, ok)
	}
	c.Delete("a")
	c.Delete("missing")
	if _, ok := c.Get("a"); ok {
		t.Error("deleted key should miss")
	}
}

func TestExpiry(t *testing.T) {
	const ttl = 50 * time.Millisecond
	c := New[string, int](10, ttl)
	c.Set("a", 1)
	time.Sleep(2 * ttl)
	if v, ok := c.Get("a"); ok || v != 0 {
		t.Errorf("got (%d, %t), want (0, false)", v, ok)
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	c := New[string, int](2, time.Minute)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Get("a")
	c.Set("c", 3)

	if _, ok := c.Get("b"); ok {
		t.Error("least recently used entry should be evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Error("recently used entry should be kept")
	}
}
