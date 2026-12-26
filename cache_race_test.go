package uax

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// checkLRU verifies that the list and the map hold exactly the same entries.
func checkLRU(t *testing.T, l *lruList, entries map[string]*lruEntry) {
	t.Helper()
	n := 0
	var prev *lruEntry
	for e := l.head; e != nil && n <= len(entries); e = e.next {
		if entries[e.key] != e {
			t.Fatalf("list holds an entry for %q that is not in the map", e.key)
		}
		if e.prev != prev {
			t.Fatalf("broken back link at %q", e.key)
		}
		prev = e
		n++
	}
	if n != len(entries) || l.tail != prev {
		t.Fatalf("list has %d entries, map has %d", n, len(entries))
	}
}

// A hit used to promote the entry it had seen before taking the write lock. If
// that entry had been evicted and added again meanwhile, the list lost its other
// entries and the next eviction looped forever with the lock held.
func TestCachesSurviveConcurrentEviction(t *testing.T) {
	p, err := NewParser()
	if err != nil {
		t.Fatal(err)
	}
	cached := NewCachedParser(p, 8)
	sharded := NewShardedCache(p, 2, 8)

	for name, parse := range map[string]func(string) Result{
		"CachedParser": cached.ParseString,
		"ShardedCache": sharded.ParseString,
	} {
		t.Run(name, func(t *testing.T) {
			var wg sync.WaitGroup
			for g := 0; g < 16; g++ {
				wg.Add(1)
				go func(g int) {
					defer wg.Done()
					for i := 0; i < 5000; i++ {
						version := fmt.Sprint((g + i*7) % 24)
						if r := parse("curl/" + version); r.Bot.Version != version {
							t.Errorf("curl/%s: got version %q", version, r.Bot.Version)
							return
						}
					}
				}(g)
			}
			done := make(chan struct{})
			go func() { wg.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(30 * time.Second):
				t.Fatal("cache is stuck")
			}
		})
	}
	if t.Failed() {
		return // a stuck cache still holds its lock
	}

	checkLRU(t, &cached.lru, cached.entries)
	for i := range sharded.shards {
		checkLRU(t, &sharded.shards[i].lru, sharded.shards[i].entries)
	}
}
