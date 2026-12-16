package executer

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"lofer/lexer"
	"lofer/parser"
	"lofer/typechecker"
)

type Executer struct {
	statements     []parser.Statement
	ctx            *typechecker.Context
	statementCount int
	inputCount     int
}

func NewExecuter() *Executer {
	return &Executer{
		statements: make([]parser.Statement, 0),
		ctx:        typechecker.EmptyContext(),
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

	return exec.ExecuteAll()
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
		if err := t.Type.HasType(e.ctx, typechecker.Universe{}); err != nil {
			return TypeDeclResult{Decl: t, Err: err}
		}

		e.ctx.AddGlobal(t.Name, t.Type)
		return TypeDeclResult{Decl: t}

	case parser.ValueDef:
		variableType, err := e.ctx.GetGlobal(t.Name)
		if err != nil {
			return ValueDefResult{Def: t, Err: err}
		}

		if err := t.Value.HasType(e.ctx, variableType); err != nil {
			return ValueDefResult{Def: t, ExpectedType: variableType, Err: err}
		}

		return ValueDefResult{Def: t, ExpectedType: variableType}

	default:
		return ErrorResult{Err: fmt.Errorf("%w: %T", ErrUnknownStatement, cur)}
	}
}

func (e *Executer) HasNext() bool {
	return e.statementCount < len(e.statements)
}
