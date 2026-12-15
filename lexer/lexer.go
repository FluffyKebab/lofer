package lexer

import "io"

type Lexer struct {
	inputStream io.RuneReader
}

func (l *Lexer) ReadNext() (Token, error)
