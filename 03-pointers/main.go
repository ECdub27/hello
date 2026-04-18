// Section 3: Pointers
// Java analogy:
//   In Java, objects are always reference types — you never think about this.
//   In Go, everything is a value by default. Pointers let you share & mutate.
//   &x  = get the memory address of x  (like passing an object reference)
//   *x  = dereference — read/write the value at that address
//   When to use: large structs, mutation across functions, optional values (nil)
package main

import "fmt"

type Counter struct {
	count int
}

// Without pointer: mutates a copy — caller never sees the change
func incrementByValue(c Counter) {
	c.count++
}

// With pointer: mutates the original — like Java object methods
func incrementByPointer(c *Counter) {
	c.count++
}

func main() {
	c := Counter{}
	incrementByValue(c)
	fmt.Println("after value:", c.count) // 0 — unchanged

	incrementByPointer(&c)
	fmt.Println("after pointer:", c.count) // 1 — changed
}
