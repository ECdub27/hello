// Section 6: CLI Tools
// Build a useful command-line tool using the standard `flag` package first,
// then graduate to cobra (github.com/spf13/cobra) for multi-command CLIs.
// Java analogy:
//   flag package = Apache Commons CLI / picocli (but built-in, no deps)
//   cobra        = Spring Shell — subcommands, help text, completions
//
// To add cobra later:
//   cd 06-cli && go get github.com/spf13/cobra
package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "World", "name to greet")
	loud := flag.Bool("loud", false, "shout the greeting")
	flag.Parse()

	greeting := fmt.Sprintf("Hello, %s!", *name)
	if *loud {
		greeting = fmt.Sprintf("HELLO, %s!!!", *name)
	}
	fmt.Println(greeting)
}

// Run: go run . -name Gladys -loud
