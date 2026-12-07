package lexer

import (
	"fmt"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// TokenKind identifies the lexical category of a token.
type TokenKind int

const (
	TokenEOF TokenKind = iota
	TokenIllegal
	TokenSemi

	// Identifiers and literals
	TokenIdent
	TokenInt
	TokenFloat
	TokenString

	// Keywords
	TokenVar
	TokenConst
	TokenPrint
	TokenTrue
	TokenFalse
	TokenNull
	TokenTypeInt
	TokenTypeFloat
	TokenTypeString
	TokenTypeBool
	TokenIf
	TokenElse
	TokenFor
	TokenIn
	TokenWhile
	TokenBreak
	TokenContinue
	TokenFun
	TokenReturn
	TokenStruct
	TokenPublic
	TokenPrivate
	TokenNew
	TokenThis

	// Operators
	TokenAssign // =
	TokenPlus   // +
	TokenMinus  // -
	TokenStar   // *
	TokenSlash  // /
	TokenMod    // %
	TokenBang   // !
	TokenEq     // ==
	TokenNeq    // !=
	TokenLt     // <
	TokenLte    // <=
	TokenGt     // >
	TokenGte    // >=
	TokenAnd    // &&
	TokenOr     // ||
	TokenDotDot // ..

	// Delimiters
	TokenLParen   // (
	TokenRParen   // )
	TokenLBrace   // {
	TokenRBrace   // }
	TokenComma    // ,
	TokenQuestion // ?
	TokenDot      // .
	TokenColon    // :
)

var keywords = map[string]TokenKind{
	"var":      TokenVar,
	"const":    TokenConst,
	"print":    TokenPrint,
	"true":     TokenTrue,
	"false":    TokenFalse,
	"null":     TokenNull,
	"int":      TokenTypeInt,
	"float":    TokenTypeFloat,
	"string":   TokenTypeString,
	"bool":     TokenTypeBool,
	"if":       TokenIf,
	"else":     TokenElse,
	"for":      TokenFor,
	"in":       TokenIn,
	"while":    TokenWhile,
	"break":    TokenBreak,
	"continue": TokenContinue,
	"fun":      TokenFun,
	"return":   TokenReturn,
	"struct":   TokenStruct,
	"public":   TokenPublic,
	"private":  TokenPrivate,
	"new":      TokenNew,
	"this":     TokenThis,
}

// Position tracks 1-based line and column numbers for error reporting.
type Position struct {
	Line   int
	Column int
}

// Token represents a single lexical unit produced by the Lexer.
type Token struct {
	Kind    TokenKind
	Literal string
	Pos     Position
}

// Lexer scans .gos source code into tokens, with Go-style automatic semicolon insertion.
type Lexer struct {
	src        string
	offset     int
	line       int
	col        int
	insertSemi bool
}

// New creates a new Lexer for the given source code.
func New(src string) *Lexer {
	return &Lexer{
		src:  src,
		line: 1,
		col:  1,
	}
}

// NextToken returns the next token from the input.
func (l *Lexer) NextToken() Token {
	for l.offset < len(l.src) {
		r := l.peek()

		if r == '\n' {
			pos := Position{Line: l.line, Column: l.col}
			l.advance()
			if l.insertSemi {
				l.insertSemi = false
				return Token{Kind: TokenSemi, Literal: ";", Pos: pos}
			}
			continue
		}

		if r == ' ' || r == '\t' || r == '\r' {
			l.advance()
			continue
		}

		// Line comment: // ...
		if r == '/' && l.peekNext() == '/' {
			for l.offset < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
			continue
		}

		// Block comment: /* ... */
		if r == '/' && l.peekNext() == '*' {
			pos := Position{Line: l.line, Column: l.col}
			if !l.skipBlockComment() {
				l.insertSemi = false
				return Token{
					Kind:    TokenIllegal,
					Literal: "unterminated block comment",
					Pos:     pos,
				}
			}
			continue
		}

		break
	}

	pos := Position{Line: l.line, Column: l.col}
	if l.offset >= len(l.src) {
		if l.insertSemi {
			l.insertSemi = false
			return Token{Kind: TokenSemi, Literal: ";", Pos: pos}
		}
		return Token{Kind: TokenEOF, Pos: pos}
	}

	tok := l.scanToken(pos)
	l.insertSemi = canEndStatement(tok.Kind)
	return tok
}

func canEndStatement(k TokenKind) bool {
	switch k {
	case TokenIdent, TokenInt, TokenFloat, TokenString,
		TokenTrue, TokenFalse, TokenNull, TokenThis,
		TokenRParen, TokenRBrace,
		TokenBreak, TokenContinue, TokenReturn:
		return true
	default:
		return false
	}
}

func (l *Lexer) scanToken(pos Position) Token {
	r := l.peek()

	switch r {
	case ';':
		l.advance()
		return Token{Kind: TokenSemi, Literal: ";", Pos: pos}
	case '(':
		l.advance()
		return Token{Kind: TokenLParen, Literal: "(", Pos: pos}
	case ')':
		l.advance()
		return Token{Kind: TokenRParen, Literal: ")", Pos: pos}
	case '{':
		l.advance()
		return Token{Kind: TokenLBrace, Literal: "{", Pos: pos}
	case '}':
		l.advance()
		return Token{Kind: TokenRBrace, Literal: "}", Pos: pos}
	case ',':
		l.advance()
		return Token{Kind: TokenComma, Literal: ",", Pos: pos}
	case '?':
		l.advance()
		return Token{Kind: TokenQuestion, Literal: "?", Pos: pos}
	case ':':
		l.advance()
		return Token{Kind: TokenColon, Literal: ":", Pos: pos}
	case '.':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '.' {
			l.advance()
			return Token{Kind: TokenDotDot, Literal: "..", Pos: pos}
		}
		return Token{Kind: TokenDot, Literal: ".", Pos: pos}
	case '+':
		l.advance()
		return Token{Kind: TokenPlus, Literal: "+", Pos: pos}
	case '-':
		l.advance()
		return Token{Kind: TokenMinus, Literal: "-", Pos: pos}
	case '*':
		l.advance()
		return Token{Kind: TokenStar, Literal: "*", Pos: pos}
	case '/':
		l.advance()
		return Token{Kind: TokenSlash, Literal: "/", Pos: pos}
	case '%':
		l.advance()
		return Token{Kind: TokenMod, Literal: "%", Pos: pos}
	case '=':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '=' {
			l.advance()
			return Token{Kind: TokenEq, Literal: "==", Pos: pos}
		}
		return Token{Kind: TokenAssign, Literal: "=", Pos: pos}
	case '!':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '=' {
			l.advance()
			return Token{Kind: TokenNeq, Literal: "!=", Pos: pos}
		}
		return Token{Kind: TokenBang, Literal: "!", Pos: pos}
	case '<':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '=' {
			l.advance()
			return Token{Kind: TokenLte, Literal: "<=", Pos: pos}
		}
		return Token{Kind: TokenLt, Literal: "<", Pos: pos}
	case '>':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '=' {
			l.advance()
			return Token{Kind: TokenGte, Literal: ">=", Pos: pos}
		}
		return Token{Kind: TokenGt, Literal: ">", Pos: pos}
	case '&':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '&' {
			l.advance()
			return Token{Kind: TokenAnd, Literal: "&&", Pos: pos}
		}
		return Token{Kind: TokenIllegal, Literal: "unexpected character '&' (did you mean '&&'?)", Pos: pos}
	case '|':
		l.advance()
		if l.offset < len(l.src) && l.peek() == '|' {
			l.advance()
			return Token{Kind: TokenOr, Literal: "||", Pos: pos}
		}
		return Token{Kind: TokenIllegal, Literal: "unexpected character '|' (did you mean '||'?)", Pos: pos}
	case '"':
		return l.scanString(pos)
	}

	if unicode.IsDigit(r) {
		return l.scanNumber(pos)
	}
	if unicode.IsLetter(r) || r == '_' {
		return l.scanIdentifier(pos)
	}

	l.advance()
	return Token{
		Kind:    TokenIllegal,
		Literal: fmt.Sprintf("unexpected character %q", r),
		Pos:     pos,
	}
}

func (l *Lexer) skipBlockComment() bool {
	l.advance() // '/'
	l.advance() // '*'
	for l.offset < len(l.src) {
		if l.peek() == '*' && l.peekNext() == '/' {
			l.advance()
			l.advance()
			return true
		}
		l.advance()
	}
	return false
}

func (l *Lexer) scanIdentifier(pos Position) Token {
	start := l.offset
	for l.offset < len(l.src) {
		r := l.peek()
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		l.advance()
	}
	ident := l.src[start:l.offset]
	if kw, ok := keywords[ident]; ok {
		return Token{Kind: kw, Literal: ident, Pos: pos}
	}
	return Token{Kind: TokenIdent, Literal: ident, Pos: pos}
}

func (l *Lexer) scanNumber(pos Position) Token {
	start := l.offset
	isFloat := false

	for l.offset < len(l.src) && unicode.IsDigit(l.peek()) {
		l.advance()
	}

	// Only consume '.' as decimal point if followed by a digit (keeps 0..10 range syntax clean).
	if l.offset < len(l.src) && l.peek() == '.' && unicode.IsDigit(l.peekNext()) {
		isFloat = true
		l.advance() // '.'
		for l.offset < len(l.src) && unicode.IsDigit(l.peek()) {
			l.advance()
		}
	}

	raw := l.src[start:l.offset]
	if isFloat {
		return Token{Kind: TokenFloat, Literal: raw, Pos: pos}
	}
	return Token{Kind: TokenInt, Literal: raw, Pos: pos}
}

func (l *Lexer) scanString(pos Position) Token {
	start := l.offset
	l.advance() // opening '"'

	for l.offset < len(l.src) {
		r := l.peek()
		if r == '\\' {
			l.advance()
			if l.offset < len(l.src) {
				l.advance()
			}
			continue
		}
		if r == '"' {
			l.advance() // closing '"'
			raw := l.src[start:l.offset]
			unquoted, err := strconv.Unquote(raw)
			if err != nil {
				return Token{
					Kind:    TokenIllegal,
					Literal: fmt.Sprintf("invalid string literal: %v", err),
					Pos:     pos,
				}
			}
			return Token{Kind: TokenString, Literal: unquoted, Pos: pos}
		}
		if r == '\n' {
			break
		}
		l.advance()
	}

	return Token{
		Kind:    TokenIllegal,
		Literal: "unterminated string literal",
		Pos:     pos,
	}
}

func (l *Lexer) peek() rune {
	r, _ := utf8.DecodeRuneInString(l.src[l.offset:])
	return r
}

func (l *Lexer) peekNext() rune {
	_, size := utf8.DecodeRuneInString(l.src[l.offset:])
	if l.offset+size >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.offset+size:])
	return r
}

func (l *Lexer) advance() rune {
	r, size := utf8.DecodeRuneInString(l.src[l.offset:])
	l.offset += size
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}
