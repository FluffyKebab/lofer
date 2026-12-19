package parser

import (
	"fmt"

	"github.com/FluffyKebab/lofer/lexer"
)

type Parser struct {
	l *lexer.Lexer
}

func NewParser(l *lexer.Lexer) *Parser {
	return &Parser{l: l}
}

func (p *Parser) Parse() ([]Statement, error) {
	statements := make([]Statement, 0)

	for {
		p.consumeSemicolons()

		tok, err := p.l.Peek()
		if err != nil {
			return nil, err
		}
		if tok.Type == lexer.TokenEOF {
			break
		}

		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)

		if err := p.checkSemicolon(); err != nil {
			return nil, err
		}
	}

	return statements, nil
}

func (p *Parser) parseStatement() (Statement, error) {
	first, err := p.l.Peek()
	if err != nil {
		return nil, err
	}

	switch first.Type {
	case lexer.TokenAxiom, lexer.TokenTheorem:
		kind := DeclAxiom
		if first.Type == lexer.TokenTheorem {
			kind = DeclTheorem
		}
		return p.parseTypeDecl(kind)

	case lexer.TokenIdent:
		return p.parseValueDef()

	default:
		return nil, ParseError{
			Token:   first,
			Message: fmt.Sprintf("expected 'axiom', 'theorem', or identifier at start of statement, got %s", first),
			Cause:   ErrUnexpectedToken,
		}
	}
}

func (p *Parser) parseTypeDecl(kind DeclKind) (Statement, error) {
	startTok, err := p.l.ReadNext() // consume 'axiom' or 'theorem'
	if err != nil {
		return nil, err
	}

	nameTok, err := p.l.ReadNext() // consume identifier
	if err != nil {
		return nil, err
	}
	if nameTok.Type != lexer.TokenIdent {
		return nil, ParseError{
			Token:   nameTok,
			Message: fmt.Sprintf("expected identifier after %q, got %s", kind, nameTok),
			Cause:   ErrUnexpectedToken,
		}
	}

	colonTok, err := p.l.ReadNext() // consume colon
	if err != nil {
		return nil, err
	}
	if colonTok.Type != lexer.TokenColon {
		return nil, ParseError{
			Token:   colonTok,
			Message: fmt.Sprintf("expected ':' after %q, got %s", nameTok.Literal, colonTok),
			Cause:   ErrUnexpectedToken,
		}
	}

	expr, err := newExpressionParser(p.l, newVariableTracker()).parseExpr()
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

func (p *Parser) parseValueDef() (Statement, error) {
	nameTok, err := p.l.ReadNext() // consume identifier
	if err != nil {
		return nil, err
	}

	opTok, err := p.l.ReadNext() // consume =
	if err != nil {
		return nil, err
	}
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

	expr, err := newExpressionParser(p.l, newVariableTracker()).parseExpr()
	if err != nil {
		return nil, err
	}

	return ValueDef{
		Name:  nameTok.Literal,
		Value: expr,
		Line:  nameTok.Line,
	}, nil
}

func (p *Parser) checkSemicolon() error {
	tok, err := p.l.Peek()
	if err != nil {
		return err
	}
	if tok.Type == lexer.TokenSemicolon || tok.Type == lexer.TokenEOF {
		return nil
	}

	return ParseError{
		Token:   tok,
		Message: fmt.Sprintf("unexpected trailing token %s", tok),
		Cause:   ErrUnexpectedToken,
	}
}

func (p *Parser) consumeSemicolons() error {
	for {
		tok, err := p.l.Peek()
		if err != nil {
			return err
		}
		if tok.Type != lexer.TokenSemicolon {
			break
		}

		_, err = p.l.ReadNext()
		if err != nil {
			return err
		}
	}

	return nil
}
