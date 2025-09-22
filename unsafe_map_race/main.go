package main

import (
	"fmt"
	"sync"
)

func main() {
	m := make(map[string]int)
	var wg sync.WaitGroup

	writers := 10
	perWriter := 1000

	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perWriter; j++ {
				key := fmt.Sprintf("k-%d-%d", id, j)
				m[key] = id * j
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("done, len =", len(m))
}
