# Estado

Actualizado: 2026-12-06
Foco actual: Fase 3 — Estructuras y visibilidad

## Hecho
- Estructura de contexto creada (`AGENTS.md` y `.agents/`).
- Decisiones de diseño registradas (`D-001` a `D-008`) y `DESIGN.md` / `ROADMAP.md` actualizados.
- Fases 0, 1 y 2 completadas y pasando `make test`.

## En progreso
- Nada

## Siguiente
1. Escribir spec de Fase 3 (`.agents/specs/phase3-structs.md`) con `struct` valor + `this`, `public`/`private`, `*Tipo` por referencia y cuidado LALR(1).
2. Implementar Fase 3 y agregar pruebas en `internal/transpiler/`.
3. Ajustes menores anotados: paréntesis opcionales en `for (i in a..b)` y soporte de variables sin usar (`_ = nombreVar`, `D-008`).

## Bloqueos y dudas
- Ninguno

## No tocar todavía
- Fase 4 (arrays/listas), Fase 5 (interop Go), Fase 6 (`async`/`await`).
- Futuro: `interface`, lambdas, LINQ estilo C#, sobrecarga de métodos.
- Fuera de alcance: `class` con herencia estilo C#.
