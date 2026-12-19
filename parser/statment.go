package parser

import "github.com/FluffyKebab/lofer/typechecker"

type DeclKind string

const (
	DeclAxiom   DeclKind = "axiom"
	DeclTheorem DeclKind = "theorem"
)

func (k DeclKind) String() string {
	return string(k)
}

type Statement interface {
	statementNode()
}

type TypeDecl struct {
	Kind DeclKind
	Name string
	Type typechecker.Expr
	Line int
}

func (TypeDecl) statementNode() {}

type ValueDef struct {
	Name  string
	Value typechecker.Expr
	Line  int
}

func (ValueDef) statementNode() {}
