# Diseño de `go-sharp` (`go#` / `gos`)

Documento vivo donde registramos las decisiones de diseño del lenguaje y el plan de implementación por fases.

## 1. Visión general

- **Objetivo:** Lenguaje propio minimalista (inspirado en C#, Kotlin, Go, Rust, Python, JS, etc.) que transpila a código Go limpio y legible.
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
- Variables sin usar: permitidas en `go#` (no rompen compilación como en Go); el transpilador emite `_ = nombreVar` solo para las variables locales no usadas (y a futuro podrá mostrar un warning).

### Control de flujo
- Paréntesis **siempre opcionales** en `if`, `while` y `for` (ej. `if edad < 13 { ... }` o `if (edad < 13) { ... }`; `for i in 0..10` o `for (i in 0..10)`).
- Condicionales: `if edad < 13 { ... } else { ... }`
- Bucles de rango: `for i in 0..10 { ... }`
- Bucles sobre colecciones: `for user in users { ... }`
- Bucle condicional: `while true { ... if counter > 4 { break } }`

### Funciones
- Definición: `fun myFun() { ... }` / `fun int sumar(int a, int b) { return a + b }`
- Shorthand para parámetros consecutivos del mismo tipo: `fun int sumar(int a, b, c, d) { return a + b + c + d }`

### Estructuras y visibilidad
- Solo `struct` (sin `class` ni herencia estilo C#; polimorfismo vía `interface` más adelante).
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
- `new Usuario{...}` transpila a valor `Usuario{...}` en Go (`Usuario?` transpila a `*Usuario`), y los métodos del `struct` usan `this` (pointer receiver en Go) para mutar estado de forma idiomática.
- Parámetros por referencia en funciones sueltas: `fun renombrar(*Usuario u)` (solo para referencia mutable, separado de `Usuario?` nullable); se llama limpio como `renombrar(u)` y el transpilador resuelve la referencia según la firma.
- Visibilidad: las keywords `public` / `private` (privado por defecto) mandan; el transpilador normaliza la capitalización al generar Go (`public` → Mayúscula, `private` → minúscula) y valida encapsulación a nivel de `struct` (acceder con `.` a campos o métodos `private` desde fuera del `struct` es error en `gos`; se permite inicializarlos en `new Tipo{...}` mientras no existan constructores). Por convención en `go#` se recomienda `public` en Mayúscula y `private` en minúscula, sin ser regla obligatoria.
*(Nota técnica para Fase 3: cuidar conflictos LALR(1) en `goyacc` con tipos propios en `fun foo(Usuario a, b)`.)*

### Arrays y Listas
- Array de tamaño fijo (con número): `int[3] a = [1, 2, 3]` → `[3]int{1, 2, 3}` en Go.
- Lista dinámica / slice (sin número): `int[] b = [1, 2, 3]` → `[]int{1, 2, 3}` en Go.
- Lista vacía (sintaxis unificada): `int[] vacia` (nil slice en Go).
- Propiedades y métodos:
  - En ambos (`T[N]` y `T[]`): `.Length`, `.Contains(x)`
  - Solo en listas dinámicas (`T[]`): `.Add(x)`, `.RemoveAt(i)`

### Interoperabilidad con Go
- Importación de paquetes de Go (ej. `import "fmt"`, `import "time"`, `import "net/http"`).
- Llamadas directas a funciones y tipos de paquetes Go.

### Concurrencia
- `async fun downloadFile(string url)` y `var result = await downloadFile(url)` (transpilado a goroutines + channels).

## 3. Plan de implementación por fases

- [x] **Fase 0 — Setup mínimo:** CLI `gos`, `goyacc`, salida en `out/`, smoke test `print("hola mundo")`.
- [x] **Fase 1 — Núcleo del lenguaje:** comentarios `//` y `/* */`, `;` opcional, `var`, `const`, tipos explícitos (`int`, `float`, `string`, `bool`), nullables (`T?`), expresiones aritméticas/lógicas/comparación, `print(...)`.
- [x] **Fase 2 — Control de flujo y funciones:** `if`/`else`, `while`, `break`/`continue`, `for i in a..b`, funciones (`fun`), parámetros agrupados (`int a, b, c`) y `return`. *(Pendiente menor: paréntesis opcionales en `for (i in a..b)`.)*
- [x] **Fase 3 — Estructuras y visibilidad:** `struct`, campos y métodos `public`/`private`, `this`, `new Tipo{...}`, acceso con `.` (`u.Nombre`), parámetros por referencia `*Tipo`.
- [ ] **Fase 4 — Arrays y listas:** `T[N]` fijo vs `T[]` dinámico, `T[] vacia`, indexado, `.Length`, `.Contains`, `.Add`, `.RemoveAt`, `for item in coleccion`.
- [ ] **Fase 5 — Interoperabilidad con Go:** `import` y llamadas a paquetes de Go.
- [ ] **Fase 6 — Concurrencia:** `async fun` y `await` sobre goroutines y channels.

### Más adelante (futuro)
- Operador ternario `cond ? a : b` tanto como expresión (`var x = cond ? a : b`) como sentencia ejecutando funciones sin retorno (`cond ? hacerA() : hacerB()`, estilo JS).
- `interface` para polimorfismo sobre `struct`.
- Lambdas (ej. `x => x > 5`).
- LINQ estilo C# (`.Where`, `.Select`, etc.).
- Sobrecarga de métodos simple estilo C#.
