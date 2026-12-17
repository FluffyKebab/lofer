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
	first := tokens[0]

	switch first.Type {
	case lexer.TokenAxiom, lexer.TokenTheorem:
		kind := DeclAxiom
		if first.Type == lexer.TokenTheorem {
			kind = DeclTheorem
		}
		return p.parseTypeDecl(kind, tokens)

	case lexer.TokenIdent:
		return p.parseValueDef(tokens)

	default:
		return nil, ParseError{
			Token:   first,
			Message: fmt.Sprintf("expected 'axiom', 'theorem', or identifier at start of statement, got %s", first),
			Cause:   ErrUnexpectedToken,
		}
	}
}

func (p *Parser) parseTypeDecl(kind DeclKind, tokens []lexer.Token) (Statement, error) {
	if len(tokens) < 2 {
		return nil, ParseError{
			Token:   tokens[0],
			Message: fmt.Sprintf("incomplete %s declaration", kind),
			Cause:   ErrUnexpectedToken,
		}
	}

	nameTok := tokens[1]
	if nameTok.Type != lexer.TokenIdent {
		return nil, ParseError{
			Token:   nameTok,
			Message: fmt.Sprintf("expected identifier after %q, got %s", kind, nameTok),
			Cause:   ErrUnexpectedToken,
		}
	}

	if len(tokens) < 3 {
		return nil, ParseError{
			Token:   tokens[0],
			Message: fmt.Sprintf("incomplete %s declaration", kind),
			Cause:   ErrUnexpectedToken,
		}
	}

	colonTok := tokens[2]
	if colonTok.Type != lexer.TokenColon {
		return nil, ParseError{
			Token:   colonTok,
			Message: fmt.Sprintf("expected ':' after %q, got %s", nameTok.Literal, colonTok),
			Cause:   ErrUnexpectedToken,
		}
	}

	if len(tokens) < 4 {
		return nil, ParseError{
			Token:   tokens[0],
			Message: fmt.Sprintf("incomplete %s declaration", kind),
			Cause:   ErrUnexpectedToken,
		}
	}

	expr, err := newExpressionParser(tokens[3:]).parse(newVariableTracker())
	if err != nil {
		return nil, err
	}

	return TypeDecl{
		Kind: kind,
		Name: nameTok.Literal,
		Type: expr,
		Line: tokens[0].Line,
	}, nil
}

func (p *Parser) parseValueDef(tokens []lexer.Token) (Statement, error) {
	if len(tokens) < 3 {
		return nil, ParseError{
			Token:   tokens[0],
			Message: "incomplete statement",
			Cause:   ErrUnexpectedToken,
		}
	}

	nameTok := tokens[0]
	opTok := tokens[1]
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

	expr, err := newExpressionParser(tokens[2:]).parse(newVariableTracker())
	if err != nil {
		return nil, err
	}

	return ValueDef{
		Name:  nameTok.Literal,
		Value: expr,
		Line:  nameTok.Line,
	}, nil
}
