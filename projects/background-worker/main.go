// Project: Background Worker
// Build a job queue processor with:
//   - A job producer that enqueues tasks (e.g. send email, resize image)
//   - A worker pool that pulls and processes jobs concurrently
//   - Retry logic with exponential backoff
//   - Graceful shutdown (finish in-flight jobs before exit)
//
// Suggested packages:
//   go get github.com/hibiken/asynq   (Redis-backed queue, like Sidekiq)
//   — or build from scratch using goroutines + channels (section 9 skills)
package main

import "fmt"

func main() {
	fmt.Println("Project: Background Worker — build a concurrent job processor")
}
