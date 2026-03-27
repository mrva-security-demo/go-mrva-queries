package main

import (
	"errors"
	"os"
	"strings"
)

// Sentinel errors for comparison
var ErrNotFound = errors.New("not found")
var ErrPermission = errors.New("permission denied")

// =============================================================================
// NON-COMPLIANT: error checked by string comparison
// =============================================================================

// NON_COMPLIANT: comparing err.Error() with ==
func testErrorStringEquals() {
	_, err := os.Open("missing.txt")
	if err != nil && err.Error() == "file not found" { // $ hasValueFlow="err"
		return
	}
}

// NON_COMPLIANT: comparing err.Error() with strings.Contains
func testErrorStringContains() {
	_, err := os.Open("missing.txt")
	if err != nil && strings.Contains(err.Error(), "not found") { // $ hasValueFlow="err"
		return
	}
}

// NON_COMPLIANT: comparing err.Error() with strings.HasPrefix
func testErrorStringHasPrefix() {
	_, err := os.Open("missing.txt")
	if err != nil && strings.HasPrefix(err.Error(), "open") { // $ hasValueFlow="err"
		return
	}
}

// NON_COMPLIANT: comparing err.Error() with strings.HasSuffix
func testErrorStringHasSuffix() {
	_, err := os.Open("missing.txt")
	if err != nil && strings.HasSuffix(err.Error(), "denied") { // $ hasValueFlow="err"
		return
	}
}

// NON_COMPLIANT: comparing err.Error() != string
func testErrorStringNotEquals() {
	_, err := os.Open("missing.txt")
	if err != nil && err.Error() != "expected error" { // $ hasValueFlow="err"
		return
	}
}

// NON_COMPLIANT: comparing err.Error() with strings.EqualFold
func testErrorStringEqualFold() {
	_, err := os.Open("missing.txt")
	if err != nil && strings.EqualFold(err.Error(), "Not Found") { // $ hasValueFlow="err"
		return
	}
}

// =============================================================================
// COMPLIANT: using errors.Is / errors.As
// =============================================================================

// COMPLIANT: using errors.Is for sentinel error comparison
func testErrorsIs() {
	_, err := os.Open("missing.txt")
	if err != nil && errors.Is(err, os.ErrNotExist) {
		return
	}
}

// COMPLIANT: using errors.As for type-based error inspection
func testErrorsAs() {
	_, err := os.Open("missing.txt")
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		_ = pathErr.Path
	}
}

// COMPLIANT: comparing error identity with == (not string)
func testErrorIdentityComparison() {
	_, err := os.Open("missing.txt")
	if err == os.ErrNotExist {
		return
	}
}

// COMPLIANT: nil check
func testNilCheck() {
	_, err := os.Open("missing.txt")
	if err != nil {
		return
	}
}

// COMPLIANT: error logged with .Error() but not compared
func testErrorLogged() {
	_, err := os.Open("missing.txt")
	if err != nil {
		_ = err.Error() // just converting, not comparing
	}
}

func main() {}
