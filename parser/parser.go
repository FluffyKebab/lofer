package parser

import (
	"fmt"

	"lofer/lexer"
)

type Parser struct {
	lexer *lexer.Lexer
}

func NewParser(l *lexer.Lexer) *Parser {
	return &Parser{lexer: l}
}

func (p *Parser) Parse() ([]Statement, error) {
	tokens, err := p.lexer.TokenizeAll()
	if err != nil {
		return nil, err
	}

	ep := newExpressionParser(tokens)
	statements := make([]Statement, 0)

	for {
		for ep.peek().Type == lexer.TokenSemicolon {
			ep.next()
		}
		if ep.peek().Type == lexer.TokenEOF {
			break
		}

		stmt, err := p.parseStatement(ep)
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)

		switch ep.peek().Type {
		case lexer.TokenSemicolon:
			ep.next()
		case lexer.TokenEOF:
			return statements, nil
		default:
			tok := ep.peek()
			return nil, ParseError{
				Token:   tok,
				Message: fmt.Sprintf("unexpected trailing token %s", tok),
				Cause:   ErrUnexpectedToken,
			}
		}
	}

	return statements, nil
}

func isStatementEnd(typ lexer.TokenType) bool {
	return typ == lexer.TokenSemicolon || typ == lexer.TokenEOF
}

func (p *Parser) parseStatement(ep *expressionParser) (Statement, error) {
	first := ep.peek()

	switch first.Type {
	case lexer.TokenAxiom, lexer.TokenTheorem:
		kind := DeclAxiom
		if first.Type == lexer.TokenTheorem {
			kind = DeclTheorem
		}
		return p.parseTypeDecl(kind, ep)

	case lexer.TokenIdent:
		return p.parseValueDef(ep)

	default:
		return nil, ParseError{
			Token:   first,
			Message: fmt.Sprintf("expected 'axiom', 'theorem', or identifier at start of statement, got %s", first),
			Cause:   ErrUnexpectedToken,
		}
	}
}

func (p *Parser) parseTypeDecl(kind DeclKind, ep *expressionParser) (Statement, error) {
	startTok := ep.next() // consume 'axiom' or 'theorem'

	if isStatementEnd(ep.peek().Type) {
		return nil, ParseError{
			Token:   startTok,
			Message: fmt.Sprintf("incomplete %s declaration", kind),
			Cause:   ErrUnexpectedToken,
		}
	}

	nameTok := ep.peek()
	if nameTok.Type != lexer.TokenIdent {
		return nil, ParseError{
			Token:   nameTok,
			Message: fmt.Sprintf("expected identifier after %q, got %s", kind, nameTok),
			Cause:   ErrUnexpectedToken,
		}
	}
	ep.next()

	if isStatementEnd(ep.peek().Type) {
		return nil, ParseError{
			Token:   startTok,
			Message: fmt.Sprintf("incomplete %s declaration", kind),
			Cause:   ErrUnexpectedToken,
		}
	}

	colonTok := ep.peek()
	if colonTok.Type != lexer.TokenColon {
		return nil, ParseError{
			Token:   colonTok,
			Message: fmt.Sprintf("expected ':' after %q, got %s", nameTok.Literal, colonTok),
			Cause:   ErrUnexpectedToken,
		}
	}
	ep.next()

	if isStatementEnd(ep.peek().Type) {
		return nil, ParseError{
			Token:   startTok,
			Message: fmt.Sprintf("incomplete %s declaration", kind),
			Cause:   ErrUnexpectedToken,
		}
	}

	expr, err := ep.parseExpr(newVariableTracker())
	if err != nil {
		return nil, err
	}

	return TypeDecl{
		Kind: kind,
		Name: nameTok.Literal,
		Type: expr,
		Line: startTok.Line,
	}, nil
}

func (p *Parser) parseValueDef(ep *expressionParser) (Statement, error) {
	nameTok := ep.next() // consume identifier

	if isStatementEnd(ep.peek().Type) {
		return nil, ParseError{
			Token:   nameTok,
			Message: "incomplete statement",
			Cause:   ErrUnexpectedToken,
		}
	}

	opTok := ep.peek()
	if opTok.Type == lexer.TokenColon {
		return nil, ParseError{
			Token:   nameTok,
			Message: fmt.Sprintf("type declaration for %q must start with 'axiom' or 'theorem'", nameTok.Literal),
			Cause:   ErrUnexpectedToken,
		}
	}
	if opTok.Type != lexer.TokenAssign {
		return nil, ParseError{
			Token:   opTok,
			Message: fmt.Sprintf("expected '=' after %q, got %s", nameTok.Literal, opTok),
			Cause:   ErrUnexpectedToken,
		}
	}
	ep.next()

	if isStatementEnd(ep.peek().Type) {
		return nil, ParseError{
			Token:   nameTok,
			Message: "incomplete statement",
			Cause:   ErrUnexpectedToken,
		}
	}

	expr, err := ep.parseExpr(newVariableTracker())
	if err != nil {
		return nil, err
	}

	return ValueDef{
		Name:  nameTok.Literal,
		Value: expr,
		Line:  nameTok.Line,
	}, nil
}
