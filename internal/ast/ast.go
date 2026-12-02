package ast

// Program is the root AST node representing a single .gos source file.
type Program struct {
	Statements []Statement
}

// Statement represents an executable statement in a Program.
type Statement interface {
	stmtNode()
}

// Expression represents a value-producing expression.
type Expression interface {
	exprNode()
}

// PrintStmt is a temporary smoke-test statement: print(<expr>).
// It will be replaced once the real language syntax is designed.
type PrintStmt struct {
	Value Expression
}

func (*PrintStmt) stmtNode() {}

// StringLit represents a double-quoted string literal.
type StringLit struct {
	Value string
}

func (*StringLit) exprNode() {}
