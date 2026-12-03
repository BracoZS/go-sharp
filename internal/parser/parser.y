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
	exprs []ast.Expression
	typ   *ast.TypeSpec
}

%token SEMI
%token VAR CONST PRINT TRUE FALSE NULL
%token TYPE_INT TYPE_FLOAT TYPE_STRING TYPE_BOOL
%token ASSIGN PLUS MINUS STAR SLASH MOD BANG
%token EQ NEQ LT LTE GT GTE AND OR
%token LPAREN RPAREN COMMA QUESTION

%token <str> IDENT INT FLOAT STRING

%type <prog>  program
%type <stmts> stmts
%type <stmt>  stmt
%type <expr>  expr
%type <exprs> arg_list arg_list_opt
%type <typ>   type_spec
%type <str>   base_type

%left OR
%left AND
%left EQ NEQ
%left LT LTE GT GTE
%left PLUS MINUS
%left STAR SLASH MOD
%right UMINUS BANG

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
	| stmts stmt SEMI
		{
			$$ = append($1, $2)
		}
	| stmts SEMI
		{
			$$ = $1
		}
	;

stmt
	: VAR IDENT ASSIGN expr
		{
			$$ = &ast.VarDecl{Name: $2, Value: $4}
		}
	| CONST IDENT ASSIGN expr
		{
			$$ = &ast.ConstDecl{Name: $2, Value: $4}
		}
	| CONST type_spec IDENT ASSIGN expr
		{
			$$ = &ast.ConstDecl{Name: $3, Type: $2, Value: $5}
		}
	| type_spec IDENT ASSIGN expr
		{
			$$ = &ast.VarDecl{Name: $2, Type: $1, Value: $4}
		}
	| type_spec IDENT
		{
			$$ = &ast.VarDecl{Name: $2, Type: $1}
		}
	| IDENT ASSIGN expr
		{
			$$ = &ast.AssignStmt{Name: $1, Value: $3}
		}
	| PRINT LPAREN arg_list_opt RPAREN
		{
			$$ = &ast.PrintStmt{Args: $3}
		}
	;

type_spec
	: base_type
		{
			$$ = &ast.TypeSpec{Name: $1, Nullable: false}
		}
	| base_type QUESTION
		{
			$$ = &ast.TypeSpec{Name: $1, Nullable: true}
		}
	;

base_type
	: TYPE_INT    { $$ = "int" }
	| TYPE_FLOAT  { $$ = "float" }
	| TYPE_STRING { $$ = "string" }
	| TYPE_BOOL   { $$ = "bool" }
	;

arg_list_opt
	: /* empty */
		{
			$$ = nil
		}
	| arg_list
		{
			$$ = $1
		}
	;

arg_list
	: expr
		{
			$$ = []ast.Expression{$1}
		}
	| arg_list COMMA expr
		{
			$$ = append($1, $3)
		}
	;

expr
	: INT
		{
			$$ = &ast.IntLit{Raw: $1}
		}
	| FLOAT
		{
			$$ = &ast.FloatLit{Raw: $1}
		}
	| STRING
		{
			$$ = &ast.StringLit{Value: $1}
		}
	| TRUE
		{
			$$ = &ast.BoolLit{Value: true}
		}
	| FALSE
		{
			$$ = &ast.BoolLit{Value: false}
		}
	| NULL
		{
			$$ = &ast.NullLit{}
		}
	| IDENT
		{
			$$ = &ast.Ident{Name: $1}
		}
	| LPAREN expr RPAREN
		{
			$$ = $2
		}
	| MINUS expr %prec UMINUS
		{
			$$ = &ast.UnaryExpr{Op: "-", Expr: $2}
		}
	| BANG expr
		{
			$$ = &ast.UnaryExpr{Op: "!", Expr: $2}
		}
	| expr PLUS expr
		{
			$$ = &ast.BinaryExpr{Op: "+", Left: $1, Right: $3}
		}
	| expr MINUS expr
		{
			$$ = &ast.BinaryExpr{Op: "-", Left: $1, Right: $3}
		}
	| expr STAR expr
		{
			$$ = &ast.BinaryExpr{Op: "*", Left: $1, Right: $3}
		}
	| expr SLASH expr
		{
			$$ = &ast.BinaryExpr{Op: "/", Left: $1, Right: $3}
		}
	| expr MOD expr
		{
			$$ = &ast.BinaryExpr{Op: "%", Left: $1, Right: $3}
		}
	| expr EQ expr
		{
			$$ = &ast.BinaryExpr{Op: "==", Left: $1, Right: $3}
		}
	| expr NEQ expr
		{
			$$ = &ast.BinaryExpr{Op: "!=", Left: $1, Right: $3}
		}
	| expr LT expr
		{
			$$ = &ast.BinaryExpr{Op: "<", Left: $1, Right: $3}
		}
	| expr LTE expr
		{
			$$ = &ast.BinaryExpr{Op: "<=", Left: $1, Right: $3}
		}
	| expr GT expr
		{
			$$ = &ast.BinaryExpr{Op: ">", Left: $1, Right: $3}
		}
	| expr GTE expr
		{
			$$ = &ast.BinaryExpr{Op: ">=", Left: $1, Right: $3}
		}
	| expr AND expr
		{
			$$ = &ast.BinaryExpr{Op: "&&", Left: $1, Right: $3}
		}
	| expr OR expr
		{
			$$ = &ast.BinaryExpr{Op: "||", Left: $1, Right: $3}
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
	case lexer.TokenSemi:
		return SEMI
	case lexer.TokenVar:
		return VAR
	case lexer.TokenConst:
		return CONST
	case lexer.TokenPrint:
		return PRINT
	case lexer.TokenTrue:
		return TRUE
	case lexer.TokenFalse:
		return FALSE
	case lexer.TokenNull:
		return NULL
	case lexer.TokenTypeInt:
		return TYPE_INT
	case lexer.TokenTypeFloat:
		return TYPE_FLOAT
	case lexer.TokenTypeString:
		return TYPE_STRING
	case lexer.TokenTypeBool:
		return TYPE_BOOL
	case lexer.TokenAssign:
		return ASSIGN
	case lexer.TokenPlus:
		return PLUS
	case lexer.TokenMinus:
		return MINUS
	case lexer.TokenStar:
		return STAR
	case lexer.TokenSlash:
		return SLASH
	case lexer.TokenMod:
		return MOD
	case lexer.TokenBang:
		return BANG
	case lexer.TokenEq:
		return EQ
	case lexer.TokenNeq:
		return NEQ
	case lexer.TokenLt:
		return LT
	case lexer.TokenLte:
		return LTE
	case lexer.TokenGt:
		return GT
	case lexer.TokenGte:
		return GTE
	case lexer.TokenAnd:
		return AND
	case lexer.TokenOr:
		return OR
	case lexer.TokenLParen:
		return LPAREN
	case lexer.TokenRParen:
		return RPAREN
	case lexer.TokenComma:
		return COMMA
	case lexer.TokenQuestion:
		return QUESTION
	case lexer.TokenIdent:
		lval.str = tok.Literal
		return IDENT
	case lexer.TokenInt:
		lval.str = tok.Literal
		return INT
	case lexer.TokenFloat:
		lval.str = tok.Literal
		return FLOAT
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
