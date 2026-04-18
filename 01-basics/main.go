// Section 1: Basics — Syntax, Variables, Loops, Functions, Packages & Modules
// Java analogy:
//
//	package main  = public static void main class
//	import        = import statements
//	:=            = var x = ... (type inferred)
//	go.mod        = pom.xml / build.gradle
//	packages      = Java packages, but no class required — just files in a folder
package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
    // Set properties of the predefined Logger, including
    // the log entry prefix and a flag to disable printing
    // the time, source file, and line number.
    log.SetPrefix("greetings: ")
    log.SetFlags(0)
	// A Slice of names. 
	names := []string{"Lij","Abs","Millie","Socks"}

    // Request a greeting message.
    message, err := greetings.Hellos(names)
    // If an error was returned, print it to the console and
    // exit the program.
    if err != nil {
        log.Fatal(err)
    }

    // If no error was returned, print the returned message
    // to the console.
    fmt.Println(message)
}
