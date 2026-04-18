// Section 4: Goroutines & Channels
// Java analogy:
//   goroutine = a very cheap thread (Thread.start() but 2KB stack vs 1MB)
//   channel   = a typed, blocking queue between goroutines (like BlockingQueue)
//   go func() = launches goroutine (non-blocking, like CompletableFuture.runAsync)
//   ch <- val  = send to channel (blocks until receiver is ready)
//   <-ch       = receive from channel (blocks until sender sends)
package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("worker %d starting\n", id)
	// simulate work
	fmt.Printf("worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg) // launch goroutine — like Thread.start()
	}

	wg.Wait() // like thread.join() — wait for all goroutines
	fmt.Println("all workers done")
}
