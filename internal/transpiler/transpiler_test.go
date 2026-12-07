package transpiler_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BracoZS/go-sharp/internal/transpiler"
)

func runTranspiled(t *testing.T, src string) (string, string) {
	t.Helper()

	goCode, err := transpiler.Transpile(src)
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}

	tmpDir := t.TempDir()
	goFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(goFile, []byte(goCode), 0o644); err != nil {
		t.Fatalf("write temp go file: %v", err)
	}

	cmd := exec.Command("go", "run", goFile)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run failed: %v\ngenerated Go:\n%s\noutput:\n%s", err, goCode, string(out))
	}

	return goCode, strings.TrimSpace(string(out))
}

func TestTranspileHelloWorld(t *testing.T) {
	src := `// smoke test
print("hola mundo")
`
	goCode, out := runTranspiled(t, src)
	if !strings.Contains(goCode, `fmt.Println("hola mundo")`) {
		t.Fatalf("unexpected generated Go code:\n%s", goCode)
	}
	if out != "hola mundo" {
		t.Fatalf("expected %q, got %q", "hola mundo", out)
	}
}

func TestPhase1VariablesConstsExpressionsAndNullables(t *testing.T) {
	src := `/* comentario
   multilínea */
var someVar = 10
string myString = "hello friend";
const pi = 3.14
string? name;
print(name == null)
name = "Diego"
print(name == null)
int calc = (someVar + 5) * 2 - 4 / 2
bool ok = calc == 28 && !false && (10 < 20 || false)
print(myString, calc, pi, ok)
`
	_, out := runTranspiled(t, src)
	want := "true\nfalse\nhello friend 28 3.14 true"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestPhase1OptionalSemicolonNoTrailingNewline(t *testing.T) {
	_, out := runTranspiled(t, `var x = 42; print(x)`)
	if out != "42" {
		t.Fatalf("expected %q, got %q", "42", out)
	}
}

func TestPhase1UnaryAndNullableInit(t *testing.T) {
	src := `
int neg = -5
bool inv = !true
int? maybe = 99
print(neg, inv, maybe != null)
maybe = null
print(maybe == null)
`
	_, out := runTranspiled(t, src)
	want := "-5 false true\ntrue"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestPhase2ControlFlowAndFunctions(t *testing.T) {
	src := `
fun int sumar(int a, b) {
	return a + b
}

fun clasificar(int edad) {
	if edad < 13 {
		print("child")
	} else if edad < 18 {
		print("teen")
	} else {
		print("adult")
	}
}

print(sumar(10, 15))
clasificar(10)
clasificar(16)
clasificar(30)

var suma = 0
for i in 0..5 {
	if i == 2 { continue }
	suma = suma + i
}
print(suma)

var counter = 0
while true {
	counter = counter + 1
	if counter > 4 {break}
}
print(counter)
`
	_, out := runTranspiled(t, src)
	want := "25\nchild\nteen\nadult\n8\n5"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestPhase2ExplicitMainAndNullableReturn(t *testing.T) {
	src := `
fun string? findName(bool ok) {
	if ok {
		return "Diego"
	}
	return null
}

fun main() {
	var a = findName(true)
	var b = findName(false)
	print("a:", a, "b:", b)
	print("direct:", findName(true), findName(false))
}
`
	_, out := runTranspiled(t, src)
	want := "a: Diego b: null\ndirect: Diego null"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestPrintNullableVariableAfterIfAssignment(t *testing.T) {
	src := `
string? usuario
print("Antes:", usuario)
if usuario == null {
	usuario = "Diego"
}
print("Hola,", usuario)
`
	_, out := runTranspiled(t, src)
	want := "Antes: null\nHola, Diego"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestTopLevelVarsAccessibleFromFunctions(t *testing.T) {
	src := `
var nombre = "bracozs";
const grupo = "bracotes"
int currentYear = 2025;
currentYear = 2026;
string? additionalUsers;

print("hola soy " + nombre + "!");
print(nombre + " está en " + grupo)
print("año de creación:", currentYear)
print("usuarios adicionales:", getAdditionalUsers())

fun string? getAdditionalUsers() {
	if additionalUsers == null {
		additionalUsers = "None yet :)"
	}
	return additionalUsers;
}
`
	_, out := runTranspiled(t, src)
	want := "hola soy bracozs!\nbracozs está en bracotes\naño de creación: 2026\nusuarios adicionales: None yet :)"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestTranspileSyntaxErrors(t *testing.T) {
	cases := []string{
		`print("unterminated`,
		`/* unterminated block comment`,
		`var = 10`,
		`int 123 = 4`,
		`fun bad(a, b) { return }`,
	}
	for _, src := range cases {
		if _, err := transpiler.Transpile(src); err == nil {
			t.Errorf("expected error for %q, got nil", src)
		}
	}
}
