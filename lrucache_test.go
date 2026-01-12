package lru3

import "testing"

func TestGetCorrectValues(t *testing.T) {
	c := NewLRUCache(3)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	if value := c.Get("x"); value != -1 {
		t.Errorf("Expected -1 for non-existent key 'x', got %v", value)
	}
}
