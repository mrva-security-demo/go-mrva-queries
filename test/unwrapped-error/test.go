package main

import (
	"errors"
	"fmt"
	"os"
)

// --- NON_COMPLIANT: returning errors without wrapping ---

// NON_COMPLIANT: returning raw error from os.Open
func readFile(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return err // NON_COMPLIANT
	}
	return nil
}

// NON_COMPLIANT: returning raw error from os.Stat
func checkFile(path string) error {
	_, err := os.Stat(path)
	if err != nil {
		return err // NON_COMPLIANT
	}
	return nil
}

// NON_COMPLIANT: returning raw error from a nested call
func processFile(path string) error {
	err := readFile(path)
	if err != nil {
		return err // NON_COMPLIANT
	}
	return nil
}

// NON_COMPLIANT: returning raw error in named return
func namedReturn(path string) (result string, err error) {
	_, err = os.Open(path)
	if err != nil {
		return "", err // NON_COMPLIANT
	}
	return "ok", nil
}

// NON_COMPLIANT: returning error created with errors.New but not wrapping caller context
func validate(name string) error {
	if name == "" {
		return errors.New("name is required") // NON_COMPLIANT (debatable, but raw)
	}
	return nil
}

// NON_COMPLIANT: returning raw error from fmt.Errorf without %w verb
func readConfig(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("config error: %v", err) // NON_COMPLIANT — uses %v, not %w
	}
	return nil
}

// NON_COMPLIANT: returning raw error in else branch
func loadData(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err == nil {
		_ = f
		return nil, nil
	} else {
		return nil, err // NON_COMPLIANT
	}
}

// NON_COMPLIANT: assigning error to a new variable and returning it unwrapped
func aliasedError(path string) error {
	_, err := os.Open(path)
	openErr := err
	if openErr != nil {
		return openErr // NON_COMPLIANT
	}
	return nil
}

// --- COMPLIANT: returning properly wrapped errors ---

// COMPLIANT: wrapping error with fmt.Errorf and %w
func readFileWrapped(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("readFileWrapped: failed to open %s: %w", path, err)
	}
	return nil
}

// COMPLIANT: wrapping error with fmt.Errorf and %w from os.Stat
func checkFileWrapped(path string) error {
	_, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("checkFileWrapped: %w", err)
	}
	return nil
}

// COMPLIANT: wrapping a nested call error
func processFileWrapped(path string) error {
	err := readFileWrapped(path)
	if err != nil {
		return fmt.Errorf("processFileWrapped: %w", err)
	}
	return nil
}

// COMPLIANT: returning nil (no error)
func alwaysSucceeds() error {
	return nil
}

// COMPLIANT: handling the error instead of returning it
func handleError(path string) {
	_, err := os.Open(path)
	if err != nil {
		fmt.Println("handled:", err)
	}
}

// COMPLIANT: returning a custom sentinel error
var ErrNotFound = errors.New("not found")

func findItem(id int) error {
	if id <= 0 {
		return fmt.Errorf("findItem: %w", ErrNotFound)
	}
	return nil
}

// COMPLIANT: wrapping with a custom error type
type AppError struct {
	Op  string
	Err error
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func openWithContext(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return &AppError{Op: "openWithContext", Err: err}
	}
	return nil
}

// COMPLIANT: joining multiple errors (Go 1.20+)
func multiStep(path string) error {
	var errs []error
	if _, err := os.Open(path); err != nil {
		errs = append(errs, fmt.Errorf("open: %w", err))
	}
	if _, err := os.Stat(path); err != nil {
		errs = append(errs, fmt.Errorf("stat: %w", err))
	}
	return errors.Join(errs...)
}

func main() {}
