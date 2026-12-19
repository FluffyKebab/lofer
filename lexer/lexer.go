package lexer

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

type Lexer struct {
	inputStream io.RuneReader
	cur         Token
	curErr      error
	hasCur      bool
	buffered    rune
	hasBuffered bool
	eof         bool
	line        int
	column      int
}

// NewLexer creates a Lexer reading runes from r.
func NewLexer(r io.RuneReader) *Lexer {
	return &Lexer{
		inputStream: r,
		line:        1,
		column:      0,
	}
}

// NewLexerFromReader creates a Lexer from any io.Reader, wrapping it with bufio.NewReader if needed.
func NewLexerFromReader(r io.Reader) *Lexer {
	if rr, ok := r.(io.RuneReader); ok {
		return NewLexer(rr)
	}
	return NewLexer(bufio.NewReader(r))
}

// NewLexerFromString creates a Lexer over an in-memory string.
func NewLexerFromString(s string) *Lexer {
	return NewLexer(strings.NewReader(s))
}

// ReadNext returns the next token from the input stream, consuming any peeked token first.
// At end of input, it returns Token{Type: TokenEOF} and a nil error.
func (l *Lexer) ReadNext() (Token, error) {
	if l.hasCur {
		l.hasCur = false
		err := l.curErr
		l.curErr = nil
		return l.cur, err
	}

	return l.nextToken()
}

// Peek returns the next token from the input stream without consuming it.
func (l *Lexer) Peek() (Token, error) {
	if !l.hasCur {
		l.cur, l.curErr = l.nextToken()
		l.hasCur = true
	}

	return l.cur, l.curErr
}

func (l *Lexer) nextToken() (Token, error) {
	if err := l.skipWhitespaceAndComments(); err != nil {
		return Token{}, err
	}

	r, ok, err := l.nextRune()
	if err != nil {
		return Token{}, err
	}
	if !ok {
		return Token{Type: TokenEOF, Line: l.line, Column: l.column + 1}, nil
	}

	startLine, startCol := l.line, l.column

	switch r {
	case ':':
		return Token{Type: TokenColon, Literal: ":", Line: startLine, Column: startCol}, nil
	case ';':
		return Token{Type: TokenSemicolon, Literal: ";", Line: startLine, Column: startCol}, nil
	case '.':
		return Token{Type: TokenDot, Literal: ".", Line: startLine, Column: startCol}, nil
	case ',':
		return Token{Type: TokenComma, Literal: ",", Line: startLine, Column: startCol}, nil
	case '(':
		return Token{Type: TokenLParen, Literal: "(", Line: startLine, Column: startCol}, nil
	case ')':
		return Token{Type: TokenRParen, Literal: ")", Line: startLine, Column: startCol}, nil
	case '=':
		return Token{Type: TokenAssign, Literal: "=", Line: startLine, Column: startCol}, nil
	case '-':
		return l.readTwoCharOp(r, '>', TokenArrow, "->", startLine, startCol)
	case '&':
		return l.readTwoCharOp(r, '&', TokenAnd, "&&", startLine, startCol)
	case '|':
		return l.readTwoCharOp(r, '|', TokenOr, "||", startLine, startCol)
	}

	if isIdentStart(r) {
		lit, err := l.readIdentifier(r)
		if err != nil {
			return Token{}, err
		}
		return Token{
			Type:    LookupIdent(lit),
			Literal: lit,
			Line:    startLine,
			Column:  startCol,
		}, nil
	}

	return Token{}, LexError{
		Line:   startLine,
		Column: startCol,
		Rune:   r,
	}
}

func (l *Lexer) peekRune() (rune, bool, error) {
	if l.hasBuffered {
		return l.buffered, true, nil
	}
	if l.eof {
		return 0, false, nil
	}

	r, _, err := l.inputStream.ReadRune()
	if err != nil {
		if errors.Is(err, io.EOF) {
			l.eof = true
			return 0, false, nil
		}
		return 0, false, err
	}

	l.buffered = r
	l.hasBuffered = true
	return r, true, nil
}

func (l *Lexer) nextRune() (rune, bool, error) {
	r, ok, err := l.peekRune()
	if err != nil || !ok {
		return 0, false, err
	}

	l.hasBuffered = false
	if r == '\n' {
		l.line++
		l.column = 0
	} else {
		l.column++
	}

	return r, true, nil
}

func (l *Lexer) skipWhitespaceAndComments() error {
	for {
		r, ok, err := l.peekRune()
		if err != nil || !ok {
			return err
		}

		if isWhitespace(r) {
			if _, _, err := l.nextRune(); err != nil {
				return err
			}
			continue
		}

		if r == '/' {
			if _, _, err := l.nextRune(); err != nil {
				return err
			}
			slashLine, slashCol := l.line, l.column

			next, hasNext, err := l.peekRune()
			if err != nil {
				return err
			}
			if !hasNext || next != '/' {
				return LexError{
					Line:    slashLine,
					Column:  slashCol,
					Rune:    '/',
					Message: "expected '//' for line comment",
				}
			}

			// Consume second '/' and everything up to (and including) '\n' or EOF.
			for {
				c, ok, err := l.nextRune()
				if err != nil || !ok || c == '\n' {
					if err != nil {
						return err
					}
					break
				}
			}
			continue
		}

		return nil
	}
}

func (l *Lexer) readIdentifier(first rune) (string, error) {
	var b strings.Builder
	b.WriteRune(first)

	for {
		r, ok, err := l.peekRune()
		if err != nil {
			return "", err
		}
		if !ok || !isIdentPart(r) {
			break
		}
		if _, _, err := l.nextRune(); err != nil {
			return "", err
		}
		b.WriteRune(r)
	}

	return b.String(), nil
}

func (l *Lexer) readTwoCharOp(first, expectedSecond rune, tokType TokenType, lit string, startLine, startCol int) (Token, error) {
	next, ok, err := l.peekRune()
	if err != nil {
		return Token{}, err
	}
	if !ok || next != expectedSecond {
		return Token{}, LexError{
			Line:    startLine,
			Column:  startCol,
			Rune:    first,
			Message: "expected '" + lit + "'",
		}
	}
	if _, _, err := l.nextRune(); err != nil {
		return Token{}, err
	}
	return Token{Type: tokType, Literal: lit, Line: startLine, Column: startCol}, nil
}

func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\r' || r == '\n'
}

func isIdentStart(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_'
}

func isIdentPart(r rune) bool {
	return isIdentStart(r) || (r >= '0' && r <= '9')
}
