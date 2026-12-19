package parser

import (
	"fmt"

	"github.com/FluffyKebab/lofer/lexer"
	"github.com/FluffyKebab/lofer/typechecker"
)

type expressionParser struct {
	l  *lexer.Lexer
	vt *variableTracker
}

func newExpressionParser(l *lexer.Lexer, vt *variableTracker) *expressionParser {
	if vt == nil {
		vt = newVariableTracker()
	}

	return &expressionParser{
		l:  l,
		vt: vt,
	}
}

// parse parses the entire input stream as a single expression, verifying no trailing tokens remain.
func (p *expressionParser) parse() (typechecker.Expr, error) {
	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type == lexer.TokenEOF {
		return nil, ParseError{
			Token:   tok,
			Message: "empty expression",
			Cause:   ErrEmptyExpression,
		}
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	tok, err = p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type != lexer.TokenEOF {
		return nil, ParseError{
			Token:   tok,
			Message: fmt.Sprintf("unexpected trailing token %s", tok),
			Cause:   ErrUnexpectedToken,
		}
	}

	return expr, nil
}

func (p *expressionParser) parseExpr() (typechecker.Expr, error) {
	return p.parseArrow()
}

// parseArrow parses right-associative implication: a -> b.
func (p *expressionParser) parseArrow() (typechecker.Expr, error) {
	left, err := p.parseOr()
	if err != nil {
		return nil, err
	}

	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type == lexer.TokenArrow {
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		p.vt.bindAnonymous()
		defer p.vt.unbindVariable()

		right, err := p.parseArrow()
		if err != nil {
			return nil, err
		}
		return typechecker.Pi{Domain: left, Codomain: right}, nil
	}

	return left, nil
}

// parseOr parses right-associative disjunction / sum: a || b.
func (p *expressionParser) parseOr() (typechecker.Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type == lexer.TokenOr {
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		right, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		return typechecker.Sum{Left: left, Right: right}, nil
	}

	return left, nil
}

// parseAnd parses right-associative non-dependent conjunction / sigma: a && b.
func (p *expressionParser) parseAnd() (typechecker.Expr, error) {
	left, err := p.parseApp()
	if err != nil {
		return nil, err
	}

	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type == lexer.TokenAnd {
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		p.vt.bindAnonymous()
		defer p.vt.unbindVariable()

		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		return typechecker.Sigma{First: left, Second: right}, nil
	}

	return left, nil
}

// parseApp parses left-associative function application by juxtaposition: f x y.
func (p *expressionParser) parseApp() (typechecker.Expr, error) {
	expr, err := p.parseAtom()
	if err != nil {
		return nil, err
	}

	for {
		tok, err := p.l.Peek()
		if err != nil {
			return nil, err
		}
		if !canStartAtom(tok.Type) {
			break
		}
		arg, err := p.parseAtom()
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

func (p *expressionParser) parseAtom() (typechecker.Expr, error) {
	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}

	switch tok.Type {
	case lexer.TokenUniverse:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		return typechecker.Type{}, nil

	case lexer.TokenFalse:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		return typechecker.False{}, nil

	case lexer.TokenIdent:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		if idx, ok := p.vt.getVariableNum(tok.Literal); ok {
			return typechecker.Variable{Index: idx}, nil
		}
		return typechecker.Atom{Name: tok.Literal}, nil

	case lexer.TokenLParen:
		return p.parseParenOrPair()

	case lexer.TokenLambda:
		return p.parseLambda()

	case lexer.TokenLet:
		return p.parseLet()

	case lexer.TokenPi:
		return p.parseDependentBinder(true)

	case lexer.TokenSigma:
		return p.parseDependentBinder(false)

	case lexer.TokenFst:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		arg, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		return typechecker.Fst{Pair: arg}, nil

	case lexer.TokenSnd:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		arg, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		return typechecker.Snd{Pair: arg}, nil

	case lexer.TokenInl:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		arg, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		return typechecker.Inl{Value: arg}, nil

	case lexer.TokenInr:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		arg, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		return typechecker.Inr{Value: arg}, nil

	case lexer.TokenAbsurd:
		if _, err := p.l.ReadNext(); err != nil {
			return nil, err
		}
		arg, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		return typechecker.Absurd{Proof: arg}, nil

	case lexer.TokenCase:
		return p.parseCase()

	default:
		return nil, ParseError{
			Token:   tok,
			Message: fmt.Sprintf("unexpected token %s", tok),
			Cause:   ErrUnexpectedToken,
		}
	}
}

// parseParenOrPair parses either a grouped expression `(expr)` or a pair `(first, second)`.
func (p *expressionParser) parseParenOrPair() (typechecker.Expr, error) {
	if _, err := p.l.ReadNext(); err != nil { // consume '('
		return nil, err
	}

	first, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type == lexer.TokenComma {
		if _, err := p.l.ReadNext(); err != nil { // consume ','
			return nil, err
		}
		second, err := p.parseExpr()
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
func (p *expressionParser) parseLambda() (typechecker.Expr, error) {
	if _, err := p.l.ReadNext(); err != nil { // consume 'l'
		return nil, err
	}

	if _, err := p.expect(lexer.TokenDot); err != nil {
		return nil, err
	}
	nameTok, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	p.vt.bindVariable(nameTok.Literal)
	defer p.vt.unbindVariable()

	body, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return typechecker.Lambda{Body: body}, nil
}

// parseLet parses `let <ident> [: <type>] = <value>; <body>`.
func (p *expressionParser) parseLet() (typechecker.Expr, error) {
	if _, err := p.l.ReadNext(); err != nil { // consume 'let'
		return nil, err
	}

	nameTok, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	var varType typechecker.Expr
	tok, err := p.l.Peek()
	if err != nil {
		return nil, err
	}
	if tok.Type == lexer.TokenColon {
		if _, err := p.l.ReadNext(); err != nil { // consume ':'
			return nil, err
		}
		varType, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(lexer.TokenAssign); err != nil {
		return nil, err
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenSemicolon); err != nil {
		return nil, err
	}

	p.vt.bindVariable(nameTok.Literal)
	defer p.vt.unbindVariable()

	body, err := p.parseExpr()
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
func (p *expressionParser) parseDependentBinder(isPi bool) (typechecker.Expr, error) {
	if _, err := p.l.ReadNext(); err != nil { // consume Pi/All or Sigma/Ex/Exist
		return nil, err
	}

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

	domain, err := p.parseAtom()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}

	p.vt.bindVariable(nameTok.Literal)
	defer p.vt.unbindVariable()

	body, err := p.parseExpr()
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
func (p *expressionParser) parseCase() (typechecker.Expr, error) {
	if _, err := p.l.ReadNext(); err != nil { // consume 'case'
		return nil, err
	}

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}

	scrutinee, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenComma); err != nil {
		return nil, err
	}

	leftBranch, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenComma); err != nil {
		return nil, err
	}

	rightBranch, err := p.parseExpr()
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

func (p *expressionParser) expect(typ lexer.TokenType) (lexer.Token, error) {
	tok, err := p.l.Peek()
	if err != nil {
		return lexer.Token{}, err
	}
	if tok.Type != typ {
		return lexer.Token{}, ParseError{
			Token:   tok,
			Message: fmt.Sprintf("expected %s, got %s", typ, tok),
			Cause:   ErrUnexpectedToken,
		}
	}
	return p.l.ReadNext()
}
