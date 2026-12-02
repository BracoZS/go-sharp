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
	TokenPrint
	TokenString
	TokenLParen
	TokenRParen
)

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

// Lexer scans .gos source code into tokens.
type Lexer struct {
	src    string
	offset int
	line   int
	col    int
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
	l.skipWhitespaceAndComments()

	pos := Position{Line: l.line, Column: l.col}
	if l.offset >= len(l.src) {
		return Token{Kind: TokenEOF, Pos: pos}
	}

	r := l.peek()
	switch r {
	case '(':
		l.advance()
		return Token{Kind: TokenLParen, Literal: "(", Pos: pos}
	case ')':
		l.advance()
		return Token{Kind: TokenRParen, Literal: ")", Pos: pos}
	case '"':
		return l.scanString(pos)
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

func (l *Lexer) skipWhitespaceAndComments() {
	for l.offset < len(l.src) {
		r := l.peek()
		if unicode.IsSpace(r) {
			l.advance()
			continue
		}
		if r == '/' && l.peekNext() == '/' {
			for l.offset < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
			continue
		}
		break
	}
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
	if ident == "print" {
		return Token{Kind: TokenPrint, Literal: ident, Pos: pos}
	}
	return Token{
		Kind:    TokenIllegal,
		Literal: fmt.Sprintf("unknown identifier %q", ident),
		Pos:     pos,
	}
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
