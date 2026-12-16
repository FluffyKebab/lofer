package lexer

import (
	"errors"
	"fmt"
)

var ErrUnexpectedChar = errors.New("unexpected character")

// LexError reports an invalid or malformed character encountered while lexing.
type LexError struct {
	Line    int
	Column  int
	Rune    rune
	Message string
}

func (e LexError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("line %d, col %d: unexpected character %q (%s)", e.Line, e.Column, e.Rune, e.Message)
	}
	return fmt.Sprintf("line %d, col %d: unexpected character %q", e.Line, e.Column, e.Rune)
}

func (e LexError) Unwrap() error {
	return ErrUnexpectedChar
}
