%{
package parser

import (
	"fmt"

	"github.com/BracoZS/go-sharp/internal/ast"
	"github.com/BracoZS/go-sharp/internal/lexer"
)
%}

%union {
	str       string
	prog      *ast.Program
	stmts     []ast.Statement
	stmt      ast.Statement
	expr      ast.Expression
	exprs     []ast.Expression
	typ       *ast.TypeSpec
	fn        *ast.FuncDecl
	params    []ast.Param
	param     ast.Param
	sdecl     *ast.StructDecl
	smember   structMember
	smembers  []structMember
	finit     ast.FieldInit
	finits    []ast.FieldInit
}

%token SEMI
%token VAR CONST PRINT TRUE FALSE NULL
%token TYPE_INT TYPE_FLOAT TYPE_STRING TYPE_BOOL
%token IF ELSE FOR IN WHILE BREAK CONTINUE FUN RETURN
%token STRUCT PUBLIC PRIVATE NEW THIS
%token ASSIGN PLUS MINUS STAR SLASH MOD BANG
%token EQ NEQ LT LTE GT GTE AND OR DOTDOT
%token LPAREN RPAREN LBRACE RBRACE COMMA QUESTION DOT COLON

%token <str> IDENT INT FLOAT STRING

%type <prog>     program top_list top_seq
%type <stmts>    block stmt_list stmt_seq
%type <stmt>     stmt if_stmt
%type <expr>     expr primary_expr postfix_expr member_access
%type <exprs>    arg_list arg_list_opt
%type <typ>      type_spec
%type <str>      base_type primitive_type
%type <fn>       func_decl
%type <params>   param_list param_list_opt
%type <param>    param
%type <sdecl>    struct_decl
%type <smembers> struct_member_list struct_member_seq
%type <smember>  struct_member
%type <finits>   field_init_list_opt field_init_seq
%type <finit>    field_init

%left OR
%left AND
%left EQ NEQ
%left LT LTE GT GTE
%left PLUS MINUS
%left STAR SLASH MOD
%right UMINUS BANG

%%

program
	: top_list
		{
			$$ = $1
			yylex.(*lexerAdapter).result = $$
		}
	;

semis
	: SEMI
	| semis SEMI
	;

opt_semis
	: /* empty */
	| semis
	;

top_list
	: opt_semis
		{
			$$ = &ast.Program{}
		}
	| opt_semis top_seq opt_semis
		{
			$$ = $2
		}
	;

top_seq
	: struct_decl
		{
			$$ = &ast.Program{Structs: []*ast.StructDecl{$1}}
		}
	| func_decl
		{
			$$ = &ast.Program{Functions: []*ast.FuncDecl{$1}}
		}
	| stmt
		{
			$$ = &ast.Program{Statements: []ast.Statement{$1}}
		}
	| top_seq semis struct_decl
		{
			$1.Structs = append($1.Structs, $3)
			$$ = $1
		}
	| top_seq semis func_decl
		{
			$1.Functions = append($1.Functions, $3)
			$$ = $1
		}
	| top_seq semis stmt
		{
			$1.Statements = append($1.Statements, $3)
			$$ = $1
		}
	;

struct_decl
	: STRUCT IDENT LBRACE struct_member_list RBRACE
		{
			$$ = buildStructDecl($2, false, $4)
		}
	| PUBLIC STRUCT IDENT LBRACE struct_member_list RBRACE
		{
			$$ = buildStructDecl($3, true, $5)
		}
	| PRIVATE STRUCT IDENT LBRACE struct_member_list RBRACE
		{
			$$ = buildStructDecl($3, false, $5)
		}
	;

struct_member_list
	: opt_semis
		{
			$$ = nil
		}
	| opt_semis struct_member_seq opt_semis
		{
			$$ = $2
		}
	;

struct_member_seq
	: struct_member
		{
			$$ = []structMember{$1}
		}
	| struct_member_seq semis struct_member
		{
			$$ = append($1, $3)
		}
	;

struct_member
	: type_spec IDENT
		{
			$$ = structMember{field: &ast.FieldDecl{Name: $2, Type: $1, Public: false}}
		}
	| PUBLIC type_spec IDENT
		{
			$$ = structMember{field: &ast.FieldDecl{Name: $3, Type: $2, Public: true}}
		}
	| PRIVATE type_spec IDENT
		{
			$$ = structMember{field: &ast.FieldDecl{Name: $3, Type: $2, Public: false}}
		}
	| func_decl
		{
			$$ = structMember{method: funcToMethod($1, false)}
		}
	| PUBLIC func_decl
		{
			$$ = structMember{method: funcToMethod($2, true)}
		}
	| PRIVATE func_decl
		{
			$$ = structMember{method: funcToMethod($2, false)}
		}
	;

func_decl
	: FUN IDENT LPAREN param_list_opt RPAREN block
		{
			params, err := resolveParams($4)
			if err != nil {
				yylex.Error(err.Error())
				return 1
			}
			$$ = &ast.FuncDecl{Name: $2, Params: params, Body: $6}
		}
	| FUN type_spec IDENT LPAREN param_list_opt RPAREN block
		{
			params, err := resolveParams($5)
			if err != nil {
				yylex.Error(err.Error())
				return 1
			}
			$$ = &ast.FuncDecl{Name: $3, ReturnType: $2, Params: params, Body: $7}
		}
	;

param_list_opt
	: /* empty */
		{
			$$ = nil
		}
	| param_list
		{
			$$ = $1
		}
	;

param_list
	: param
		{
			$$ = []ast.Param{$1}
		}
	| param_list COMMA param
		{
			$$ = append($1, $3)
		}
	;

param
	: type_spec IDENT
		{
			$$ = ast.Param{Name: $2, Type: $1}
		}
	| STAR base_type IDENT
		{
			$$ = ast.Param{Name: $3, Type: &ast.TypeSpec{Name: $2, ByRef: true}}
		}
	| IDENT
		{
			$$ = ast.Param{Name: $1}
		}
	;

block
	: LBRACE stmt_list RBRACE
		{
			$$ = $2
		}
	;

stmt_list
	: opt_semis
		{
			$$ = nil
		}
	| opt_semis stmt_seq opt_semis
		{
			$$ = $2
		}
	;

stmt_seq
	: stmt
		{
			$$ = []ast.Statement{$1}
		}
	| stmt_seq semis stmt
		{
			$$ = append($1, $3)
		}
	;

member_access
	: IDENT DOT IDENT
		{
			$$ = &ast.MemberExpr{Object: &ast.Ident{Name: $1}, Field: $3}
		}
	| THIS DOT IDENT
		{
			$$ = &ast.MemberExpr{Object: &ast.ThisExpr{}, Field: $3}
		}
	| IDENT LPAREN arg_list_opt RPAREN DOT IDENT
		{
			$$ = &ast.MemberExpr{Object: &ast.CallExpr{Name: $1, Args: $3}, Field: $6}
		}
	| member_access DOT IDENT
		{
			$$ = &ast.MemberExpr{Object: $1, Field: $3}
		}
	| member_access LPAREN arg_list_opt RPAREN DOT IDENT
		{
			m := $1.(*ast.MemberExpr)
			$$ = &ast.MemberExpr{
				Object: &ast.MethodCallExpr{Object: m.Object, Method: m.Field, Args: $3},
				Field:  $6,
			}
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
			$$ = &ast.AssignStmt{Target: &ast.Ident{Name: $1}, Value: $3}
		}
	| member_access ASSIGN expr
		{
			$$ = &ast.AssignStmt{Target: $1, Value: $3}
		}
	| PRINT LPAREN arg_list_opt RPAREN
		{
			$$ = &ast.PrintStmt{Args: $3}
		}
	| IDENT LPAREN arg_list_opt RPAREN
		{
			$$ = &ast.ExprStmt{Expr: &ast.CallExpr{Name: $1, Args: $3}}
		}
	| member_access LPAREN arg_list_opt RPAREN
		{
			m := $1.(*ast.MemberExpr)
			$$ = &ast.ExprStmt{Expr: &ast.MethodCallExpr{Object: m.Object, Method: m.Field, Args: $3}}
		}
	| if_stmt
		{
			$$ = $1
		}
	| WHILE expr block
		{
			$$ = &ast.WhileStmt{Cond: $2, Body: $3}
		}
	| FOR IDENT IN expr DOTDOT expr block
		{
			$$ = &ast.ForRangeStmt{Var: $2, Start: $4, End: $6, Body: $7}
		}
	| BREAK
		{
			$$ = &ast.BreakStmt{}
		}
	| CONTINUE
		{
			$$ = &ast.ContinueStmt{}
		}
	| RETURN
		{
			$$ = &ast.ReturnStmt{}
		}
	| RETURN expr
		{
			$$ = &ast.ReturnStmt{Value: $2}
		}
	;

if_stmt
	: IF expr block
		{
			$$ = &ast.IfStmt{Cond: $2, Then: $3}
		}
	| IF expr block ELSE block
		{
			$$ = &ast.IfStmt{Cond: $2, Then: $3, Else: $5}
		}
	| IF expr block ELSE if_stmt
		{
			$$ = &ast.IfStmt{Cond: $2, Then: $3, Else: []ast.Statement{$5}}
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
	: primitive_type { $$ = $1 }
	| IDENT          { $$ = $1 }
	;

primitive_type
	: TYPE_INT    { $$ = "int" }
	| TYPE_FLOAT  { $$ = "float" }
	| TYPE_STRING { $$ = "string" }
	| TYPE_BOOL   { $$ = "bool" }
	;

field_init_list_opt
	: opt_semis
		{
			$$ = nil
		}
	| opt_semis field_init_seq opt_semis
		{
			$$ = $2
		}
	| opt_semis field_init_seq COMMA opt_semis
		{
			$$ = $2
		}
	;

field_init_seq
	: field_init
		{
			$$ = []ast.FieldInit{$1}
		}
	| field_init_seq COMMA opt_semis field_init
		{
			$$ = append($1, $4)
		}
	;

field_init
	: IDENT COLON expr
		{
			$$ = ast.FieldInit{Name: $1, Value: $3}
		}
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

primary_expr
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
	| THIS
		{
			$$ = &ast.ThisExpr{}
		}
	| IDENT
		{
			$$ = &ast.Ident{Name: $1}
		}
	| IDENT LPAREN arg_list_opt RPAREN
		{
			$$ = &ast.CallExpr{Name: $1, Args: $3}
		}
	| NEW IDENT LBRACE field_init_list_opt RBRACE
		{
			$$ = &ast.StructLit{TypeName: $2, Fields: $4}
		}
	| LPAREN expr RPAREN
		{
			$$ = $2
		}
	;

postfix_expr
	: primary_expr
		{
			$$ = $1
		}
	| postfix_expr DOT IDENT
		{
			$$ = &ast.MemberExpr{Object: $1, Field: $3}
		}
	| postfix_expr DOT IDENT LPAREN arg_list_opt RPAREN
		{
			$$ = &ast.MethodCallExpr{Object: $1, Method: $3, Args: $5}
		}
	;

expr
	: postfix_expr
		{
			$$ = $1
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

type structMember struct {
	field  *ast.FieldDecl
	method *ast.MethodDecl
}

func buildStructDecl(name string, public bool, members []structMember) *ast.StructDecl {
	s := &ast.StructDecl{Name: name, Public: public}
	for _, m := range members {
		if m.field != nil {
			s.Fields = append(s.Fields, m.field)
		}
		if m.method != nil {
			s.Methods = append(s.Methods, m.method)
		}
	}
	return s
}

func funcToMethod(fn *ast.FuncDecl, public bool) *ast.MethodDecl {
	return &ast.MethodDecl{
		Name:       fn.Name,
		Public:     public,
		ReturnType: fn.ReturnType,
		Params:     fn.Params,
		Body:       fn.Body,
	}
}

func resolveParams(params []ast.Param) ([]ast.Param, error) {
	var lastType *ast.TypeSpec
	for i := range params {
		if params[i].Type != nil {
			lastType = params[i].Type
			continue
		}
		if lastType == nil {
			return nil, fmt.Errorf("parameter %q is missing a type", params[i].Name)
		}
		params[i].Type = lastType
	}
	return params, nil
}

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
	case lexer.TokenIf:
		return IF
	case lexer.TokenElse:
		return ELSE
	case lexer.TokenFor:
		return FOR
	case lexer.TokenIn:
		return IN
	case lexer.TokenWhile:
		return WHILE
	case lexer.TokenBreak:
		return BREAK
	case lexer.TokenContinue:
		return CONTINUE
	case lexer.TokenFun:
		return FUN
	case lexer.TokenReturn:
		return RETURN
	case lexer.TokenStruct:
		return STRUCT
	case lexer.TokenPublic:
		return PUBLIC
	case lexer.TokenPrivate:
		return PRIVATE
	case lexer.TokenNew:
		return NEW
	case lexer.TokenThis:
		return THIS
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
	case lexer.TokenDotDot:
		return DOTDOT
	case lexer.TokenLParen:
		return LPAREN
	case lexer.TokenRParen:
		return RPAREN
	case lexer.TokenLBrace:
		return LBRACE
	case lexer.TokenRBrace:
		return RBRACE
	case lexer.TokenComma:
		return COMMA
	case lexer.TokenQuestion:
		return QUESTION
	case lexer.TokenDot:
		return DOT
	case lexer.TokenColon:
		return COLON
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
