# Diseño de `go-sharp` (`gos`)

Documento vivo donde registramos las decisiones de diseño del lenguaje y el plan de implementación por fases.

## 1. Visión general

- **Objetivo:** Lenguaje propio minimalista (inspirado en C# / Kotlin / Go) que transpila a código Go limpio y legible.
- **CLI y extensión:** Comando `gos`, archivos fuente con extensión `.gos`.
- **Salida generada:** `gos run` y `gos build` escriben el `.go` en `out/<archivo>.go`.

## 2. Especificación del lenguaje (borrador v1)

### Sintaxis base
- Bloques delimitados por `{ }`.
- Comentarios de línea `// ...` y de bloque `/* ... */`.
- Punto y coma `;` opcional (inserción automática por salto de línea estilo Go).

### Variables, constantes y tipos
- Inferida: `var someVar = 10`
- Explícita: `string myString = "hello friend"`
- Constantes: `const pi = 3.14`
- Nullables: `string? name` (transpila a puntero `*string` en Go)

### Control de flujo
- Condicionales: `if edad < 13 { ... } else { ... }`
- Bucles de rango: `for i in 0..10 { ... }`
- Bucles sobre colecciones: `for user in users { ... }`
- Bucle condicional: `while true { ... if counter > 4 { break } }`

### Funciones
- Definición: `fun myFun() { ... }` / `fun int sumar(int a, int b) { return a + b }`
  *(Pendiente confirmar: unificar palabra clave en `fun` y si se permite shorthand `int a, b`.)*

### Estructuras y visibilidad
```gos
public struct Usuario {
    public string Nombre   // Público (exportado en Go)
    private int edad       // Privado
    bool activo            // Privado por defecto

    public fun SomePublicFun() {}
    private fun somePrivateFun() {}
}

var u = new Usuario{Nombre: "Diego", edad: 28, activo: true}
```

### Arrays y Listas
- Arrays de tamaño fijo y listas dinámicas (slices en Go):
  - `int[] a = [1, 2, 3]`, `a.Length`
  - Métodos de lista: `.Add(x)`, `.RemoveAt(i)`, `.Contains(x)`
  - Lista vacía (nil slice): `var vacia []int`
  *(Pendiente unificar sintaxis exacta de declaración/literales antes de la Fase 4.)*

### Interoperabilidad con Go y Concurrencia
- Importación de paquetes de Go (ej. `import "fmt"` / `import Http`).
- `async fun downloadFile(string url)` y `var result = await downloadFile(url)` (transpilado a goroutines + channels).

## 3. Plan de implementación por fases

- [x] **Fase 0 — Setup mínimo:** CLI `gos`, `goyacc`, salida en `out/`, smoke test `print("hola mundo")`.
- [x] **Fase 1 — Núcleo del lenguaje:** comentarios `//` y `/* */`, `;` opcional, `var`, `const`, tipos explícitos (`int`, `float`, `string`, `bool`), nullables (`T?`), expresiones aritméticas/lógicas/comparación, `print(...)`.
- [ ] **Fase 2 — Control de flujo y funciones:** `if`/`else`, `while`, `break`/`continue`, `for i in a..b`, funciones (`fun`), parámetros y `return`.
- [ ] **Fase 3 — Estructuras y visibilidad:** `struct`, campos y métodos `public`/`private`, `new Tipo{...}`, acceso con `.` (`u.Nombre`).
- [ ] **Fase 4 — Arrays y listas:** literales, indexado, `.Length`, `.Add`, `.RemoveAt`, `.Contains`, `for item in coleccion`.
- [ ] **Fase 5 — Imports de Go y `async`/`await`:** `import`, llamadas a paquetes Go, `async fun` y `await` sobre goroutines/channels.
