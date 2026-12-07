package ast

// Program is the root AST node representing a single .gos source file.
type Program struct {
	Structs    []*StructDecl
	Functions  []*FuncDecl
	Statements []Statement
}

// TypeSpec represents a type annotation such as `int`, `string?`, `Usuario`, or `*Usuario`.
type TypeSpec struct {
	Name     string
	Nullable bool
	ByRef    bool
}

// Param represents a function or method parameter.
type Param struct {
	Name string
	Type *TypeSpec
}

// StructDecl represents a struct declaration with fields and methods:
//
//	public struct Usuario {
//	    public string Nombre
//	    private int edad
//	    public fun CumplirAnios() { ... }
//	}
type StructDecl struct {
	Name    string
	Public  bool
	Fields  []*FieldDecl
	Methods []*MethodDecl
}

// FieldDecl represents a field inside a struct declaration.
type FieldDecl struct {
	Name   string
	Type   *TypeSpec
	Public bool
}

// MethodDecl represents a method declared inside a struct.
type MethodDecl struct {
	Name       string
	Public     bool
	ReturnType *TypeSpec
	Params     []Param
	Body       []Statement
}

// FuncDecl represents a top-level function declaration:
//   - fun myFun() { ... }
//   - fun int sumar(int a, b) { return a + b }
type FuncDecl struct {
	Name       string
	ReturnType *TypeSpec
	Params     []Param
	Body       []Statement
}

// Statement represents an executable statement in a Program or Block.
type Statement interface {
	stmtNode()
}

// Expression represents a value-producing expression.
type Expression interface {
	exprNode()
}

// VarDecl represents variable declarations:
//   - var x = 10            (Type == nil, Value != nil)
//   - string s = "hi"       (Type != nil, Value != nil)
//   - string? name          (Type != nil, Value == nil)
type VarDecl struct {
	Name  string
	Type  *TypeSpec
	Value Expression
}

func (*VarDecl) stmtNode() {}

// ConstDecl represents constant declarations:
//   - const pi = 3.14
//   - const float pi = 3.14
type ConstDecl struct {
	Name  string
	Type  *TypeSpec
	Value Expression
}

func (*ConstDecl) stmtNode() {}

// AssignStmt represents assignment to a variable or struct field:
//   - x = 20
//   - u.Nombre = "Ana"
//   - this.edad = this.edad + 1
type AssignStmt struct {
	Target Expression
	Value  Expression
}

func (*AssignStmt) stmtNode() {}

// PrintStmt represents print(expr1, expr2, ...).
type PrintStmt struct {
	Args []Expression
}

func (*PrintStmt) stmtNode() {}

// ExprStmt represents an expression evaluated as a statement (e.g. a function or method call).
type ExprStmt struct {
	Expr Expression
}

func (*ExprStmt) stmtNode() {}

// IfStmt represents if / else if / else statements.
type IfStmt struct {
	Cond Expression
	Then []Statement
	Else []Statement
}

func (*IfStmt) stmtNode() {}

// WhileStmt represents while cond { ... }.
type WhileStmt struct {
	Cond Expression
	Body []Statement
}

func (*WhileStmt) stmtNode() {}

// ForRangeStmt represents for i in start..end { ... }.
type ForRangeStmt struct {
	Var   string
	Start Expression
	End   Expression
	Body  []Statement
}

func (*ForRangeStmt) stmtNode() {}

// BreakStmt represents break.
type BreakStmt struct{}

func (*BreakStmt) stmtNode() {}

// ContinueStmt represents continue.
type ContinueStmt struct{}

func (*ContinueStmt) stmtNode() {}

// ReturnStmt represents return or return expr.
type ReturnStmt struct {
	Value Expression
}

func (*ReturnStmt) stmtNode() {}

// Ident represents a variable or constant reference.
type Ident struct {
	Name string
}

func (*Ident) exprNode() {}

// ThisExpr represents the `this` receiver inside a struct method.
type ThisExpr struct{}

func (*ThisExpr) exprNode() {}

// IntLit represents an integer literal.
type IntLit struct {
	Raw string
}

func (*IntLit) exprNode() {}

// FloatLit represents a floating-point literal.
type FloatLit struct {
	Raw string
}

func (*FloatLit) exprNode() {}

// StringLit represents a double-quoted string literal.
type StringLit struct {
	Value string
}

func (*StringLit) exprNode() {}

// BoolLit represents true or false.
type BoolLit struct {
	Value bool
}

func (*BoolLit) exprNode() {}

// NullLit represents null.
type NullLit struct{}

func (*NullLit) exprNode() {}

// FieldInit represents a named field initializer in a struct literal: Nombre: "Diego".
type FieldInit struct {
	Name  string
	Value Expression
}

// StructLit represents struct instantiation: new Usuario{Nombre: "Diego", edad: 28}.
type StructLit struct {
	TypeName string
	Fields   []FieldInit
}

func (*StructLit) exprNode() {}

// MemberExpr represents field access: u.Nombre or this.edad.
type MemberExpr struct {
	Object Expression
	Field  string
}

func (*MemberExpr) exprNode() {}

// CallExpr represents a standalone function call: sumar(1, 2).
type CallExpr struct {
	Name string
	Args []Expression
}

func (*CallExpr) exprNode() {}

// MethodCallExpr represents a method call on an expression: u.Saludo() or this.esMayor().
type MethodCallExpr struct {
	Object Expression
	Method string
	Args   []Expression
}

func (*MethodCallExpr) exprNode() {}

// UnaryExpr represents a prefix unary operation (-x, !x).
type UnaryExpr struct {
	Op   string
	Expr Expression
}

func (*UnaryExpr) exprNode() {}

// BinaryExpr represents a binary operation (a + b, x < 10, etc.).
type BinaryExpr struct {
	Op    string
	Left  Expression
	Right Expression
}

func (*BinaryExpr) exprNode() {}
