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
	usesFmt     bool
	usesPtr     bool
	usesVal     bool
	scopes      []map[string]bool
	funcReturns map[string]*ast.TypeSpec
	currentRet  *ast.TypeSpec
	decls       bytes.Buffer
	mainBody    bytes.Buffer
}

// Generate converts an AST Program into formatted Go source code.
func Generate(prog *ast.Program) (string, error) {
	g := &generator{
		funcReturns: make(map[string]*ast.TypeSpec, len(prog.Functions)),
	}

	hasMainFunc := false
	for _, fn := range prog.Functions {
		if fn.Name == "main" {
			hasMainFunc = true
		}
		g.funcReturns[fn.Name] = fn.ReturnType
	}

	// Separate top-level var/const declarations (package scope) from executable statements (main).
	var pkgDecls []ast.Statement
	var mainStmts []ast.Statement
	for _, stmt := range prog.Statements {
		switch stmt.(type) {
		case *ast.VarDecl, *ast.ConstDecl:
			pkgDecls = append(pkgDecls, stmt)
		default:
			mainStmts = append(mainStmts, stmt)
		}
	}

	if hasMainFunc && len(mainStmts) > 0 {
		return "", fmt.Errorf("cannot mix top-level statements with an explicit fun main()")
	}

	// Push package-level scope so top-level vars/consts (and their nullability) are visible to all functions.
	g.pushScope()
	defer g.popScope()

	for _, decl := range pkgDecls {
		if err := g.genStmt(&g.decls, decl, 0); err != nil {
			return "", err
		}
	}
	if len(pkgDecls) > 0 {
		g.decls.WriteString("\n")
	}

	for _, fn := range prog.Functions {
		if err := g.genFunc(fn); err != nil {
			return "", err
		}
	}

	if !hasMainFunc {
		g.pushScope()
		for _, stmt := range mainStmts {
			if err := g.genStmt(&g.mainBody, stmt, 1); err != nil {
				return "", err
			}
		}
		g.popScope()
	}

	var out bytes.Buffer
	out.WriteString("package main\n\n")
	if g.usesFmt {
		out.WriteString("import \"fmt\"\n\n")
	}
	if g.usesPtr {
		out.WriteString("func _gosPtr[T any](v T) *T { return &v }\n\n")
	}
	if g.usesVal {
		out.WriteString("func _gosVal[T any](p *T) any {\n\tif p == nil {\n\t\treturn \"null\"\n\t}\n\treturn *p\n}\n\n")
	}
	out.Write(g.decls.Bytes())
	if !hasMainFunc {
		out.WriteString("func main() {\n")
		out.Write(g.mainBody.Bytes())
		out.WriteString("}\n")
	}

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return "", fmt.Errorf("format generated Go code: %w\n%s", err, out.String())
	}
	return string(formatted), nil
}

func (g *generator) pushScope() {
	g.scopes = append(g.scopes, make(map[string]bool))
}

func (g *generator) popScope() {
	if len(g.scopes) > 0 {
		g.scopes = g.scopes[:len(g.scopes)-1]
	}
}

func (g *generator) setNullable(name string) {
	if len(g.scopes) > 0 {
		g.scopes[len(g.scopes)-1][name] = true
	}
}

func (g *generator) isNullable(name string) bool {
	for i := len(g.scopes) - 1; i >= 0; i-- {
		if g.scopes[i][name] {
			return true
		}
	}
	return false
}

func (g *generator) genFunc(fn *ast.FuncDecl) error {
	params := make([]string, 0, len(fn.Params))
	g.pushScope()
	defer g.popScope()

	for _, p := range fn.Params {
		goType, err := mapType(p.Type)
		if err != nil {
			return err
		}
		if p.Type.Nullable {
			g.setNullable(p.Name)
		}
		params = append(params, fmt.Sprintf("%s %s", p.Name, goType))
	}

	retSig := ""
	if fn.ReturnType != nil {
		goRet, err := mapType(fn.ReturnType)
		if err != nil {
			return err
		}
		retSig = " " + goRet
	}

	prevRet := g.currentRet
	g.currentRet = fn.ReturnType
	defer func() { g.currentRet = prevRet }()

	fmt.Fprintf(&g.decls, "func %s(%s)%s {\n", fn.Name, strings.Join(params, ", "), retSig)
	for _, stmt := range fn.Body {
		if err := g.genStmt(&g.decls, stmt, 1); err != nil {
			return err
		}
	}
	g.decls.WriteString("}\n\n")
	return nil
}

func (g *generator) genStmt(buf *bytes.Buffer, stmt ast.Statement, indent int) error {
	pad := strings.Repeat("\t", indent)

	switch s := stmt.(type) {
	case *ast.VarDecl:
		if (s.Type != nil && s.Type.Nullable) || (s.Type == nil && g.isNullableExpr(s.Value)) {
			g.setNullable(s.Name)
		}

		if s.Type == nil {
			val, err := g.genExpr(s.Value)
			if err != nil {
				return err
			}
			fmt.Fprintf(buf, "%svar %s = %s\n", pad, s.Name, val)
			return nil
		}

		goType, err := mapType(s.Type)
		if err != nil {
			return err
		}

		if s.Value == nil {
			fmt.Fprintf(buf, "%svar %s %s\n", pad, s.Name, goType)
			return nil
		}

		val, err := g.genAssignedExpr(s.Value, s.Type.Nullable)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%svar %s %s = %s\n", pad, s.Name, goType, val)
		return nil

	case *ast.ConstDecl:
		val, err := g.genExpr(s.Value)
		if err != nil {
			return err
		}
		if s.Type == nil {
			fmt.Fprintf(buf, "%sconst %s = %s\n", pad, s.Name, val)
			return nil
		}
		goType, err := mapType(s.Type)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sconst %s %s = %s\n", pad, s.Name, goType, val)
		return nil

	case *ast.AssignStmt:
		val, err := g.genAssignedExpr(s.Value, g.isNullable(s.Name))
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s%s = %s\n", pad, s.Name, val)
		return nil

	case *ast.PrintStmt:
		g.usesFmt = true
		args := make([]string, 0, len(s.Args))
		for _, arg := range s.Args {
			code, err := g.genPrintArg(arg)
			if err != nil {
				return err
			}
			args = append(args, code)
		}
		fmt.Fprintf(buf, "%sfmt.Println(%s)\n", pad, strings.Join(args, ", "))
		return nil

	case *ast.ExprStmt:
		code, err := g.genExpr(s.Expr)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s%s\n", pad, code)
		return nil

	case *ast.IfStmt:
		return g.genIf(buf, s, indent, false)

	case *ast.WhileStmt:
		cond, err := g.genExpr(s.Cond)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sfor %s {\n", pad, cond)
		g.pushScope()
		for _, inner := range s.Body {
			if err := g.genStmt(buf, inner, indent+1); err != nil {
				g.popScope()
				return err
			}
		}
		g.popScope()
		fmt.Fprintf(buf, "%s}\n", pad)
		return nil

	case *ast.ForRangeStmt:
		start, err := g.genExpr(s.Start)
		if err != nil {
			return err
		}
		end, err := g.genExpr(s.End)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sfor %s := %s; %s < %s; %s++ {\n", pad, s.Var, start, s.Var, end, s.Var)
		g.pushScope()
		for _, inner := range s.Body {
			if err := g.genStmt(buf, inner, indent+1); err != nil {
				g.popScope()
				return err
			}
		}
		g.popScope()
		fmt.Fprintf(buf, "%s}\n", pad)
		return nil

	case *ast.BreakStmt:
		fmt.Fprintf(buf, "%sbreak\n", pad)
		return nil

	case *ast.ContinueStmt:
		fmt.Fprintf(buf, "%scontinue\n", pad)
		return nil

	case *ast.ReturnStmt:
		if s.Value == nil {
			fmt.Fprintf(buf, "%sreturn\n", pad)
			return nil
		}
		targetNullable := g.currentRet != nil && g.currentRet.Nullable
		val, err := g.genAssignedExpr(s.Value, targetNullable)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sreturn %s\n", pad, val)
		return nil

	default:
		return fmt.Errorf("unsupported statement type %T", stmt)
	}
}

func (g *generator) genIf(buf *bytes.Buffer, s *ast.IfStmt, indent int, isElseIf bool) error {
	pad := strings.Repeat("\t", indent)
	cond, err := g.genExpr(s.Cond)
	if err != nil {
		return err
	}

	if isElseIf {
		fmt.Fprintf(buf, " else if %s {\n", cond)
	} else {
		fmt.Fprintf(buf, "%sif %s {\n", pad, cond)
	}

	g.pushScope()
	for _, inner := range s.Then {
		if err := g.genStmt(buf, inner, indent+1); err != nil {
			g.popScope()
			return err
		}
	}
	g.popScope()

	if len(s.Else) == 0 {
		fmt.Fprintf(buf, "%s}\n", pad)
		return nil
	}

	if len(s.Else) == 1 {
		if nestedIf, ok := s.Else[0].(*ast.IfStmt); ok {
			fmt.Fprintf(buf, "%s}", pad)
			return g.genIf(buf, nestedIf, indent, true)
		}
	}

	fmt.Fprintf(buf, "%s} else {\n", pad)
	g.pushScope()
	for _, inner := range s.Else {
		if err := g.genStmt(buf, inner, indent+1); err != nil {
			g.popScope()
			return err
		}
	}
	g.popScope()
	fmt.Fprintf(buf, "%s}\n", pad)
	return nil
}

func (g *generator) isNullableExpr(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return g.isNullable(e.Name)
	case *ast.CallExpr:
		ret := g.funcReturns[e.Name]
		return ret != nil && ret.Nullable
	default:
		return false
	}
}

func (g *generator) genPrintArg(expr ast.Expression) (string, error) {
	if _, isNull := expr.(*ast.NullLit); isNull {
		return `"null"`, nil
	}
	code, err := g.genExpr(expr)
	if err != nil {
		return "", err
	}
	if g.isNullableExpr(expr) {
		g.usesVal = true
		return fmt.Sprintf("_gosVal(%s)", code), nil
	}
	return code, nil
}

func (g *generator) genAssignedExpr(expr ast.Expression, targetNullable bool) (string, error) {
	val, err := g.genExpr(expr)
	if err != nil {
		return "", err
	}
	if !targetNullable {
		return val, nil
	}
	if _, isNull := expr.(*ast.NullLit); isNull {
		return val, nil
	}
	if g.isNullableExpr(expr) {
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
	case *ast.CallExpr:
		args := make([]string, 0, len(e.Args))
		for _, arg := range e.Args {
			code, err := g.genExpr(arg)
			if err != nil {
				return "", err
			}
			args = append(args, code)
		}
		return fmt.Sprintf("%s(%s)", e.Name, strings.Join(args, ", ")), nil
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
