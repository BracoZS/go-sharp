package codegen

import (
	"bytes"
	"fmt"
	"go/format"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BracoZS/go-sharp/internal/ast"
)

type fieldInfo struct {
	goName string
	typ    *ast.TypeSpec
	public bool
}

type methodInfo struct {
	goName  string
	params  []ast.Param
	retType *ast.TypeSpec
	public  bool
}

type structInfo struct {
	goName  string
	fields  map[string]*fieldInfo
	methods map[string]*methodInfo
}

type generator struct {
	usesFmt       bool
	usesPtr       bool
	usesVal       bool
	scopes        []map[string]*ast.TypeSpec
	structs       map[string]*structInfo
	funcs         map[string]*ast.FuncDecl
	currentStruct string
	currentRet    *ast.TypeSpec
	decls         bytes.Buffer
	mainBody      bytes.Buffer
}

// Generate converts an AST Program into formatted Go source code.
func Generate(prog *ast.Program) (string, error) {
	g := &generator{
		structs: make(map[string]*structInfo, len(prog.Structs)),
		funcs:   make(map[string]*ast.FuncDecl, len(prog.Functions)),
	}

	// Pass 1: register all structs (fields and methods) with normalized Go names.
	for _, s := range prog.Structs {
		if _, exists := g.structs[s.Name]; exists {
			return "", fmt.Errorf("duplicate struct declaration %q", s.Name)
		}
		info := &structInfo{
			goName:  normalizeIdent(s.Name, s.Public),
			fields:  make(map[string]*fieldInfo, len(s.Fields)),
			methods: make(map[string]*methodInfo, len(s.Methods)),
		}
		for _, f := range s.Fields {
			info.fields[f.Name] = &fieldInfo{
				goName: normalizeIdent(f.Name, f.Public),
				typ:    f.Type,
				public: f.Public,
			}
		}
		for _, m := range s.Methods {
			info.methods[m.Name] = &methodInfo{
				goName:  normalizeIdent(m.Name, m.Public),
				params:  m.Params,
				retType: m.ReturnType,
				public:  m.Public,
			}
		}
		g.structs[s.Name] = info
	}

	// Pass 2: register all top-level functions.
	hasMainFunc := false
	for _, fn := range prog.Functions {
		if fn.Name == "main" {
			hasMainFunc = true
		}
		g.funcs[fn.Name] = fn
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

	// Emit struct definitions first.
	for _, s := range prog.Structs {
		if err := g.genStructType(s); err != nil {
			return "", err
		}
	}

	// Push package-level scope so top-level vars/consts (and their types) are visible to all functions and methods.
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

	// Emit struct methods after package declarations so methods can also reference top-level vars.
	for _, s := range prog.Structs {
		if err := g.genStructMethods(s); err != nil {
			return "", err
		}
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

func normalizeIdent(name string, public bool) string {
	if name == "" {
		return name
	}
	r, size := utf8.DecodeRuneInString(name)
	if public {
		return string(unicode.ToUpper(r)) + name[size:]
	}
	return string(unicode.ToLower(r)) + name[size:]
}

func (g *generator) pushScope() {
	g.scopes = append(g.scopes, make(map[string]*ast.TypeSpec))
}

func (g *generator) popScope() {
	if len(g.scopes) > 0 {
		g.scopes = g.scopes[:len(g.scopes)-1]
	}
}

func (g *generator) setVar(name string, typ *ast.TypeSpec) {
	if len(g.scopes) > 0 {
		g.scopes[len(g.scopes)-1][name] = typ
	}
}

func (g *generator) lookupVar(name string) *ast.TypeSpec {
	for i := len(g.scopes) - 1; i >= 0; i-- {
		if typ, ok := g.scopes[i][name]; ok {
			return typ
		}
	}
	return nil
}

func (g *generator) genStructType(s *ast.StructDecl) error {
	info := g.structs[s.Name]
	fmt.Fprintf(&g.decls, "type %s struct {\n", info.goName)
	for _, f := range s.Fields {
		goType, err := g.mapType(f.Type)
		if err != nil {
			return err
		}
		fInfo := info.fields[f.Name]
		fmt.Fprintf(&g.decls, "\t%s %s\n", fInfo.goName, goType)
	}
	g.decls.WriteString("}\n\n")
	return nil
}

func (g *generator) genStructMethods(s *ast.StructDecl) error {
	info := g.structs[s.Name]
	prevStruct := g.currentStruct
	g.currentStruct = s.Name
	defer func() { g.currentStruct = prevStruct }()

	for _, m := range s.Methods {
		mInfo := info.methods[m.Name]
		params := make([]string, 0, len(m.Params))

		g.pushScope()
		for _, p := range m.Params {
			goType, err := g.mapType(p.Type)
			if err != nil {
				g.popScope()
				return err
			}
			g.setVar(p.Name, p.Type)
			params = append(params, fmt.Sprintf("%s %s", p.Name, goType))
		}

		retSig := ""
		if m.ReturnType != nil {
			goRet, err := g.mapType(m.ReturnType)
			if err != nil {
				g.popScope()
				return err
			}
			retSig = " " + goRet
		}

		prevRet := g.currentRet
		g.currentRet = m.ReturnType

		fmt.Fprintf(&g.decls, "func (this *%s) %s(%s)%s {\n", info.goName, mInfo.goName, strings.Join(params, ", "), retSig)
		for _, stmt := range m.Body {
			if err := g.genStmt(&g.decls, stmt, 1); err != nil {
				g.currentRet = prevRet
				g.popScope()
				return err
			}
		}
		g.decls.WriteString("}\n\n")

		g.currentRet = prevRet
		g.popScope()
	}
	return nil
}

func (g *generator) genFunc(fn *ast.FuncDecl) error {
	params := make([]string, 0, len(fn.Params))
	g.pushScope()
	defer g.popScope()

	for _, p := range fn.Params {
		goType, err := g.mapType(p.Type)
		if err != nil {
			return err
		}
		g.setVar(p.Name, p.Type)
		params = append(params, fmt.Sprintf("%s %s", p.Name, goType))
	}

	retSig := ""
	if fn.ReturnType != nil {
		goRet, err := g.mapType(fn.ReturnType)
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
		var varType *ast.TypeSpec
		if s.Type != nil {
			varType = s.Type
		} else {
			varType = g.inferExprType(s.Value)
		}
		g.setVar(s.Name, varType)

		if s.Type == nil {
			val, err := g.genExpr(s.Value)
			if err != nil {
				return err
			}
			fmt.Fprintf(buf, "%svar %s = %s\n", pad, s.Name, val)
			return nil
		}

		goType, err := g.mapType(s.Type)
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
		if s.Type != nil {
			g.setVar(s.Name, s.Type)
		} else {
			g.setVar(s.Name, g.inferExprType(s.Value))
		}
		val, err := g.genExpr(s.Value)
		if err != nil {
			return err
		}
		if s.Type == nil {
			fmt.Fprintf(buf, "%sconst %s = %s\n", pad, s.Name, val)
			return nil
		}
		goType, err := g.mapType(s.Type)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sconst %s %s = %s\n", pad, s.Name, goType, val)
		return nil

	case *ast.AssignStmt:
		targetCode, err := g.genExpr(s.Target)
		if err != nil {
			return err
		}
		targetType := g.inferExprType(s.Target)
		targetNullable := targetType != nil && targetType.Nullable
		val, err := g.genAssignedExpr(s.Value, targetNullable)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s%s = %s\n", pad, targetCode, val)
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
		g.setVar(s.Var, &ast.TypeSpec{Name: "int"})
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

func (g *generator) inferExprType(expr ast.Expression) *ast.TypeSpec {
	switch e := expr.(type) {
	case *ast.IntLit:
		return &ast.TypeSpec{Name: "int"}
	case *ast.FloatLit:
		return &ast.TypeSpec{Name: "float"}
	case *ast.StringLit:
		return &ast.TypeSpec{Name: "string"}
	case *ast.BoolLit:
		return &ast.TypeSpec{Name: "bool"}
	case *ast.Ident:
		return g.lookupVar(e.Name)
	case *ast.ThisExpr:
		if g.currentStruct != "" {
			return &ast.TypeSpec{Name: g.currentStruct, ByRef: true}
		}
		return nil
	case *ast.StructLit:
		return &ast.TypeSpec{Name: e.TypeName}
	case *ast.CallExpr:
		if fn, ok := g.funcs[e.Name]; ok {
			return fn.ReturnType
		}
		return nil
	case *ast.MemberExpr:
		objType := g.inferExprType(e.Object)
		if objType != nil {
			if sInfo, ok := g.structs[objType.Name]; ok {
				if fInfo, ok := sInfo.fields[e.Field]; ok {
					return fInfo.typ
				}
			}
		}
		return nil
	case *ast.MethodCallExpr:
		objType := g.inferExprType(e.Object)
		if objType != nil {
			if sInfo, ok := g.structs[objType.Name]; ok {
				if mInfo, ok := sInfo.methods[e.Method]; ok {
					return mInfo.retType
				}
			}
		}
		return nil
	default:
		return nil
	}
}

func (g *generator) isNullableExpr(expr ast.Expression) bool {
	t := g.inferExprType(expr)
	return t != nil && t.Nullable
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

func (g *generator) genCallArgs(args []ast.Expression, params []ast.Param) ([]string, error) {
	out := make([]string, 0, len(args))
	for i, arg := range args {
		if i < len(params) && params[i].Type != nil {
			pType := params[i].Type
			if pType.ByRef {
				code, err := g.genExpr(arg)
				if err != nil {
					return nil, err
				}
				argType := g.inferExprType(arg)
				if argType != nil && (argType.ByRef || argType.Nullable) {
					out = append(out, code)
					continue
				}
				switch arg.(type) {
				case *ast.Ident, *ast.MemberExpr:
					out = append(out, "&"+code)
				default:
					g.usesPtr = true
					out = append(out, fmt.Sprintf("_gosPtr(%s)", code))
				}
				continue
			}
			if pType.Nullable {
				code, err := g.genAssignedExpr(arg, true)
				if err != nil {
					return nil, err
				}
				out = append(out, code)
				continue
			}
		}
		code, err := g.genExpr(arg)
		if err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, nil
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
	case *ast.ThisExpr:
		if g.currentStruct == "" {
			return "", fmt.Errorf("cannot use 'this' outside of a struct method")
		}
		return "this", nil
	case *ast.StructLit:
		sInfo, ok := g.structs[e.TypeName]
		if !ok {
			return "", fmt.Errorf("unknown struct %q", e.TypeName)
		}
		fields := make([]string, 0, len(e.Fields))
		for _, f := range e.Fields {
			goField := f.Name
			targetNullable := false
			if fInfo, ok := sInfo.fields[f.Name]; ok {
				goField = fInfo.goName
				targetNullable = fInfo.typ != nil && fInfo.typ.Nullable
			}
			val, err := g.genAssignedExpr(f.Value, targetNullable)
			if err != nil {
				return "", err
			}
			fields = append(fields, fmt.Sprintf("%s: %s", goField, val))
		}
		return fmt.Sprintf("%s{%s}", sInfo.goName, strings.Join(fields, ", ")), nil
	case *ast.MemberExpr:
		objCode, err := g.genExpr(e.Object)
		if err != nil {
			return "", err
		}
		goField := e.Field
		if objType := g.inferExprType(e.Object); objType != nil {
			if sInfo, ok := g.structs[objType.Name]; ok {
				if fInfo, ok := sInfo.fields[e.Field]; ok {
					if !fInfo.public && g.currentStruct != objType.Name {
						return "", fmt.Errorf("cannot access private field %q of struct %q", e.Field, objType.Name)
					}
					goField = fInfo.goName
				}
			}
		}
		return fmt.Sprintf("%s.%s", objCode, goField), nil
	case *ast.MethodCallExpr:
		objCode, err := g.genExpr(e.Object)
		if err != nil {
			return "", err
		}
		goMethod := e.Method
		var params []ast.Param
		if objType := g.inferExprType(e.Object); objType != nil {
			if sInfo, ok := g.structs[objType.Name]; ok {
				if mInfo, ok := sInfo.methods[e.Method]; ok {
					if !mInfo.public && g.currentStruct != objType.Name {
						return "", fmt.Errorf("cannot call private method %q of struct %q", e.Method, objType.Name)
					}
					goMethod = mInfo.goName
					params = mInfo.params
				}
			}
		}
		args, err := g.genCallArgs(e.Args, params)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s.%s(%s)", objCode, goMethod, strings.Join(args, ", ")), nil
	case *ast.CallExpr:
		var params []ast.Param
		if fn, ok := g.funcs[e.Name]; ok {
			params = fn.Params
		}
		args, err := g.genCallArgs(e.Args, params)
		if err != nil {
			return "", err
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

func (g *generator) mapType(t *ast.TypeSpec) (string, error) {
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
		if sInfo, ok := g.structs[t.Name]; ok {
			base = sInfo.goName
		} else {
			return "", fmt.Errorf("unknown type %q", t.Name)
		}
	}
	if t.Nullable || t.ByRef {
		return "*" + base, nil
	}
	return base, nil
}
