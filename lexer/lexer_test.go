package lexer

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func tokenizeAll(l *Lexer) ([]Token, error) {
	var tokens []Token
	for {
		tok, err := l.ReadNext()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			return tokens, nil
		}
	}
}

func TestDelimitersAndOperators(t *testing.T) {
	input := ": ; . , ( ) = -> && ||"
	got, err := tokenizeAll(NewLexerFromString(input))
	require.NoError(t, err)

	want := []Token{
		{Type: TokenColon, Literal: ":", Line: 1, Column: 1},
		{Type: TokenSemicolon, Literal: ";", Line: 1, Column: 3},
		{Type: TokenDot, Literal: ".", Line: 1, Column: 5},
		{Type: TokenComma, Literal: ",", Line: 1, Column: 7},
		{Type: TokenLParen, Literal: "(", Line: 1, Column: 9},
		{Type: TokenRParen, Literal: ")", Line: 1, Column: 11},
		{Type: TokenAssign, Literal: "=", Line: 1, Column: 13},
		{Type: TokenArrow, Literal: "->", Line: 1, Column: 15},
		{Type: TokenAnd, Literal: "&&", Line: 1, Column: 18},
		{Type: TokenOr, Literal: "||", Line: 1, Column: 21},
		{Type: TokenEOF, Literal: "", Line: 1, Column: 23},
	}

	require.Equal(t, want, got)
}

func TestTightlyPackedOperators(t *testing.T) {
	input := "(p->q)&&p||r"
	got, err := tokenizeAll(NewLexerFromString(input))
	require.NoError(t, err)

	wantTypes := []TokenType{
		TokenLParen, TokenIdent, TokenArrow, TokenIdent, TokenRParen,
		TokenAnd, TokenIdent, TokenOr, TokenIdent,
		TokenEOF,
	}
	gotTypes := make([]TokenType, len(got))
	for i, tok := range got {
		gotTypes[i] = tok.Type
	}
	require.Equal(t, wantTypes, gotTypes)
}

func TestKeywordsAndIdentifiers(t *testing.T) {
	input := "axiom theorem let Type False absurd Pi All Sigma Exist Ex l fst snd inl inr case " +
		"Axiom Theorem Let let1 type false all pi sigma exist ex l1 logic fst_1 scd TypeA _foo x_2"

	got, err := tokenizeAll(NewLexerFromString(input))
	require.NoError(t, err)

	want := []struct {
		typ TokenType
		lit string
	}{
		{TokenAxiom, "axiom"},
		{TokenTheorem, "theorem"},
		{TokenLet, "let"},
		{TokenUniverse, "Type"},
		{TokenFalse, "False"},
		{TokenAbsurd, "absurd"},
		{TokenPi, "Pi"},
		{TokenPi, "All"},
		{TokenSigma, "Sigma"},
		{TokenSigma, "Exist"},
		{TokenSigma, "Ex"},
		{TokenLambda, "l"},
		{TokenFst, "fst"},
		{TokenSnd, "snd"},
		{TokenInl, "inl"},
		{TokenInr, "inr"},
		{TokenCase, "case"},
		// Identifiers (case-sensitive / prefix collisions)
		{TokenIdent, "Axiom"},
		{TokenIdent, "Theorem"},
		{TokenIdent, "Let"},
		{TokenIdent, "let1"},
		{TokenIdent, "type"},
		{TokenIdent, "false"},
		{TokenIdent, "all"},
		{TokenIdent, "pi"},
		{TokenIdent, "sigma"},
		{TokenIdent, "exist"},
		{TokenIdent, "ex"},
		{TokenIdent, "l1"},
		{TokenIdent, "logic"},
		{TokenIdent, "fst_1"},
		{TokenIdent, "scd"},
		{TokenIdent, "TypeA"},
		{TokenIdent, "_foo"},
		{TokenIdent, "x_2"},
		{TokenEOF, ""},
	}

	require.Len(t, got, len(want))
	for i, w := range want {
		require.Equal(t, w.typ, got[i].Type, "token %d (%q)", i, w.lit)
		require.Equal(t, w.lit, got[i].Literal, "token %d", i)
	}
}

func TestCommentsAndWhitespace(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		got, err := tokenizeAll(NewLexerFromString(""))
		require.NoError(t, err)
		require.Equal(t, []Token{{Type: TokenEOF, Line: 1, Column: 1}}, got)
	})

	t.Run("comment only without trailing newline", func(t *testing.T) {
		got, err := tokenizeAll(NewLexerFromString("// just a comment"))
		require.NoError(t, err)
		require.Equal(t, []Token{{Type: TokenEOF, Line: 1, Column: 18}}, got)
	})

	t.Run("multiline with comments and CRLF", func(t *testing.T) {
		input := "// header\r\n\t p: Type; // inline\n// trailing"
		got, err := tokenizeAll(NewLexerFromString(input))
		require.NoError(t, err)

		want := []Token{
			{Type: TokenIdent, Literal: "p", Line: 2, Column: 3},
			{Type: TokenColon, Literal: ":", Line: 2, Column: 4},
			{Type: TokenUniverse, Literal: "Type", Line: 2, Column: 6},
			{Type: TokenSemicolon, Literal: ";", Line: 2, Column: 10},
			{Type: TokenEOF, Literal: "", Line: 3, Column: 12},
		}
		require.Equal(t, want, got)
	})
}

func TestIPLExample(t *testing.T) {
	input := `p: Type;
q: Type;
modus_ponus: ((p -> q) && p) -> q;
modus_ponus = l.and((fst and) (snd and));`

	got, err := tokenizeAll(NewLexerFromString(input))
	require.NoError(t, err)

	want := []Token{
		{Type: TokenIdent, Literal: "p", Line: 1, Column: 1},
		{Type: TokenColon, Literal: ":", Line: 1, Column: 2},
		{Type: TokenUniverse, Literal: "Type", Line: 1, Column: 4},
		{Type: TokenSemicolon, Literal: ";", Line: 1, Column: 8},

		{Type: TokenIdent, Literal: "q", Line: 2, Column: 1},
		{Type: TokenColon, Literal: ":", Line: 2, Column: 2},
		{Type: TokenUniverse, Literal: "Type", Line: 2, Column: 4},
		{Type: TokenSemicolon, Literal: ";", Line: 2, Column: 8},

		{Type: TokenIdent, Literal: "modus_ponus", Line: 3, Column: 1},
		{Type: TokenColon, Literal: ":", Line: 3, Column: 12},
		{Type: TokenLParen, Literal: "(", Line: 3, Column: 14},
		{Type: TokenLParen, Literal: "(", Line: 3, Column: 15},
		{Type: TokenIdent, Literal: "p", Line: 3, Column: 16},
		{Type: TokenArrow, Literal: "->", Line: 3, Column: 18},
		{Type: TokenIdent, Literal: "q", Line: 3, Column: 21},
		{Type: TokenRParen, Literal: ")", Line: 3, Column: 22},
		{Type: TokenAnd, Literal: "&&", Line: 3, Column: 24},
		{Type: TokenIdent, Literal: "p", Line: 3, Column: 27},
		{Type: TokenRParen, Literal: ")", Line: 3, Column: 28},
		{Type: TokenArrow, Literal: "->", Line: 3, Column: 30},
		{Type: TokenIdent, Literal: "q", Line: 3, Column: 33},
		{Type: TokenSemicolon, Literal: ";", Line: 3, Column: 34},

		{Type: TokenIdent, Literal: "modus_ponus", Line: 4, Column: 1},
		{Type: TokenAssign, Literal: "=", Line: 4, Column: 13},
		{Type: TokenLambda, Literal: "l", Line: 4, Column: 15},
		{Type: TokenDot, Literal: ".", Line: 4, Column: 16},
		{Type: TokenIdent, Literal: "and", Line: 4, Column: 17},
		{Type: TokenLParen, Literal: "(", Line: 4, Column: 20},
		{Type: TokenLParen, Literal: "(", Line: 4, Column: 21},
		{Type: TokenFst, Literal: "fst", Line: 4, Column: 22},
		{Type: TokenIdent, Literal: "and", Line: 4, Column: 26},
		{Type: TokenRParen, Literal: ")", Line: 4, Column: 29},
		{Type: TokenLParen, Literal: "(", Line: 4, Column: 31},
		{Type: TokenSnd, Literal: "snd", Line: 4, Column: 32},
		{Type: TokenIdent, Literal: "and", Line: 4, Column: 36},
		{Type: TokenRParen, Literal: ")", Line: 4, Column: 39},
		{Type: TokenRParen, Literal: ")", Line: 4, Column: 40},
		{Type: TokenSemicolon, Literal: ";", Line: 4, Column: 41},
		{Type: TokenEOF, Literal: "", Line: 4, Column: 42},
	}

	require.Equal(t, want, got)
}

func TestFOLExample(t *testing.T) {
	input := `// Domain
entity: Type;
// Premises
all_humans_are_mortal: All.x: entity(human x -> mortal x);
socrates_is_mortal = (all_humans_are_mortal socrates) socrates_is_human;`

	got, err := tokenizeAll(NewLexerFromReader(strings.NewReader(input)))
	require.NoError(t, err)

	want := []Token{
		{Type: TokenIdent, Literal: "entity", Line: 2, Column: 1},
		{Type: TokenColon, Literal: ":", Line: 2, Column: 7},
		{Type: TokenUniverse, Literal: "Type", Line: 2, Column: 9},
		{Type: TokenSemicolon, Literal: ";", Line: 2, Column: 13},

		{Type: TokenIdent, Literal: "all_humans_are_mortal", Line: 4, Column: 1},
		{Type: TokenColon, Literal: ":", Line: 4, Column: 22},
		{Type: TokenPi, Literal: "All", Line: 4, Column: 24},
		{Type: TokenDot, Literal: ".", Line: 4, Column: 27},
		{Type: TokenIdent, Literal: "x", Line: 4, Column: 28},
		{Type: TokenColon, Literal: ":", Line: 4, Column: 29},
		{Type: TokenIdent, Literal: "entity", Line: 4, Column: 31},
		{Type: TokenLParen, Literal: "(", Line: 4, Column: 37},
		{Type: TokenIdent, Literal: "human", Line: 4, Column: 38},
		{Type: TokenIdent, Literal: "x", Line: 4, Column: 44},
		{Type: TokenArrow, Literal: "->", Line: 4, Column: 46},
		{Type: TokenIdent, Literal: "mortal", Line: 4, Column: 49},
		{Type: TokenIdent, Literal: "x", Line: 4, Column: 56},
		{Type: TokenRParen, Literal: ")", Line: 4, Column: 57},
		{Type: TokenSemicolon, Literal: ";", Line: 4, Column: 58},

		{Type: TokenIdent, Literal: "socrates_is_mortal", Line: 5, Column: 1},
		{Type: TokenAssign, Literal: "=", Line: 5, Column: 20},
		{Type: TokenLParen, Literal: "(", Line: 5, Column: 22},
		{Type: TokenIdent, Literal: "all_humans_are_mortal", Line: 5, Column: 23},
		{Type: TokenIdent, Literal: "socrates", Line: 5, Column: 45},
		{Type: TokenRParen, Literal: ")", Line: 5, Column: 53},
		{Type: TokenIdent, Literal: "socrates_is_human", Line: 5, Column: 55},
		{Type: TokenSemicolon, Literal: ";", Line: 5, Column: 72},
		{Type: TokenEOF, Literal: "", Line: 5, Column: 73},
	}

	require.Equal(t, want, got)
}

type failingRuneReader struct {
	err error
}

func (f failingRuneReader) ReadRune() (rune, int, error) {
	return 0, 0, f.err
}

func TestLexerErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantMsg string
		wantCol int
		wantR   rune
	}{
		{
			name:    "single dash",
			input:   "p - q",
			wantMsg: `line 1, col 3: unexpected character '-' (expected '->')`,
			wantCol: 3,
			wantR:   '-',
		},
		{
			name:    "dash at EOF",
			input:   "p -",
			wantMsg: `line 1, col 3: unexpected character '-' (expected '->')`,
			wantCol: 3,
			wantR:   '-',
		},
		{
			name:    "single ampersand",
			input:   "p & q",
			wantMsg: `line 1, col 3: unexpected character '&' (expected '&&')`,
			wantCol: 3,
			wantR:   '&',
		},
		{
			name:    "single pipe",
			input:   "p | q",
			wantMsg: `line 1, col 3: unexpected character '|' (expected '||')`,
			wantCol: 3,
			wantR:   '|',
		},
		{
			name:    "single slash",
			input:   "p / q",
			wantMsg: `line 1, col 3: unexpected character '/' (expected '//' for line comment)`,
			wantCol: 3,
			wantR:   '/',
		},
		{
			name:    "single slash at EOF",
			input:   "/",
			wantMsg: `line 1, col 1: unexpected character '/' (expected '//' for line comment)`,
			wantCol: 1,
			wantR:   '/',
		},
		{
			name:    "unknown symbol",
			input:   "p @ q",
			wantMsg: `line 1, col 3: unexpected character '@'`,
			wantCol: 3,
			wantR:   '@',
		},
		{
			name:    "plus is not a valid operator",
			input:   "p + q",
			wantMsg: `line 1, col 3: unexpected character '+'`,
			wantCol: 3,
			wantR:   '+',
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tokenizeAll(NewLexerFromString(tt.input))
			require.Error(t, err)
			require.ErrorIs(t, err, ErrUnexpectedChar)

			var lexErr LexError
			require.ErrorAs(t, err, &lexErr)
			require.Equal(t, 1, lexErr.Line)
			require.Equal(t, tt.wantCol, lexErr.Column)
			require.Equal(t, tt.wantR, lexErr.Rune)
			require.Equal(t, tt.wantMsg, err.Error())
		})
	}

	t.Run("propagates reader IO error", func(t *testing.T) {
		ioErr := errors.New("boom")
		_, err := NewLexer(failingRuneReader{err: ioErr}).ReadNext()
		require.ErrorIs(t, err, ioErr)
	})
}

func TestPeekAndReadNext(t *testing.T) {
	t.Run("peek is idempotent and matches subsequent ReadNext", func(t *testing.T) {
		l := NewLexerFromString("p -> q")

		tok1, err := l.Peek()
		require.NoError(t, err)
		require.Equal(t, TokenIdent, tok1.Type)
		require.Equal(t, "p", tok1.Literal)

		tok1Again, err := l.Peek()
		require.NoError(t, err)
		require.Equal(t, tok1, tok1Again)

		consumed1, err := l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, tok1, consumed1)

		tok2, err := l.Peek()
		require.NoError(t, err)
		require.Equal(t, TokenArrow, tok2.Type)

		consumed2, err := l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, tok2, consumed2)

		consumed3, err := l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, TokenIdent, consumed3.Type)
		require.Equal(t, "q", consumed3.Literal)

		eof, err := l.Peek()
		require.NoError(t, err)
		require.Equal(t, TokenEOF, eof.Type)
	})

	t.Run("ReadNext without Peek does not duplicate first token", func(t *testing.T) {
		l := NewLexerFromString("a b")

		first, err := l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, "a", first.Literal)

		second, err := l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, "b", second.Literal)

		eof, err := l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, TokenEOF, eof.Type)
	})

	t.Run("Peek propagates lex error without losing previous token", func(t *testing.T) {
		l := NewLexerFromString("a @")

		tok, err := l.Peek()
		require.NoError(t, err)
		require.Equal(t, "a", tok.Literal)

		tok, err = l.ReadNext()
		require.NoError(t, err)
		require.Equal(t, "a", tok.Literal)

		_, err = l.Peek()
		require.ErrorIs(t, err, ErrUnexpectedChar)

		_, err = l.ReadNext()
		require.ErrorIs(t, err, ErrUnexpectedChar)
	})
}
