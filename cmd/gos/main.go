package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BracoZS/go-sharp/internal/transpiler"
)

func main() {
	if len(os.Args) < 3 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	inputPath := os.Args[2]

	src, err := os.ReadFile(inputPath)
	if err != nil {
		fatalf("error leyendo %s: %v", inputPath, err)
	}

	goCode, err := transpiler.Transpile(string(src))
	if err != nil {
		fatalf("error de transpilación: %v", err)
	}

	switch cmd {
	case "emit":
		fmt.Print(goCode)
	case "build":
		outPath := outputGoPath(inputPath)
		if err := os.WriteFile(outPath, []byte(goCode), 0o644); err != nil {
			fatalf("error escribiendo %s: %v", outPath, err)
		}
		fmt.Printf("Generado: %s\n", outPath)
	case "run":
		if err := runGoCode(goCode); err != nil {
			fatalf("error ejecutando: %v", err)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func outputGoPath(inputPath string) string {
	ext := filepath.Ext(inputPath)
	if ext != "" {
		return strings.TrimSuffix(inputPath, ext) + ".go"
	}
	return inputPath + ".go"
}

func runGoCode(goCode string) error {
	tmpDir, err := os.MkdirTemp("", "gos-run-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	goFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(goFile, []byte(goCode), 0o644); err != nil {
		return err
	}

	cmd := exec.Command("go", "run", goFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Uso:")
	fmt.Fprintln(os.Stderr, "  gos build <archivo.gos>   Compila a un archivo .go")
	fmt.Fprintln(os.Stderr, "  gos emit  <archivo.gos>   Muestra el código Go generado en consola")
	fmt.Fprintln(os.Stderr, "  gos run   <archivo.gos>   Transpila y ejecuta al instante")
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
