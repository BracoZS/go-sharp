# Estado

Actualizado: 2026-12-06
Foco actual: Fase 4 — Arrays y listas

## Hecho
- **Fase 3 completada:** `struct`, campos/métodos `public`/`private` con normalización Go (`D-006`), `this` (`D-005`), `new Tipo{...}`, acceso `.`, `Tipo?` y parámetros `*Tipo` por referencia (`D-007`).
- `goyacc` con 0 conflictos, `make test` pasando (`12/12`) y `examples/phase3.gos` ejecutado correctamente.
- Spec `.agents/specs/phase3-structs.md` completada.

## En progreso
- Nada

## Siguiente
1. Redactar spec de Fase 4 (`.agents/specs/phase4-collections.md`) antes de implementar arrays/listas.
2. Implementar Fase 4 (`T[N]`, `T[]`, indexado, `.Length`, `.Contains`, `.Add`, `.RemoveAt`, `for item in coleccion`).

## Bloqueos y dudas
- Ninguno

## No tocar todavía
- Fase 5 (interop Go), Fase 6 (`async`/`await`).
- Futuro: ternario, `interface`, lambdas, LINQ, sobrecarga, `for (...)`, variables sin usar (`D-008`), extensión VS Code.
- Fuera de alcance: `class` con herencia estilo C#.
