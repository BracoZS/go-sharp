# Roadmap

Solo se trabaja en el ítem marcado con `← ACTUAL`.

## Meta final
Contar con el transpilador `gos` funcional hasta la Fase 6 definida en `DESIGN.md` (estructuras, colecciones, interoperabilidad con Go y `async`/`await`), generando código Go limpio y legible.

## Foco actual ← ACTUAL
Fase 4 — Arrays y listas (`T[N]` fijo vs `T[]` dinámico, `T[] vacia`, indexado, `.Length`, `.Contains`, `.Add`, `.RemoveAt` solo en `T[]`, `for item in coleccion`).
Listo cuando:
- [ ] Se soportan arrays fijos (`int[3] a = [1, 2, 3]`), listas dinámicas (`int[] b = [1, 2, 3]`), lista vacía (`int[] vacia`) e indexado (`a[0]`).
- [ ] Funcionan `.Length`, `.Contains(x)` en ambos y `.Add(x)`, `.RemoveAt(i)` en listas dinámicas (`T[]`).
- [ ] Funciona `for item in coleccion { ... }` sobre arrays y listas.
- [ ] `make test` pasa con pruebas de Fase 4 sin romper Fases 0–3.

## Siguiente
1. **Fase 5 — Interoperabilidad con Go:** `import` y llamadas a paquetes Go. Listo cuando `make test` valida importar y usar paquetes estándar de Go desde `.gos`.
2. **Fase 6 — Concurrencia (`async`/`await`):** `async fun` y `await` sobre goroutines y channels. Listo cuando `make test` valida ejecución concurrente y retorno de resultados.

## Completado
- [x] **Fase 0 — Setup mínimo:** CLI `gos`, `goyacc`, salida en `out/`.
- [x] **Fase 1 — Núcleo del lenguaje:** comentarios, `;` opcional, `var`, `const`, tipos, nullables (`T?`), expresiones, `print`.
- [x] **Fase 2 — Control de flujo y funciones:** `if`/`else`, `while`, `for i in a..b`, `fun`, parámetros agrupados y `return`.
- [x] **Fase 3 — Estructuras y visibilidad:** `struct`, `public`/`private` normalizado, `this`, `new Tipo{...}`, `.`, `*Tipo` por referencia (`12/12` tests PASS, 0 conflictos en `goyacc`).

## Más adelante
- Operador ternario `cond ? a : b` (como expresión y como sentencia ejecutando funciones sin retorno, estilo JS).
- `interface` para polimorfismo sobre `struct`.
- Lambdas (prerrequisito natural para LINQ).
- LINQ estilo C# (`.Where`, `.Select`, etc.).
- Sobrecarga de métodos simple estilo C#.
- Paréntesis opcionales en `for (i in a..b)` (ajuste menor de Fase 2).
- Soporte de variables sin usar (`_ = nombreVar` + warning, `D-008`).
- Extensión de VS Code para `.gos` (coloreado TextMate en 3 JSONs y LSP a futuro).
