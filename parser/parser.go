package parser

import (
	"fmt"

	"lofer/lexer"
	"lofer/typechecker"
)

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

type Parser struct {
	lexer *lexer.Lexer
}

func NewParser(l *lexer.Lexer) *Parser {
	return &Parser{lexer: l}
}

func (p *Parser) Parse() ([]Statement, error) {
	statements := make([]Statement, 0)

	for {
		line, done, err := p.readStatementTokens()
		if err != nil {
			return nil, err
		}

		if len(line) > 0 {
			s, err := p.parseStatement(line)
			if err != nil {
				return nil, err
			}
			statements = append(statements, s)
		}

		if done {
			break
		}
	}

	return statements, nil
}

// readStatementTokens reads tokens until ';' or EOF, returning the tokens without the semicolon.
func (p *Parser) readStatementTokens() ([]lexer.Token, bool, error) {
	var tokens []lexer.Token
	for {
		tok, err := p.lexer.ReadNext()
		if err != nil {
			return nil, false, err
		}
		if tok.Type == lexer.TokenEOF {
			return tokens, true, nil
		}
		if tok.Type == lexer.TokenSemicolon {
			return tokens, false, nil
		}
		tokens = append(tokens, tok)
	}
}

func (p *Parser) parseStatement(tokens []lexer.Token) (Statement, error) {
	if len(tokens) < 3 {
		return nil, ParseError{
			Token:   tokens[0],
			Message: "incomplete statement",
			Cause:   ErrUnexpectedToken,
		}
	}

	nameTok := tokens[0]
	if nameTok.Type != lexer.TokenIdent {
		return nil, ParseError{
			Token:   nameTok,
			Message: fmt.Sprintf("expected identifier at start of statement, got %s", nameTok),
			Cause:   ErrUnexpectedToken,
		}
	}

	expr, err := newExpressionParser(tokens[2:]).parse(newVariableTracker())
	if err != nil {
		return nil, err
	}

	opTok := tokens[1]
	switch opTok.Type {
	case lexer.TokenColon:
		return TypeDecl{Name: nameTok.Literal, Type: expr, Line: nameTok.Line}, nil
	case lexer.TokenAssign:
		return ValueDef{Name: nameTok.Literal, Value: expr, Line: nameTok.Line}, nil
	default:
		return nil, ParseError{
			Token:   opTok,
			Message: fmt.Sprintf("expected ':' or '=' after %q, got %s", nameTok.Literal, opTok),
			Cause:   ErrUnexpectedToken,
		}
	}
}
