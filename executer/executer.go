package executer

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/FluffyKebab/lofer/lexer"
	"github.com/FluffyKebab/lofer/parser"
	"github.com/FluffyKebab/lofer/typechecker"
)

type Executer struct {
	statements     []parser.Statement
	ctx            *typechecker.Context
	theorems       map[string]bool
	theoremOrder   []string
	statementCount int
	inputCount     int
}

func NewExecuter() *Executer {
	return &Executer{
		statements: make([]parser.Statement, 0),
		ctx:        typechecker.EmptyContext(),
		theorems:   make(map[string]bool),
	}
}

func ExecuteFile(filePath string) []StatementResult {
	f, err := os.Open(filePath)
	if err != nil {
		return []StatementResult{ErrorResult{Err: err}}
	}
	defer f.Close()

	exec := NewExecuter()
	if err := exec.FeedInput(bufio.NewReader(f)); err != nil {
		return []StatementResult{ErrorResult{Err: err}}
	}

	results := exec.ExecuteAll()
	if len(results) == 0 || results[len(results)-1].GetError() == nil {
		if unproved := exec.UnprovedTheorems(); len(unproved) > 0 {
			results = append(results, ErrorResult{Err: UnprovedTheoremsError{Names: unproved}})
		}
	}

	return results
}

func (e *Executer) FeedInput(r io.RuneReader) error {
	newStmts, err := parser.NewParser(lexer.NewLexer(r)).Parse()
	if err != nil {
		return err
	}

	e.statements = append(e.statements, newStmts...)
	e.inputCount++
	return nil
}

func (e *Executer) ExecuteAll() []StatementResult {
	results := make([]StatementResult, 0, len(e.statements)-e.statementCount)
	for e.HasNext() {
		res := e.ExecuteStatement()
		results = append(results, res)

		if res.GetError() != nil {
			break
		}
	}
	return results
}

func (e *Executer) ExecuteStatement() StatementResult {
	if e.statementCount >= len(e.statements) {
		return ErrorResult{Err: ErrNoMoreStatements}
	}

	cur := e.statements[e.statementCount]
	e.statementCount++

	switch t := cur.(type) {
	case parser.TypeDecl:
		if _, err := e.ctx.GetGlobal(t.Name); err == nil {
			return TypeDeclResult{Decl: t, Err: AlreadyDeclaredError{Name: t.Name}}
		}

		if unproved, ok := e.findUnprovedTheorem(t.Type); ok {
			return TypeDeclResult{Decl: t, Err: UnprovedTheoremError{Name: unproved}}
		}

		if err := t.Type.HasType(e.ctx, typechecker.Type{}); err != nil {
			return TypeDeclResult{Decl: t, Err: err}
		}

		e.ctx.AddGlobal(t.Name, t.Type)
		if t.Kind == parser.DeclTheorem {
			e.theorems[t.Name] = false
			e.theoremOrder = append(e.theoremOrder, t.Name)
		}
		return TypeDeclResult{Decl: t}

	case parser.ValueDef:
		variableType, err := e.ctx.GetGlobal(t.Name)
		if err != nil {
			return ValueDefResult{Def: t, Err: err}
		}

		if unproved, ok := e.findUnprovedTheorem(t.Value); ok {
			return ValueDefResult{Def: t, ExpectedType: variableType, Err: UnprovedTheoremError{Name: unproved}}
		}

		if err := t.Value.HasType(e.ctx, variableType); err != nil {
			return ValueDefResult{Def: t, ExpectedType: variableType, Err: err}
		}

		if _, isTheorem := e.theorems[t.Name]; isTheorem {
			e.theorems[t.Name] = true
		}
		return ValueDefResult{Def: t, ExpectedType: variableType}

	default:
		return ErrorResult{Err: fmt.Errorf("%w: %T", ErrUnknownStatement, cur)}
	}
}

func (e *Executer) HasNext() bool {
	return e.statementCount < len(e.statements)
}

// UnprovedTheorems returns the names of all declared theorems that have not yet been proved,
// in declaration order.
func (e *Executer) UnprovedTheorems() []string {
	var unproved []string
	for _, name := range e.theoremOrder {
		if !e.theorems[name] {
			unproved = append(unproved, name)
		}
	}
	return unproved
}

func (e *Executer) findUnprovedTheorem(expr typechecker.Expr) (string, bool) {
	if expr == nil {
		return "", false
	}

	if atom, ok := expr.(typechecker.Atom); ok {
		if proved, isTheorem := e.theorems[atom.Name]; isTheorem && !proved {
			return atom.Name, true
		}
		return "", false
	}

	var found string
	expr.MapSubExprs(func(sub typechecker.Expr) typechecker.Expr {
		if found == "" {
			if name, ok := e.findUnprovedTheorem(sub); ok {
				found = name
			}
		}
		return sub
	})
	return found, found != ""
}
