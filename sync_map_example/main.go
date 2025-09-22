package main

import (
	"fmt"
	"sync"
)

func main() {
	var m sync.Map
	var wg sync.WaitGroup

	writers := 10
	perWriter := 1000

	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perWriter; j++ {
				key := fmt.Sprintf("k-%d-%d", id, j)
				m.Store(key, id*j)
			}
		}(i)
	}

	wg.Wait()

	count := 0
	m.Range(func(_, _ interface{}) bool {
		count++
		return true
	})
	fmt.Println("done, len =", count)
}
