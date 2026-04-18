// Section 5: Error Handling
// Java analogy:
//   Go has no exceptions — errors are plain values returned alongside results
//   err != nil  = catch block (but you check it inline, not in try/catch)
//   fmt.Errorf  = new RuntimeException("msg: %w", cause)  (%w wraps the error)
//   errors.Is   = instanceof check for a specific error type in the chain
//   errors.As   = cast to a concrete error type (like catch (MyException e))
package main

import (
	"errors"
	"fmt"
)

type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found", e.Resource)
}

func findUser(id int) (string, error) {
	if id != 1 {
		return "", &NotFoundError{Resource: "user"}
	}
	return "Gladys", nil
}

func getUser(id int) (string, error) {
	name, err := findUser(id)
	if err != nil {
		return "", fmt.Errorf("getUser(%d): %w", id, err) // wrap with context
	}
	return name, nil
}

func main() {
	_, err := getUser(99)
	if err != nil {
		fmt.Println(err)

		var notFound *NotFoundError
		if errors.As(err, &notFound) { // like catch (NotFoundError e)
			fmt.Println("missing resource:", notFound.Resource)
		}
	}
}
