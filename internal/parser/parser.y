%{
package parser

import (
	"fmt"

	"github.com/BracoZS/go-sharp/internal/ast"
	"github.com/BracoZS/go-sharp/internal/lexer"
)
%}

%union {
	str   string
	prog  *ast.Program
	stmts []ast.Statement
	stmt  ast.Statement
	expr  ast.Expression
}

%token PRINT LPAREN RPAREN
%token <str> STRING

%type <prog>  program
%type <stmts> stmts
%type <stmt>  stmt
%type <expr>  expr

%%

program
	: stmts
		{
			$$ = &ast.Program{Statements: $1}
			yylex.(*lexerAdapter).result = $$
		}
	;

stmts
	: /* empty */
		{
			$$ = nil
		}
	| stmts stmt
		{
			$$ = append($1, $2)
		}
	;

stmt
	: PRINT LPAREN expr RPAREN
		{
			$$ = &ast.PrintStmt{Value: $3}
		}
	;

expr
	: STRING
		{
			$$ = &ast.StringLit{Value: $1}
		}
	;

%%

type lexerAdapter struct {
	l      *lexer.Lexer
	last   lexer.Token
	result *ast.Program
	err    error
}

func (a *lexerAdapter) Lex(lval *yySymType) int {
	tok := a.l.NextToken()
	a.last = tok

	switch tok.Kind {
	case lexer.TokenEOF:
		return 0
	case lexer.TokenPrint:
		return PRINT
	case lexer.TokenLParen:
		return LPAREN
	case lexer.TokenRParen:
		return RPAREN
	case lexer.TokenString:
		lval.str = tok.Literal
		return STRING
	default:
		a.err = fmt.Errorf("line %d, col %d: %s", tok.Pos.Line, tok.Pos.Column, tok.Literal)
		return 0
	}
}

func (a *lexerAdapter) Error(s string) {
	if a.err == nil {
		a.err = fmt.Errorf("line %d, col %d: %s", a.last.Pos.Line, a.last.Pos.Column, s)
	}
}

// Parse parses .gos source code into an AST using the goyacc-generated parser.
func Parse(src string) (*ast.Program, error) {
	yyErrorVerbose = true
	adapter := &lexerAdapter{l: lexer.New(src)}
	if rc := yyParse(adapter); rc != 0 || adapter.err != nil {
		if adapter.err != nil {
			return nil, adapter.err
		}
		return nil, fmt.Errorf("parse failed with code %d", rc)
	}
	return adapter.result, nil
}
