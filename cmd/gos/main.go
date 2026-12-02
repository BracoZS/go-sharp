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
		outPath, err := writeGoFile(inputPath, goCode)
		if err != nil {
			fatalf("error escribiendo archivo generado: %v", err)
		}
		fmt.Printf("Generado: %s\n", outPath)
	case "run":
		outPath, err := writeGoFile(inputPath, goCode)
		if err != nil {
			fatalf("error escribiendo archivo generado: %v", err)
		}
		if err := runGoFile(outPath); err != nil {
			fatalf("error ejecutando: %v", err)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func outputGoPath(inputPath string) string {
	base := filepath.Base(inputPath)
	ext := filepath.Ext(base)
	if ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	return filepath.Join("out", base+".go")
}

func writeGoFile(inputPath, goCode string) (string, error) {
	outPath := outputGoPath(inputPath)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, []byte(goCode), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func runGoFile(goFile string) error {
	cmd := exec.Command("go", "run", goFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Uso:")
	fmt.Fprintln(os.Stderr, "  gos build <archivo.gos>   Compila a out/<archivo>.go")
	fmt.Fprintln(os.Stderr, "  gos emit  <archivo.gos>   Muestra el código Go generado en consola")
	fmt.Fprintln(os.Stderr, "  gos run   <archivo.gos>   Compila a out/<archivo>.go y ejecuta")
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
