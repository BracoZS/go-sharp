# Roadmap

Solo se trabaja en el ítem marcado con `← ACTUAL`.

## Meta final
Contar con el transpilador `gos` funcional hasta la Fase 6 definida en `DESIGN.md` (estructuras, colecciones, interoperabilidad con Go y `async`/`await`), generando código Go limpio y legible.

## Foco actual ← ACTUAL
Fase 3 — Estructuras y visibilidad (`struct`, campos y métodos `public`/`private`, `this`, `new Tipo{...}`, acceso con `.`, parámetros por referencia `*Tipo`).
Listo cuando:
- [ ] Se pueden declarar `struct` con campos y métodos `public`/`private` (privado por defecto, normalizando mayúsculas en Go) y uso de `this`.
- [ ] Se soportan instancias con `new Tipo{...}`, acceso a campos/métodos con `.` y parámetros por referencia `fun f(*Tipo u)` llamados como `f(u)`.
- [ ] Tipos propios funcionan en parámetros agrupados (`fun foo(Usuario a, b)`) sin conflictos LALR(1) en `goyacc`.
- [ ] `make test` pasa con pruebas de Fase 3 sin romper Fases 0–2.

## Siguiente
1. **Fase 4 — Arrays y listas:** `T[N]` fijo vs `T[]` dinámico, `T[] vacia`, indexado, `.Length`, `.Contains`, `.Add`, `.RemoveAt` (solo `T[]`), `for item in coleccion`. Listo cuando `make test` y un ejemplo `.gos` validan arrays, listas y sus métodos.
2. **Fase 5 — Interoperabilidad con Go:** `import` y llamadas a paquetes Go. Listo cuando `make test` valida importar y usar paquetes estándar de Go desde `.gos`.
3. **Fase 6 — Concurrencia (`async`/`await`):** `async fun` y `await` sobre goroutines y channels. Listo cuando `make test` valida ejecución concurrente y retorno de resultados.

## Más adelante
- Operador ternario `cond ? a : b` (como expresión y como sentencia ejecutando funciones sin retorno, estilo JS).
- `interface` para polimorfismo sobre `struct`.
- Lambdas (prerrequisito natural para LINQ).
- LINQ estilo C# (`.Where`, `.Select`, etc.).
- Sobrecarga de métodos simple estilo C#.
- Paréntesis opcionales en `for (i in a..b)` (ajuste menor de Fase 2).
