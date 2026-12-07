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

func TestPhase3StructsVisibilityAndMethods(t *testing.T) {
	src := `
public struct usuario {
	public string nombre
	private int Edad
	bool activo
	public string? apodo

	public fun cumplirAnios() {
		this.Edad = this.Edad + 1
	}

	public fun string saludo() {
		return "Hola, soy " + this.nombre
	}

	private fun bool esMayor() {
		return this.Edad >= 18
	}

	public fun bool puedeEntrar() {
		return this.activo && this.esMayor()
	}

	public fun int getEdad() {
		return this.Edad
	}
}

var u = new usuario{
	nombre: "Diego",
	Edad: 17,
	activo: true,
	apodo: "D",
}
print(u.saludo(), u.apodo, u.puedeEntrar())
u.cumplirAnios()
u.nombre = "Diego Z"
print(u.saludo(), u.getEdad(), u.puedeEntrar())
`
	goCode, out := runTranspiled(t, src)
	if !strings.Contains(goCode, "type Usuario struct") {
		t.Fatalf("expected public struct 'usuario' to normalize to 'Usuario':\n%s", goCode)
	}
	if !strings.Contains(goCode, "Nombre string") || !strings.Contains(goCode, "edad") {
		t.Fatalf("expected normalized field visibility in generated Go:\n%s", goCode)
	}
	if !strings.Contains(goCode, "func (this *Usuario) CumplirAnios()") || !strings.Contains(goCode, "func (this *Usuario) esMayor() bool") {
		t.Fatalf("expected normalized method visibility and pointer receiver:\n%s", goCode)
	}
	want := "Hola, soy Diego D false\nHola, soy Diego Z 18 true"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestPhase3PrivateAccessRejected(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "private field read",
			src: `
public struct Usuario {
	private int edad
}
var u = new Usuario{edad: 20}
print(u.edad)
`,
		},
		{
			name: "default private field write",
			src: `
public struct Usuario {
	bool activo
}
var u = new Usuario{activo: true}
u.activo = false
`,
		},
		{
			name: "default private method call",
			src: `
public struct Usuario {
	fun string secreto() { return "x" }
}
var u = new Usuario{}
print(u.secreto())
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := transpiler.Transpile(tc.src); err == nil {
				t.Fatalf("expected privacy error for %s, got nil", tc.name)
			}
		})
	}
}

func TestPhase3ValueVsByRefAndGroupedStructParams(t *testing.T) {
	src := `
public struct Usuario {
	public string Nombre
	private int edad

	public fun int GetEdad() {
		return this.edad
	}
}

fun renombrarCopia(Usuario u) {
	u.Nombre = "Copia"
}

fun renombrarReal(*Usuario u) {
	u.Nombre = "Carlos"
}

fun string combinar(Usuario a, b) {
	return a.Nombre + " & " + b.Nombre
}

var u1 = new Usuario{Nombre: "Diego", edad: 28}
var u2 = new Usuario{Nombre: "Ana", edad: 22}

renombrarCopia(u1)
print(u1.Nombre)

renombrarReal(u1)
print(u1.Nombre)

print(combinar(u1, u2))

Usuario? invitado
print(invitado == null)
invitado = new Usuario{Nombre: "Luis", edad: 30}
print(invitado == null, invitado.Nombre, invitado.GetEdad())
`
	_, out := runTranspiled(t, src)
	want := "Diego\nCarlos\nCarlos & Ana\ntrue\nfalse Luis 30"
	if out != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, out)
	}
}

func TestPhase3ThisOutsideMethodError(t *testing.T) {
	if _, err := transpiler.Transpile(`print(this.Nombre)`); err == nil {
		t.Fatalf("expected error when using 'this' outside a struct method, got nil")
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
