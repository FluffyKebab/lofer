package lofer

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

// TypeMismatchError is returned when an expression's inferred type does not match the expected type.
type TypeMismatchError struct {
	Expr     Expr
	Expected Expr
	Got      Expr
}

func (e TypeMismatchError) Error() string {
	return fmt.Sprintf("type mismatch for %q: expected %v, got %v", e.Expr, e.Expected, e.Got)
}

func (e TypeMismatchError) Unwrap() error {
	return ErrInvalidType
}

// ExpectedPiTypeError is returned when a Lambda is checked against a non-Pi type.
type ExpectedPiTypeError struct {
	Expr Expr
	Got  Expr
}

func (e ExpectedPiTypeError) Error() string {
	return fmt.Sprintf("expected Pi type for %q, got %v", e.Expr, e.Got)
}

func (e ExpectedPiTypeError) Unwrap() []error {
	return []error{ErrNotPiType, ErrInvalidType}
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

// ExpectedSigmaTypeError is returned when a Pair is checked against a non-Sigma type.
type ExpectedSigmaTypeError struct {
	Expr Expr
	Got  Expr
}

func (e ExpectedSigmaTypeError) Error() string {
	return fmt.Sprintf("expected Sigma type for %q, got %v", e.Expr, e.Got)
}

func (e ExpectedSigmaTypeError) Unwrap() []error {
	return []error{ErrNotSigmaType, ErrInvalidType}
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
