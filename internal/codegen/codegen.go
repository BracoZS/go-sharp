package codegen

import (
	"bytes"
	"fmt"
	"go/format"
	"strconv"

	"github.com/BracoZS/go-sharp/internal/ast"
)

// Generate converts an AST Program into formatted Go source code.
func Generate(prog *ast.Program) (string, error) {
	var body bytes.Buffer
	usesFmt := false

	for _, stmt := range prog.Statements {
		switch s := stmt.(type) {
		case *ast.PrintStmt:
			exprCode, err := genExpr(s.Value)
			if err != nil {
				return "", err
			}
			usesFmt = true
			fmt.Fprintf(&body, "\tfmt.Println(%s)\n", exprCode)
		default:
			return "", fmt.Errorf("unsupported statement type %T", stmt)
		}
	}

	var out bytes.Buffer
	out.WriteString("package main\n\n")
	if usesFmt {
		out.WriteString("import \"fmt\"\n\n")
	}
	out.WriteString("func main() {\n")
	out.Write(body.Bytes())
	out.WriteString("}\n")

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return "", fmt.Errorf("format generated Go code: %w\n%s", err, out.String())
	}
	return string(formatted), nil
}

func genExpr(expr ast.Expression) (string, error) {
	switch e := expr.(type) {
	case *ast.StringLit:
		return strconv.Quote(e.Value), nil
	default:
		return "", fmt.Errorf("unsupported expression type %T", expr)
	}
}
