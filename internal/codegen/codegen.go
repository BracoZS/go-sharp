package codegen

import (
	"bytes"
	"fmt"
	"go/format"
	"strconv"
	"strings"

	"github.com/BracoZS/go-sharp/internal/ast"
)

type generator struct {
	usesFmt    bool
	usesPtr    bool
	nullables  map[string]bool
	body       bytes.Buffer
}

// Generate converts an AST Program into formatted Go source code.
func Generate(prog *ast.Program) (string, error) {
	g := &generator{
		nullables: make(map[string]bool),
	}

	for _, stmt := range prog.Statements {
		if err := g.genStmt(stmt); err != nil {
			return "", err
		}
	}

	var out bytes.Buffer
	out.WriteString("package main\n\n")
	if g.usesFmt {
		out.WriteString("import \"fmt\"\n\n")
	}
	if g.usesPtr {
		out.WriteString("func _gosPtr[T any](v T) *T { return &v }\n\n")
	}
	out.WriteString("func main() {\n")
	out.Write(g.body.Bytes())
	out.WriteString("}\n")

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return "", fmt.Errorf("format generated Go code: %w\n%s", err, out.String())
	}
	return string(formatted), nil
}

func (g *generator) genStmt(stmt ast.Statement) error {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		if s.Type != nil && s.Type.Nullable {
			g.nullables[s.Name] = true
		}

		if s.Type == nil {
			val, err := g.genExpr(s.Value)
			if err != nil {
				return err
			}
			fmt.Fprintf(&g.body, "\tvar %s = %s\n", s.Name, val)
			return nil
		}

		goType, err := mapType(s.Type)
		if err != nil {
			return err
		}

		if s.Value == nil {
			fmt.Fprintf(&g.body, "\tvar %s %s\n", s.Name, goType)
			return nil
		}

		val, err := g.genAssignedExpr(s.Value, s.Type.Nullable)
		if err != nil {
			return err
		}
		fmt.Fprintf(&g.body, "\tvar %s %s = %s\n", s.Name, goType, val)
		return nil

	case *ast.ConstDecl:
		val, err := g.genExpr(s.Value)
		if err != nil {
			return err
		}
		if s.Type == nil {
			fmt.Fprintf(&g.body, "\tconst %s = %s\n", s.Name, val)
			return nil
		}
		goType, err := mapType(s.Type)
		if err != nil {
			return err
		}
		fmt.Fprintf(&g.body, "\tconst %s %s = %s\n", s.Name, goType, val)
		return nil

	case *ast.AssignStmt:
		val, err := g.genAssignedExpr(s.Value, g.nullables[s.Name])
		if err != nil {
			return err
		}
		fmt.Fprintf(&g.body, "\t%s = %s\n", s.Name, val)
		return nil

	case *ast.PrintStmt:
		g.usesFmt = true
		args := make([]string, 0, len(s.Args))
		for _, arg := range s.Args {
			code, err := g.genExpr(arg)
			if err != nil {
				return err
			}
			args = append(args, code)
		}
		fmt.Fprintf(&g.body, "\tfmt.Println(%s)\n", strings.Join(args, ", "))
		return nil

	default:
		return fmt.Errorf("unsupported statement type %T", stmt)
	}
}

func (g *generator) genAssignedExpr(expr ast.Expression, targetNullable bool) (string, error) {
	val, err := g.genExpr(expr)
	if err != nil {
		return "", err
	}
	if !targetNullable {
		return val, nil
	}
	// Assigning null or another nullable variable passes through directly.
	if _, isNull := expr.(*ast.NullLit); isNull {
		return val, nil
	}
	if id, isIdent := expr.(*ast.Ident); isIdent && g.nullables[id.Name] {
		return val, nil
	}
	g.usesPtr = true
	return fmt.Sprintf("_gosPtr(%s)", val), nil
}

func (g *generator) genExpr(expr ast.Expression) (string, error) {
	switch e := expr.(type) {
	case *ast.IntLit:
		return e.Raw, nil
	case *ast.FloatLit:
		return e.Raw, nil
	case *ast.StringLit:
		return strconv.Quote(e.Value), nil
	case *ast.BoolLit:
		if e.Value {
			return "true", nil
		}
		return "false", nil
	case *ast.NullLit:
		return "nil", nil
	case *ast.Ident:
		return e.Name, nil
	case *ast.UnaryExpr:
		inner, err := g.genExpr(e.Expr)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s%s)", e.Op, inner), nil
	case *ast.BinaryExpr:
		left, err := g.genExpr(e.Left)
		if err != nil {
			return "", err
		}
		right, err := g.genExpr(e.Right)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s %s %s)", left, e.Op, right), nil
	default:
		return "", fmt.Errorf("unsupported expression type %T", expr)
	}
}

func mapType(t *ast.TypeSpec) (string, error) {
	var base string
	switch t.Name {
	case "int":
		base = "int"
	case "float":
		base = "float64"
	case "string":
		base = "string"
	case "bool":
		base = "bool"
	default:
		return "", fmt.Errorf("unknown type %q", t.Name)
	}
	if t.Nullable {
		return "*" + base, nil
	}
	return base, nil
}
