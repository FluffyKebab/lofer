package typechecker

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidType     = errors.New("invalid type")
	ErrUndefinedGlobal = errors.New("undefined global")
	ErrUnboundVariable = errors.New("unbound variable")
	ErrCannotInfer     = errors.New("cannot infer type")
	ErrNotPiType       = errors.New("expected Pi type")
	ErrNotSigmaType    = errors.New("expected Sigma type")
	ErrNotSumType      = errors.New("expected Sum type")
)

// UndefinedGlobalError is returned when an Atom refers to a global name not present in the Context.
type UndefinedGlobalError struct {
	Name string
}

func (e UndefinedGlobalError) Error() string {
	return fmt.Sprintf("undefined global %q", e.Name)
}

func (e UndefinedGlobalError) Unwrap() error {
	return ErrUndefinedGlobal
}

// UnboundVariableError is returned when a Variable index is out of bounds for the Context.
type UnboundVariableError struct {
	Index       int
	ContextSize int
}

func (e UnboundVariableError) Error() string {
	return fmt.Sprintf("unbound variable #%d (context size: %d)", e.Index, e.ContextSize)
}

func (e UnboundVariableError) Unwrap() error {
	return ErrUnboundVariable
}

// CannotInferError is returned when an expression's type cannot be inferred without an expected type.
type CannotInferError struct {
	Expr   Expr
	Reason string
}

func (e CannotInferError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("cannot infer type of %q: %s", e.Expr, e.Reason)
	}
	return fmt.Sprintf("cannot infer type of %q", e.Expr)
}

func (e CannotInferError) Unwrap() error {
	return ErrCannotInfer
}

// TypeMismatchError is returned when an expression's type does not match the expected type or kind.
type TypeMismatchError struct {
	Expr     Expr
	Expected Expr
	Got      Expr
	Sentinel error
}

func (e TypeMismatchError) Error() string {
	if e.Expected != nil {
		return fmt.Sprintf("type mismatch for %q: expected %v, got %v", e.Expr, e.Expected, e.Got)
	}
	if e.Sentinel != nil {
		return fmt.Sprintf("type mismatch for %q: %v, got %v", e.Expr, e.Sentinel, e.Got)
	}
	return fmt.Sprintf("type mismatch for %q: got %v", e.Expr, e.Got)
}

func (e TypeMismatchError) Unwrap() []error {
	if e.Sentinel != nil {
		return []error{e.Sentinel, ErrInvalidType}
	}
	return []error{ErrInvalidType}
}

// InvalidApplicationError is returned when applying an expression whose type is not a Pi type.
type InvalidApplicationError struct {
	App    App
	FnType Expr
}

func (e InvalidApplicationError) Error() string {
	return fmt.Sprintf("cannot apply %q of non-Pi type %v in %q", e.App.Fn, e.FnType, e.App)
}

func (e InvalidApplicationError) Unwrap() []error {
	return []error{ErrNotPiType, ErrInvalidType}
}

// InvalidProjectionError is returned when projecting (fst/snd) from an expression whose type is not a Sigma type.
type InvalidProjectionError struct {
	Expr    Expr
	Target  Expr
	GotType Expr
}

func (e InvalidProjectionError) Error() string {
	return fmt.Sprintf("cannot project from %q of non-Sigma type %v in %q", e.Target, e.GotType, e.Expr)
}

func (e InvalidProjectionError) Unwrap() []error {
	return []error{ErrNotSigmaType, ErrInvalidType}
}

// InvalidCaseError is returned when a Case scrutinee does not have a Sum type.
type InvalidCaseError struct {
	Case          Case
	ScrutineeType Expr
}

func (e InvalidCaseError) Error() string {
	return fmt.Sprintf("cannot case split on %q of non-Sum type %v in %q", e.Case.Scrutinee, e.ScrutineeType, e.Case)
}

func (e InvalidCaseError) Unwrap() []error {
	return []error{ErrNotSumType, ErrInvalidType}
}

// TypeCheckError wraps an underlying error with the expression and checking step for debugging.
type TypeCheckError struct {
	Expr     Expr
	Expected Expr
	Detail   string
	Err      error
}

func (e TypeCheckError) Error() string {
	switch {
	case e.Expected != nil && e.Detail != "":
		return fmt.Sprintf("checking %q against %q (%s): %v", e.Expr, e.Expected, e.Detail, e.Err)
	case e.Expected != nil:
		return fmt.Sprintf("checking %q against %q: %v", e.Expr, e.Expected, e.Err)
	case e.Detail != "":
		return fmt.Sprintf("%s in %q: %v", e.Detail, e.Expr, e.Err)
	default:
		return fmt.Sprintf("in %q: %v", e.Expr, e.Err)
	}
}

func (e TypeCheckError) Unwrap() error {
	return e.Err
}
