package executer

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNoMoreStatements = errors.New("no more statements to execute")
	ErrUnknownStatement = errors.New("unknown statement type")
	ErrAlreadyDeclared  = errors.New("global already declared")
	ErrUnprovedTheorem  = errors.New("unproved theorem")
)

// AlreadyDeclaredError is returned when a TypeDecl redeclares an existing global name.
type AlreadyDeclaredError struct {
	Name string
}

func (e AlreadyDeclaredError) Error() string {
	return fmt.Sprintf("global %q is already declared", e.Name)
}

func (e AlreadyDeclaredError) Unwrap() error {
	return ErrAlreadyDeclared
}

// UnprovedTheoremError is returned when an expression references a theorem that has not been proved yet.
type UnprovedTheoremError struct {
	Name string
}

func (e UnprovedTheoremError) Error() string {
	return fmt.Sprintf("cannot use unproved theorem %q", e.Name)
}

func (e UnprovedTheoremError) Unwrap() error {
	return ErrUnprovedTheorem
}

// UnprovedTheoremsError is returned when a file finishes with one or more theorems left unproved.
type UnprovedTheoremsError struct {
	Names []string
}

func (e UnprovedTheoremsError) Error() string {
	return fmt.Sprintf("unproved theorem(s): %s", strings.Join(e.Names, ", "))
}

func (e UnprovedTheoremsError) Unwrap() error {
	return ErrUnprovedTheorem
}
