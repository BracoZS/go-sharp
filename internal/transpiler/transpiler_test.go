package transpiler_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BracoZS/go-sharp/internal/transpiler"
)

func TestTranspileHelloWorld(t *testing.T) {
	src := `// smoke test
print("hola mundo")
`
	goCode, err := transpiler.Transpile(src)
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}

	if !strings.Contains(goCode, `fmt.Println("hola mundo")`) {
		t.Fatalf("unexpected generated Go code:\n%s", goCode)
	}

	// Verify the generated Go code compiles and produces expected stdout.
	tmpDir := t.TempDir()
	goFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(goFile, []byte(goCode), 0o644); err != nil {
		t.Fatalf("write temp go file: %v", err)
	}

	cmd := exec.Command("go", "run", goFile)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run failed: %v\noutput:\n%s", err, string(out))
	}

	got := strings.TrimSpace(string(out))
	if got != "hola mundo" {
		t.Fatalf("expected output %q, got %q", "hola mundo", got)
	}
}

func TestTranspileSyntaxError(t *testing.T) {
	if _, err := transpiler.Transpile(`print("unterminated`); err == nil {
		t.Fatal("expected error for unterminated string, got nil")
	}
}
