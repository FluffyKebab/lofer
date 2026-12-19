package parser

import (
	"fmt"

	"lofer/lexer"
	"lofer/typechecker"
)

type expressionParser struct {
	tokens []lexer.Token
	pos    int
}

func newExpressionParser(tokens []lexer.Token) *expressionParser {
	return &expressionParser{
		tokens: tokens,
		pos:    0,
	}
}

// parse parses the entire token slice as a single expression, verifying no trailing tokens remain.
func (p *expressionParser) parse(vt *variableTracker) (typechecker.Expr, error) {
	if vt == nil {
		vt = newVariableTracker()
	}

	if p.peek().Type == lexer.TokenEOF {
		return nil, ParseError{
			Token:   p.peek(),
			Message: "empty expression",
			Cause:   ErrEmptyExpression,
		}
	}

	expr, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}

	if tok := p.peek(); tok.Type != lexer.TokenEOF {
		return nil, ParseError{
			Token:   tok,
			Message: fmt.Sprintf("unexpected trailing token %s", tok),
			Cause:   ErrUnexpectedToken,
		}
	}

	return expr, nil
}

func (p *expressionParser) parseExpr(vt *variableTracker) (typechecker.Expr, error) {
	return p.parseArrow(vt)
}

// parseArrow parses right-associative implication: a -> b.
func (p *expressionParser) parseArrow(vt *variableTracker) (typechecker.Expr, error) {
	left, err := p.parseOr(vt)
	if err != nil {
		return nil, err
	}

	if p.peek().Type == lexer.TokenArrow {
		p.next()
		vt.bindAnonymous()
		defer vt.unbindVariable()

		right, err := p.parseArrow(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Pi{Domain: left, Codomain: right}, nil
	}

	return left, nil
}

// parseOr parses right-associative disjunction / sum: a || b.
func (p *expressionParser) parseOr(vt *variableTracker) (typechecker.Expr, error) {
	left, err := p.parseAnd(vt)
	if err != nil {
		return nil, err
	}

	if p.peek().Type == lexer.TokenOr {
		p.next()
		right, err := p.parseOr(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Sum{Left: left, Right: right}, nil
	}

	return left, nil
}

// parseAnd parses right-associative non-dependent conjunction / sigma: a && b.
func (p *expressionParser) parseAnd(vt *variableTracker) (typechecker.Expr, error) {
	left, err := p.parseApp(vt)
	if err != nil {
		return nil, err
	}

	if p.peek().Type == lexer.TokenAnd {
		p.next()
		vt.bindAnonymous()
		defer vt.unbindVariable()

		right, err := p.parseAnd(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Sigma{First: left, Second: right}, nil
	}

	return left, nil
}

// parseApp parses left-associative function application by juxtaposition: f x y.
func (p *expressionParser) parseApp(vt *variableTracker) (typechecker.Expr, error) {
	expr, err := p.parseAtom(vt)
	if err != nil {
		return nil, err
	}

	for canStartAtom(p.peek().Type) {
		arg, err := p.parseAtom(vt)
		if err != nil {
			return nil, err
		}
		expr = typechecker.App{Fn: expr, Argument: arg}
	}

	return expr, nil
}

func canStartAtom(typ lexer.TokenType) bool {
	switch typ {
	case lexer.TokenUniverse,
		lexer.TokenFalse,
		lexer.TokenIdent,
		lexer.TokenLParen,
		lexer.TokenLambda,
		lexer.TokenLet,
		lexer.TokenPi,
		lexer.TokenSigma,
		lexer.TokenFst,
		lexer.TokenSnd,
		lexer.TokenInl,
		lexer.TokenInr,
		lexer.TokenAbsurd,
		lexer.TokenCase:
		return true
	default:
		return false
	}
}

func (p *expressionParser) parseAtom(vt *variableTracker) (typechecker.Expr, error) {
	tok := p.peek()

	switch tok.Type {
	case lexer.TokenUniverse:
		p.next()
		return typechecker.Type{}, nil

	case lexer.TokenFalse:
		p.next()
		return typechecker.False{}, nil

	case lexer.TokenIdent:
		p.next()
		if idx, ok := vt.getVariableNum(tok.Literal); ok {
			return typechecker.Variable{Index: idx}, nil
		}
		return typechecker.Atom{Name: tok.Literal}, nil

	case lexer.TokenLParen:
		return p.parseParenOrPair(vt)

	case lexer.TokenLambda:
		return p.parseLambda(vt)

	case lexer.TokenLet:
		return p.parseLet(vt)

	case lexer.TokenPi:
		return p.parseDependentBinder(vt, true)

	case lexer.TokenSigma:
		return p.parseDependentBinder(vt, false)

	case lexer.TokenFst:
		p.next()
		arg, err := p.parseAtom(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Fst{Pair: arg}, nil

	case lexer.TokenSnd:
		p.next()
		arg, err := p.parseAtom(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Snd{Pair: arg}, nil

	case lexer.TokenInl:
		p.next()
		arg, err := p.parseAtom(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Inl{Value: arg}, nil

	case lexer.TokenInr:
		p.next()
		arg, err := p.parseAtom(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Inr{Value: arg}, nil

	case lexer.TokenAbsurd:
		p.next()
		arg, err := p.parseAtom(vt)
		if err != nil {
			return nil, err
		}
		return typechecker.Absurd{Proof: arg}, nil

	case lexer.TokenCase:
		return p.parseCase(vt)

	default:
		return nil, ParseError{
			Token:   tok,
			Message: fmt.Sprintf("unexpected token %s", tok),
			Cause:   ErrUnexpectedToken,
		}
	}
}

// parseParenOrPair parses either a grouped expression `(expr)` or a pair `(first, second)`.
func (p *expressionParser) parseParenOrPair(vt *variableTracker) (typechecker.Expr, error) {
	p.next() // consume '('

	first, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}

	if p.peek().Type == lexer.TokenComma {
		p.next() // consume ','
		second, err := p.parseExpr(vt)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.TokenRParen); err != nil {
			return nil, err
		}
		return typechecker.Pair{First: first, Second: second}, nil
	}

	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}
	return first, nil
}

// parseLambda parses `l.<ident> <body>`.
func (p *expressionParser) parseLambda(vt *variableTracker) (typechecker.Expr, error) {
	p.next() // consume 'l'

	if _, err := p.expect(lexer.TokenDot); err != nil {
		return nil, err
	}
	nameTok, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	vt.bindVariable(nameTok.Literal)
	defer vt.unbindVariable()

	body, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}

	return typechecker.Lambda{Body: body}, nil
}

// parseLet parses `let <ident> [: <type>] = <value>; <body>`.
func (p *expressionParser) parseLet(vt *variableTracker) (typechecker.Expr, error) {
	p.next() // consume 'let'

	nameTok, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	var varType typechecker.Expr
	if p.peek().Type == lexer.TokenColon {
		p.next() // consume ':'
		varType, err = p.parseExpr(vt)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(lexer.TokenAssign); err != nil {
		return nil, err
	}

	value, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenSemicolon); err != nil {
		return nil, err
	}

	vt.bindVariable(nameTok.Literal)
	defer vt.unbindVariable()

	body, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}

	return typechecker.Let{
		Type:  varType,
		Value: value,
		Body:  body,
	}, nil
}

// parseDependentBinder parses `Pi.<ident>: <domain>(<body>)` / `All.<ident>: <domain>(<body>)`
// and `Sigma.<ident>: <domain>(<body>)` / `Ex.<ident>: <domain>(<body>)` / `Exist.<ident>: <domain>(<body>)`.
// Domain is parsed as a single atom (simple ident/Type or parenthesized expression) so that
// the `(` introducing the body is never consumed as a function application on the domain.
func (p *expressionParser) parseDependentBinder(vt *variableTracker, isPi bool) (typechecker.Expr, error) {
	p.next() // consume Pi/All or Sigma/Ex/Exist

	if _, err := p.expect(lexer.TokenDot); err != nil {
		return nil, err
	}
	nameTok, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenColon); err != nil {
		return nil, err
	}

	domain, err := p.parseAtom(vt)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}

	vt.bindVariable(nameTok.Literal)
	defer vt.unbindVariable()

	body, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	if isPi {
		return typechecker.Pi{Domain: domain, Codomain: body}, nil
	}
	return typechecker.Sigma{First: domain, Second: body}, nil
}

// parseCase parses `case(<scrutinee>, <leftBranch>, <rightBranch>)`.
func (p *expressionParser) parseCase(vt *variableTracker) (typechecker.Expr, error) {
	p.next() // consume 'case'

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}

	scrutinee, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenComma); err != nil {
		return nil, err
	}

	leftBranch, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenComma); err != nil {
		return nil, err
	}

	rightBranch, err := p.parseExpr(vt)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return typechecker.Case{
		Scrutinee:   scrutinee,
		LeftBranch:  leftBranch,
		RightBranch: rightBranch,
	}, nil
}

func (p *expressionParser) peek() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *expressionParser) next() lexer.Token {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *expressionParser) expect(typ lexer.TokenType) (lexer.Token, error) {
	tok := p.peek()
	if tok.Type != typ {
		return lexer.Token{}, ParseError{
			Token:   tok,
			Message: fmt.Sprintf("expected %s, got %s", typ, tok),
			Cause:   ErrUnexpectedToken,
		}
	}
	return p.next(), nil
}
