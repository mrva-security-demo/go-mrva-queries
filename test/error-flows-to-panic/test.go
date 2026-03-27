package main

import (
	"fmt"
	"os"
)

// NON-COMPLIANT: error flows directly to panic
func testErrorDirectlyToPanic() {
	_, err := os.Open("missing.txt")
	panic(err) // $ hasValueFlow="err"
}

// NON-COMPLIANT: error converted to string then panicked
func testErrorStringToPanic() {
	_, err := os.Open("missing.txt")
	panic(err.Error()) // $ hasValueFlow="err"
}

// NON-COMPLIANT: error wrapped in fmt.Sprintf then panicked
func testErrorWrappedToPanic() {
	_, err := os.Open("missing.txt")
	panic(fmt.Sprintf("failed: %v", err)) // $ hasValueFlow="err"
}

// COMPLIANT: error is handled properly
func testErrorHandledCorrectly() {
	_, err := os.Open("missing.txt")
	if err != nil {
		fmt.Println("handled:", err)
		return
	}
}

// COMPLIANT: non-error panics
func testNonErrorPanic() {
	panic("something went wrong")
}

func main() {}
