package lexer

type TokenType string

type Token struct {
	Type    string
	Literal string
	Line    int
}
