package parser

import "lofer/typechecker"

type Statement interface {
	statementNode()
}

type TypeDecl struct {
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
