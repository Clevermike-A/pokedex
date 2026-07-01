package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{key: "https://api.com", val: []byte("testdata")},
	}

	for _, c := range cases {
		cache := NewCache(interval)
		cache.Add(c.key, c.val)
		actual, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected to find key %s", c.key)
		}
		if string(actual) != string(c.val) {
			t.Errorf("expected value %s, got %s", string(c.val), string(actual))
		}
	}
}
