# Plan for Lexer

## Reference Examples

### IPL example
```
p: Type;
q: Type;
r: Type;

modus_ponus: ((p -> q) && p) -> q;
modus_ponus = l.and((fst and) (scd and));
```

### FOL example
```
// Domain
entity: Type;

// Constants
socrates: entity;

// Predicates
human: entity -> Type;
mortal: entity -> Type;

// Premises
all_humans_are_mortal: All.x: entity(human x -> mortal x);
all_humans_are_mortal: Pi.x: entity(human x -> mortal x);
socrates_is_human: human socrates;

// Conclusion
socrates_is_mortal: mortal socrates;

// Proof
socrates_is_mortal = (all_humans_are_mortal socrates) socrates_is_human;
```

## 1. Goals & Scope

The `lexer` package converts a raw character/byte stream into a sequence of `Token` values with source location metadata (`Line`, `Column`).

**In scope for the lexer:**
- Skipping whitespace and comments (`// ...`).
- Recognizing keywords, identifiers, multi-character operators (`->`, `&&`, `||`), and single-character delimiters.
- Tracking 1-indexed line and column numbers for clear diagnostics.
- Reporting invalid characters or malformed tokens as structured errors.

**Out of scope (left to the parser / elaborator):**
- Operator precedence and associativity (`->`, `&&`, `||`, juxtaposition for `App`).
- Distinguishing global `Atom`s from bound `Variable`s (de Bruijn index resolution).
- Deciding whether trailing semicolons are required or optional.
- Type checking.

---

## 2. Token Types

Every construct in `lofer/typechecker` maps cleanly to a small set of tokens:

### Special
| `TokenType` | Constant | Description |
|---|---|---|
| `EOF` | `TokenEOF` | End of input stream |
| `ILLEGAL` | `TokenIllegal` | Invalid/unrecognized token (if emitting tokens alongside errors) |

### Identifiers
| `TokenType` | Constant | Pattern | Examples |
|---|---|---|---|
| `IDENT` | `TokenIdent` | `[a-zA-Z_][a-zA-Z0-9_]*` (not matching a keyword) | `p`, `entity`, `socrates`, `modus_ponus`, `all_humans_are_mortal`, `x` |

### Keywords (mapped to `typechecker` AST)
| `TokenType` | Constant | Literal(s) | Maps to `typechecker` |
|---|---|---|---|
| `TYPE` | `TokenType_` / `TokenUniverse` | `Type` | `Universe` |
| `FALSE` | `TokenFalse` | `False` | `False` |
| `ABSURD` | `TokenAbsurd` | `absurd` | `Absurd` |
| `PI` | `TokenPi` | `Pi`, `All` | dependent `Pi` (∀) |
| `SIGMA` | `TokenSigma` | `Sigma`, `Ex` | dependent `Sigma` (∃) |
| `LAMBDA` | `TokenLambda` | `l` *(see Open Decisions)* | `Lambda` |
| `FST` | `TokenFst` | `fst` | `Fst` |
| `SND` | `TokenSnd` | `snd` *(or `scd`, see Open Decisions)* | `Snd` |
| `INL` | `TokenInl` | `inl` | `Inl` |
| `INR` | `TokenInr` | `inr` | `Inr` |
| `CASE` | `TokenCase` | `case` | `Case` |

### Operators
| `TokenType` | Constant | Literal | Meaning |
|---|---|---|---|
| `ARROW` | `TokenArrow` | `->` | Non-dependent `Pi` (implication) |
| `AND` | `TokenAnd` | `&&` | Non-dependent `Sigma` (conjunction) |
| `OR` | `TokenOr` | `\|\|` | `Sum` (disjunction) |
| `ASSIGN` | `TokenAssign` | `=` | Proof / term definition |

### Delimiters & Punctuation
| `TokenType` | Constant | Literal | Meaning |
|---|---|---|---|
| `COLON` | `TokenColon` | `:` | Type annotation (`x: entity`, `p: Type`) |
| `SEMICOLON` | `TokenSemicolon` | `;` | Declaration / definition separator |
| `DOT` | `TokenDot` | `.` | Binder separator (`l.x`, `All.x`, `Pi.x`, `Ex.x`) |
| `COMMA` | `TokenComma` | `,` | Pair elements `(a, b)` and `case(s, l, r)` arguments |
| `LPAREN` | `TokenLParen` | `(` | Grouping, application, pairs, binder body |
| `RPAREN` | `TokenRParen` | `)` | Closing paren |

*(Function application `App` uses juxtaposition — e.g. `human x`, `(fst and) (scd and)` — so it requires no dedicated operator token.)*

---

## 3. Token Representation (`token.go`)

Update [token.go](file:///Users/akselwv/go/src/lofer/lexer/token.go):
- Change `Token.Type` from `string` to `TokenType`.
- Add `Column int` alongside `Line int` (both 1-indexed) pointing to the **start** of the token.
- Add `func (t Token) String() string` for readable test failures and debug logs.
- Define a `keywords` lookup table (`map[string]TokenType`) and `LookupIdent(lit string) TokenType` returning the keyword's `TokenType` or `TokenIdent`.

```go
type TokenType string

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}
```

---

## 4. Lexer Architecture (`lexer.go`)

### Stream & Lookahead
`io.ByteReader` provides `ReadByte() (byte, error)` without `UnreadByte()`. Because multi-character tokens (`->`, `&&`, `||`, `//`) and identifier boundaries require peeking 1 byte ahead, `Lexer` should maintain a 1-byte lookahead buffer:

```go
type Lexer struct {
	inputStream io.ByteReader
	buffered    byte
	hasBuffered bool
	eof         bool
	line        int // starts at 1
	column      int // starts at 0, incremented on each consumed byte
}
```

Constructors:
- `NewLexer(r io.ByteReader) *Lexer`
- `NewLexerFromReader(r io.Reader) *Lexer` (wraps with `bufio.NewReader` if `r` does not already implement `io.ByteReader`)
- `NewLexerFromString(s string) *Lexer` (wraps with `strings.NewReader(s)`, which implements `io.ByteReader`)

### Core Methods
1. `nextByte() (byte, bool, error)`
   - Consumes the buffered byte if present, otherwise calls `inputStream.ReadByte()`.
   - Converts `io.EOF` to `(0, false, nil)` and sets `l.eof = true`.
   - Any other I/O error is returned immediately.
   - Updates `line` and `column` (incrementing `line` and resetting `column = 0` on `\n`).
2. `peekByte() (byte, bool, error)`
   - Reads one byte into `buffered` (without advancing `line`/`column`) if not already buffered.
3. `skipWhitespaceAndComments() error`
   - Loops while the next byte is whitespace (`' '`, `'\t'`, `'\r'`, `'\n'`) or starts a `//` line comment.
   - For `/`: peek the next byte; if it is `/`, consume until `'\n'` or EOF and continue skipping. If it is NOT `/`, leave `/` to be reported as an unexpected character error.
4. `readIdentifier(first byte) (string, error)`
   - Accumulates bytes while `isIdentPart(b)` (`a-z`, `A-Z`, `0-9`, `_`) using `peekByte()` before consuming so the terminating byte stays buffered for the next `ReadNext()` call.
5. `ReadNext() (Token, error)`
   - Calls `skipWhitespaceAndComments()`.
   - Reads the next byte; if EOF, returns `Token{Type: TokenEOF, Line: l.line, Column: l.column}, nil`.
   - Records token start `(startLine, startCol)`.
   - Dispatches on the byte:
     - Single-char delimiters: `:`, `;`, `.`, `,`, `(`, `)`, `=`
     - Two-char operators:
       - `-`: must be followed by `>` → `TokenArrow`, else return `LexError`
       - `&`: must be followed by `&` → `TokenAnd`, else return `LexError`
       - `|`: must be followed by `|` → `TokenOr`, else return `LexError`
     - Identifier / keyword start (`isIdentStart(b)`): call `readIdentifier(b)` and `LookupIdent(lit)`
     - Anything else: return `LexError`
6. `TokenizeAll() ([]Token, error)` *(convenience helper)*
   - Calls `ReadNext()` in a loop until `TokenEOF` (including the final `TokenEOF` or omitting it — be consistent and document it; including `TokenEOF` simplifies parsers).

---

## 5. Error Handling (`errors.go` in `lexer`)

Define a structured `LexError` mirroring `typechecker/errors.go`:
- Sentinel errors:
  - `ErrUnexpectedChar = errors.New("unexpected character")`
- Structured error:
  ```go
  type LexError struct {
      Line    int
      Column  int
      Char    byte
      Message string
  }
  ```
- Formats clearly, e.g. `line 4, col 12: unexpected character '-' (expected '->')`.
- Implements `Unwrap() error` returning `ErrUnexpectedChar`.
- Normal EOF returns `(Token{Type: TokenEOF, ...}, nil)` — **not** an error. Underlying reader errors (non-`io.EOF`) are returned directly.

---

## 6. Example Token Streams

### IPL snippet
Input:
```
modus_ponus = l.and((fst and) (scd and));
```
Tokens:
1. `IDENT("modus_ponus")`
2. `ASSIGN("=")`
3. `LAMBDA("l")`
4. `DOT(".")`
5. `IDENT("and")`
6. `LPAREN("(")`
7. `LPAREN("(")`
8. `FST("fst")`
9. `IDENT("and")`
10. `RPAREN(")")`
11. `LPAREN("(")`
12. `SND("scd")`
13. `IDENT("and")`
14. `RPAREN(")")`
15. `RPAREN(")")`
16. `SEMICOLON(";")`
17. `EOF("")`

### FOL snippet
Input:
```
all_humans_are_mortal: All.x: entity(human x -> mortal x);
```
Tokens:
1. `IDENT("all_humans_are_mortal")`
2. `COLON(":")`
3. `PI("All")`
4. `DOT(".")`
5. `IDENT("x")`
6. `COLON(":")`
7. `IDENT("entity")`
8. `LPAREN("(")`
9. `IDENT("human")`
10. `IDENT("x")`
11. `ARROW("->")`
12. `IDENT("mortal")`
13. `IDENT("x")`
14. `RPAREN(")")`
15. `SEMICOLON(";")`
16. `EOF("")`

---

## 7. Open Design Decisions to Confirm

1. **Lambda keyword (`l` vs `lam` / `\` / `λ`):**
   Making `l` a keyword reserves the single-letter identifier `l` everywhere (so you can't name a variable `l`). Alternatives:
   - Keep `l` as a keyword (shortest, matches `l.and(...)`).
   - Use `\` (e.g. `\.and(...)` or `\and. ...`) or `lam` (e.g. `lam.and(...)`) so `l` stays usable as a variable name.

l should be the keyword for lambda

2. **`scd` vs `snd`:**
   The IPL example uses `scd`, while `typechecker/sigma.go` names the struct `Snd` (`snd(...)`). Should the keyword be `snd`, `scd`, or accept both as aliases for `TokenSnd`?

It should be snd

3. **Aliases (`All`/`Pi` and `Ex`/`Sigma`):**
   Mapping `All` and `Pi` to the same `TokenPi` (while preserving the original `Literal`) keeps the parser simpler and lets both IPL/FOL and type-theory styles coexist naturally. Same for `Ex` and `Sigma` → `TokenSigma`.

Yes, aliases like All-Pi and Exist-Sigma should map to TokenPi and TokenSigma

4. **Disjunction operator (`||` vs `+`):**
   `||` pairs symmetrically with `&&` in surface syntax (while `typechecker` prints `+`). Supporting `||` is recommended; confirm if `+` is preferred instead.

Both || and + can alias to the same token as for Pi and All.

5. **Block comments (`/* ... */`):**
   Not shown in the examples — easy to skip initially and add later if needed.

We can skip block comments in first pass.

6. **ASCII vs Unicode:**
   `io.ByteReader` handles ASCII cleanly. If Unicode symbols (`λ`, `→`, `×`, `∀`, `∃`, `⊥`) are wanted later, switch `inputStream` to `io.RuneReader` (which `*bufio.Reader` and `*strings.Reader` also satisfy).

We should make it io.RuneRReader from the start anyways.

---

## 8. Testing Plan (`lexer_test.go`)

1. **Single-character delimiters & operators**: `:`, `;`, `.`, `,`, `(`, `)`, `=`.
2. **Multi-character operators**: `->`, `&&`, `||`, including tightly packed input with no spaces (e.g. `(p->q)&&p`).
3. **Keywords vs identifiers**:
   - Every keyword maps to its expected `TokenType` with original `Literal`.
   - Prefix/suffix collisions stay `TokenIdent` (e.g. `TypeA`, `all`, `pi`, `fst_1`, `logic`, `l1`, `android`).
   - Case sensitivity (`Type` vs `type`, `All` vs `all`, `Pi` vs `pi`, `False` vs `false`).
4. **Comments & whitespace**:
   - `//` comment followed by `\n`, `\r\n`, and `//` at EOF with no trailing newline.
   - Leading/trailing/consecutive whitespace, tabs, empty input, comment-only input.
5. **Line & column tracking**:
   - Verify exact `(Line, Column)` across multi-line input, comments, and multi-char tokens.
6. **Error cases**:
   - Incomplete two-char operators (`-`, `&`, `|`, single `/` at middle of input and at EOF).
   - Unexpected characters (`@`, `$`, `?`, `~`).
   - Underlying `io.ByteReader` error propagation.
7. **End-to-end example programs**:
   - Tokenize the full IPL and FOL examples and assert exact token sequences.
