package pokecache

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestAddAndGet(t *testing.T) {
	cases := map[string]struct {
		key string
		val []byte
	}{
		"Simple key and value": { key: "https://some.random.key", val: []byte("some random values") },
		"Empty value": { key: "https://some.random.key", val: []byte("") },
		"Empty key": { key: "", val: []byte("some random values") },
		"Empty key and value": { key: "", val: []byte("") },
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cache := NewCache(5 * time.Second)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			diff := cmp.Diff(c.val, val)
			
			if !ok {
				t.Fatalf("Expected to find key %s in cache", c.key)
			}

			if diff != "" {
				t.Fatal(diff)
			}
		})
	}
}

func TestGetNonExistentKey(t *testing.T) {
	cache := NewCache(5 * time.Second)
	val, ok := cache.Get("https://some.random.key")
	diff := cmp.Diff([]byte(nil), val)

	if ok {
		t.Fatal("Expected to not find key in cache")
	}

	if diff != "" {
		t.Fatal(diff)
	}
}

func TestReapLoop(t *testing.T) {
	baseTime := 10 * time.Millisecond
	waitTime := baseTime + 10 * time.Millisecond
	key := "https://some.random.key"

	cache := NewCache(baseTime)
	cache.Add(key, []byte("some random values"))
	
	_, ok := cache.Get(key)
	if !ok {
		t.Fatalf("Expected to find key %s in cache", key)
	}

	time.Sleep(waitTime)

	_, ok = cache.Get(key)
	if ok {
		t.Fatalf("Expected to not find key %s in cache after reap loop", key)
	}
}
