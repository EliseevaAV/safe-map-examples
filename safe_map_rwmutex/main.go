package main

import (
	"fmt"
	"sync"
)

type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		m: make(map[string]int),
	}
}

func (s *SafeMap) Set(key string, value int) {
	s.mu.Lock()
	s.m[key] = value
	s.mu.Unlock()
}

func (s *SafeMap) Get(key string) (int, bool) {
	s.mu.RLock()
	v, ok := s.m[key]
	s.mu.RUnlock()
	return v, ok
}

func (s *SafeMap) Len() int {
	s.mu.RLock()
	n := len(s.m)
	s.mu.RUnlock()
	return n
}

func main() {
	sm := NewSafeMap()
	var wg sync.WaitGroup

	writers := 10
	perWriter := 1000

	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perWriter; j++ {
				key := fmt.Sprintf("k-%d-%d", id, j)
				sm.Set(key, id*j)
			}
		}(i)
	}

	readers := 5
	wg.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			for t := 0; t < writers*perWriter/10; t++ {
				_ = sm.Len()
			}
		}()
	}

	wg.Wait()
	fmt.Println("done, len =", sm.Len())
}
