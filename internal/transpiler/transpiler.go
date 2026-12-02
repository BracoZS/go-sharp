package transpiler

import (
	"github.com/BracoZS/go-sharp/internal/codegen"
	"github.com/BracoZS/go-sharp/internal/parser"
)

// Transpile converts .gos source code into formatted Go source code.
func Transpile(src string) (string, error) {
	prog, err := parser.Parse(src)
	if err != nil {
		return "", err
	}
	return codegen.Generate(prog)
}
