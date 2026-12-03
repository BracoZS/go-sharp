package ast

// Program is the root AST node representing a single .gos source file.
type Program struct {
	Statements []Statement
}

// TypeSpec represents a type annotation such as `int` or `string?`.
type TypeSpec struct {
	Name     string
	Nullable bool
}

// Statement represents an executable statement in a Program.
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

// AssignStmt represents variable reassignment: x = 20.
type AssignStmt struct {
	Name  string
	Value Expression
}

func (*AssignStmt) stmtNode() {}

// PrintStmt represents print(expr1, expr2, ...).
type PrintStmt struct {
	Args []Expression
}

func (*PrintStmt) stmtNode() {}

// Ident represents a variable or constant reference.
type Ident struct {
	Name string
}

func (*Ident) exprNode() {}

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
