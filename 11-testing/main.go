// Section 11: Testing & Quality
// Java analogy:
//   _test.go files  = JUnit test classes (no separate src/test tree)
//   testing.T        = JUnit's test runner / Assertions
//   t.Errorf         = Assertions.assertEquals (but non-fatal, keeps running)
//   t.Fatalf         = fail-fast like assertThrows
//   table tests      = @ParameterizedTest — idiomatic Go, very common
//   go test -bench   = JMH benchmarks
//   go test -cover   = JaCoCo coverage
package main

import "fmt"

func Add(a, b int) int {
	return a + b
}

func main() {
	fmt.Println("Run tests with: go test ./...")
	fmt.Println("Run benchmarks: go test -bench=. ./...")
	fmt.Println("With coverage:  go test -cover ./...")
}
