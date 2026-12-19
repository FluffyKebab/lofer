package lexer

import "fmt"

type TokenType string

const (
	// Special tokens
	TokenEOF     TokenType = "EOF"
	TokenIllegal TokenType = "ILLEGAL"

	// Identifiers
	TokenIdent TokenType = "IDENT"

	// Keywords
	TokenAxiom    TokenType = "AXIOM"
	TokenTheorem  TokenType = "THEOREM"
	TokenLet      TokenType = "LET"
	TokenUniverse TokenType = "TYPE"
	TokenFalse    TokenType = "FALSE"
	TokenAbsurd   TokenType = "ABSURD"
	TokenPi       TokenType = "PI"
	TokenSigma    TokenType = "SIGMA"
	TokenLambda   TokenType = "LAMBDA"
	TokenFst      TokenType = "FST"
	TokenSnd      TokenType = "SND"
	TokenInl      TokenType = "INL"
	TokenInr      TokenType = "INR"
	TokenCase     TokenType = "CASE"

	// Operators
	TokenArrow  TokenType = "ARROW"
	TokenAnd    TokenType = "AND"
	TokenOr     TokenType = "OR"
	TokenAssign TokenType = "ASSIGN"

	// Delimiters & punctuation
	TokenColon     TokenType = "COLON"
	TokenSemicolon TokenType = "SEMICOLON"
	TokenDot       TokenType = "DOT"
	TokenComma     TokenType = "COMMA"
	TokenLParen    TokenType = "LPAREN"
	TokenRParen    TokenType = "RPAREN"
)

var keywords = map[string]TokenType{
	"axiom":   TokenAxiom,
	"theorem": TokenTheorem,
	"let":     TokenLet,
	"Type":    TokenUniverse,
	"False":  TokenFalse,
	"absurd": TokenAbsurd,
	"Pi":     TokenPi,
	"All":    TokenPi,
	"Sigma":  TokenSigma,
	"Exist":  TokenSigma,
	"Ex":     TokenSigma,
	"l":      TokenLambda,
	"fst":    TokenFst,
	"snd":    TokenSnd,
	"inl":    TokenInl,
	"inr":    TokenInr,
	"case":   TokenCase,
}

// LookupIdent returns the keyword TokenType for ident, or TokenIdent if it is not a keyword.
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TokenIdent
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf("%s(%q) at %d:%d", t.Type, t.Literal, t.Line, t.Column)
}
