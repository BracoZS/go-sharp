# Estado

Actualizado: 2026-12-06
Foco actual: Fase 3 — Estructuras y visibilidad

## Hecho
- Spec de Fase 3 redactada en `.agents/specs/phase3-structs.md`.
- Fix en `internal/codegen/codegen.go`: variables/constantes top-level visibles desde funciones (`D-009`), con test `TestTopLevelVarsAccessibleFromFunctions` pasando (`9/9`).
- Decisiones `D-001` a `D-009` registradas en `.agents/DECISIONS.md`.

## En progreso
- Listo para iniciar implementación de Fase 3 (`struct`, visibilidad, `this`, `new`, `.`, `*Tipo`).

## Siguiente
1. Implementar Fase 3 siguiendo `.agents/specs/phase3-structs.md` (lexer → AST → parser con 0 conflictos → codegen → tests).
2. Ajustes menores anotados: paréntesis opcionales en `for (i in a..b)` y soporte de variables sin usar (`_ = nombreVar`, `D-008`).

## Bloqueos y dudas
- Ninguno

## No tocar todavía
- Fase 4 (arrays/listas), Fase 5 (interop Go), Fase 6 (`async`/`await`).
- Futuro: ternario, `interface`, lambdas, LINQ estilo C#, sobrecarga de métodos.
- Fuera de alcance: `class` con herencia estilo C#.
