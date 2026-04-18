// Section 2: Structs, Interfaces, Composition & Embedding
// Java analogy:
//   struct        = class with fields but no methods on the type itself
//   interface     = Java interface, but implemented implicitly (no "implements")
//   embedding     = composition over inheritance — embed one struct in another
//   value receiver  (func (a Animal) Speak())  = works on a copy
//   pointer receiver (func (a *Animal) Speak()) = mutates the original (like Java default)
package main

import "fmt"

type Animal struct {
	Name string
}

type Speaker interface {
	Speak() string
}

type Dog struct {
	Animal // embedding — Dog gets Animal's fields for free
}

func (d Dog) Speak() string {
	return d.Name + " says: woof!"
}

func makeSpeak(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	d := Dog{Animal{Name: "Rex"}}
	makeSpeak(d)
}
