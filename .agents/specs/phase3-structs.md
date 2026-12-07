# Spec: Fase 3 — Estructuras y visibilidad

Estado: borrador
Foco: Fase 3 — Estructuras y visibilidad

## Qué hace
Permite definir `struct` en `go#` con campos y métodos `public`/`private` (privado por defecto), usar `this` dentro de métodos, instanciar valores con `new Tipo{...}`, leer/escribir campos y llamar métodos con `.`, usar tipos `struct` en variables/nullables/parámetros (incluyendo parámetros agrupados `fun f(Usuario a, b)`), y pasar parámetros por referencia con `fun f(*Tipo u)` llamados como `f(u)`.

## Fuera de alcance
- `class` y herencia (`D-001`).
- `interface`, constructores especiales, embeddings o genéricos.
- Arrays/listas (`Fase 4`), `import` (`Fase 5`), `async`/`await` (`Fase 6`).
- Ajustes menores separados (`for (i in a..b)`, `_ = nombreVar` de `D-008`, ternario).

## Comportamiento y casos borde
- **Visibilidad (`D-006`):** `public` / `private` (privado por defecto) en `struct`, campos y métodos. El transpilador normaliza la primera letra al emitir Go (`public` → Mayúscula, `private` → minúscula) tanto en declaraciones como en `new Tipo{...}` y accesos con `.`.
- **Semántica valor + `this` (`D-005`):**
  - `new Usuario{...}` transpila a `Usuario{...}` (valor en Go).
  - `Usuario?` transpila a `*Usuario` (nullable en Go).
  - Los métodos del `struct` se generan como `func (this *Usuario) Metodo(...) ...`.
  - Usar `this` fuera de un método devuelve error de transpilación.
- **Parámetros por referencia (`D-007`):**
  - `fun renombrar(*Usuario u)` declara un parámetro por referencia (no-nullable, distinto de `Usuario?`).
  - Se llama como `renombrar(u)`. El codegen consulta la firma: si `u` es valor (`Usuario`) emite `&u`; si ya es puntero (`*Usuario` / `Usuario?`) lo pasa directo; si es una expresión no direccionable (ej. `new Usuario{...}`) usa `_gosPtr(...)`.
- **Encadenamiento y mutación:**
  - Lectura/escritura de campos: `u.Nombre`, `u.Nombre = "Ana"`, `this.edad = this.edad + 1`, `a.b.c`.
  - Llamadas a métodos como expresión o sentencia: `u.CumplirAnios()`, `print(u.Saludo())`.
- **Nullables en structs:**
  - `Usuario? inv` inicia en `nil`; `inv = new Usuario{...}` envuelve con `_gosPtr(...)`.
  - Campos nullables inicializados en `new Usuario{apodo: "D"}` envuelven con `_gosPtr(...)`.
- **Gramática LALR(1):**
  - `goyacc` debe compilar con **0 conflictos** shift/reduce y reduce/reduce (cuidando `IDENT` como tipo propio en declaraciones, retornos y `fun foo(Usuario a, b)`).

## Archivos involucrados
- `internal/lexer/lexer.go` — nuevos tokens: `struct`, `public`, `private`, `new`, `this`, `.` (`TokenDot`), `:` (`TokenColon`); auto-`;` para `this`.
- `internal/ast/ast.go` — nuevos nodos: `StructDecl`, `FieldDecl`, `MethodDecl`, `StructLit`, `FieldInit`, `MemberExpr`, `MethodCallExpr`, `ThisExpr`; `TypeSpec.ByRef`; `AssignStmt.Target` (expresión asignable) y `Program.Structs`.
- `internal/parser/parser.y` — reglas para `struct`, campos/métodos, `new Tipo{...}`, acceso `.`, llamadas a métodos, `this`, tipos propios y `*Tipo` en parámetros.
- `internal/codegen/codegen.go` — tabla de structs, scopes tipados (`map[string]*ast.TypeSpec`), normalización `public`/`private`, pointer receivers `this`, resolución automática de referencia en llamadas a `*Tipo`.
- `internal/transpiler/transpiler_test.go` — pruebas end-to-end de Fase 3.
- `examples/phase3.gos` — ejemplo ejecutable de Fase 3.

## Pasos
1. Actualizar `internal/lexer/lexer.go` con las nuevas keywords/tokens y regla de auto-`;` para `this`.
2. Extender `internal/ast/ast.go` con los nodos de `struct`, acceso `.`, `new`, `this`, `ByRef` y asignaciones a miembros.
3. Actualizar `internal/parser/parser.y`, ejecutar `make generate` y verificar **0 conflictos** en `goyacc`.
4. Actualizar `internal/codegen/codegen.go` con registro de structs, scopes con tipo, normalización de visibilidad y paso automático por referencia para `*Tipo`.
5. Agregar pruebas en `internal/transpiler/transpiler_test.go` y `examples/phase3.gos`; verificar con `make test` y `./gos run examples/phase3.gos`.

## Criterios de aceptación
- [ ] `struct` con campos y métodos `public`/`private` (privado por defecto) y `this` transpilan y ejecutan correctamente en Go respetando visibilidad normalizada.
- [ ] `new Tipo{...}`, lectura/escritura con `.`, llamadas a métodos y `Tipo?` nullable funcionan en expresiones y sentencias.
- [ ] `fun f(*Tipo u)` se llama como `f(u)` y muta la instancia original.
- [ ] `fun foo(Usuario a, b)` y tipos propios en declaraciones/retornos parsean con **0 conflictos** en `goyacc`.
- [ ] `make test` pasa completo (Fases 0, 1, 2 y 3).

## Decisiones relacionadas
- `D-001`, `D-005`, `D-006`, `D-007`
