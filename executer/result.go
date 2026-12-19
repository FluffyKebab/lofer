package executer

import (
	"fmt"

	"github.com/FluffyKebab/lofer/parser"
	"github.com/FluffyKebab/lofer/typechecker"
)

type StatementResult interface {
	fmt.Stringer
	GetError() error
}

// TypeDeclResult is the result of executing a type declaration (`axiom name: T;` or `theorem name: T;`).
type TypeDeclResult struct {
	Decl parser.TypeDecl
	Err  error
}

func (r TypeDeclResult) GetError() error {
	return r.Err
}

func (r TypeDeclResult) String() string {
	if r.Err != nil {
		return fmt.Sprintf("line %d: %s %s : %v [ERROR: %v]", r.Decl.Line, r.Decl.Kind, r.Decl.Name, r.Decl.Type, r.Err)
	}
	return fmt.Sprintf("line %d: declared %s %s : %v", r.Decl.Line, r.Decl.Kind, r.Decl.Name, r.Decl.Type)
}

// ValueDefResult is the result of checking a proof/value definition (`name = expr;`).
type ValueDefResult struct {
	Def          parser.ValueDef
	ExpectedType typechecker.Expr
	Err          error
}

func (r ValueDefResult) GetError() error {
	return r.Err
}

func (r ValueDefResult) String() string {
	if r.Err != nil {
		if r.ExpectedType != nil {
			return fmt.Sprintf("line %d: %s = %v : %v [ERROR: %v]", r.Def.Line, r.Def.Name, r.Def.Value, r.ExpectedType, r.Err)
		}
		return fmt.Sprintf("line %d: %s = %v [ERROR: %v]", r.Def.Line, r.Def.Name, r.Def.Value, r.Err)
	}
	return fmt.Sprintf("line %d: proved %s : %v", r.Def.Line, r.Def.Name, r.ExpectedType)
}

// ErrorResult represents an execution error not tied to a specific TypeDecl or ValueDef.
type ErrorResult struct {
	Err error
}

func (r ErrorResult) GetError() error {
	return r.Err
}

func (r ErrorResult) String() string {
	return fmt.Sprintf("error: %v", r.Err)
}
