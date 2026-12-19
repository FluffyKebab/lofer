package parser

import (
	"errors"
	"fmt"

	"github.com/FluffyKebab/lofer/lexer"
)

var (
	ErrUnexpectedToken = errors.New("unexpected token")
	ErrEmptyExpression = errors.New("empty expression")
)

// ParseError reports a syntax error at a specific token location.
type ParseError struct {
	Token   lexer.Token
	Message string
	Cause   error
}

func (e ParseError) Error() string {
	if e.Token.Line > 0 {
		return fmt.Sprintf("line %d, col %d: %s", e.Token.Line, e.Token.Column, e.Message)
	}
	return e.Message
}

func (e ParseError) Unwrap() error {
	return e.Cause
}
