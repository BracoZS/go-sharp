# Log

Solo prepend (lo más reciente primero), una entrada por sesión (`## YYYY-MM-DD (HH:MM) — <título>`, 24h). Nunca leer completo: ante la duda, leer solo las primeras 20 líneas.

## 2026-12-06 (23:35) — Privacidad estricta a nivel de struct (D-010)
- Hecho: Validación de acceso a campos/métodos `private` desde fuera del `struct` en `codegen.go`, registrada `D-010` y tests (`13/13` PASS).
- Pendiente: Redactar spec de Fase 4 (`.agents/specs/phase4-collections.md`).

## 2026-12-06 (23:05) — Fase 3 completada: structs, visibilidad, this y *Tipo
- Hecho: Implementada Fase 3 en lexer, AST, parser (0 conflictos en `goyacc`), codegen, tests (`12/12` PASS) y `examples/phase3.gos`. Promovida Fase 4 a foco actual.
- Pendiente: Commit + push de Fase 3 y redactar spec de Fase 4 (`.agents/specs/phase4-collections.md`).

## 2026-12-06 (22:57) — Fix variables top-level (D-009) y spec de Fase 3
- Hecho: Emitidas `var`/`const` top-level en scope de paquete en `codegen.go` con test de regresión (`9/9` PASS), registrada `D-009` y creada `.agents/specs/phase3-structs.md`.
- Pendiente: Implementar Fase 3 siguiendo `.agents/specs/phase3-structs.md`.

## 2026-12-06 (22:41) — Decisión D-008: variables sin usar permitidas
- Hecho: Registrada `D-008` en `DECISIONS.md`, `DESIGN.md` y `STATUS.md` (permitir variables locales sin usar emitiendo `_ = nombreVar` solo cuando no se lean, con warning en `gos` a futuro).
- Pendiente: Redactar spec de Fase 3 (`.agents/specs/phase3-structs.md`) e implementar.

## 2026-12-06 (22:20) — Refinamiento de diseño y roadmap (D-001 a D-007)
- Hecho: Actualizados `DESIGN.md`, `ROADMAP.md`, `PROJECT.md`, `DECISIONS.md`, `AGENTS.md` y `STATUS.md` con alias `go#`, solo `struct` (valor + `this`), `public`/`private` normalizado, `*Tipo` por referencia (`fn(u)`), `T[N]`/`T[]`, paréntesis opcionales, separación de Fase 5/6 y futuros (lambdas, LINQ, sobrecarga, `interface`).
- Pendiente: Redactar spec de Fase 3 (`.agents/specs/phase3-structs.md`) e implementar.

## 2026-12-06 (20:58) — Inicio de contexto del proyecto
- Hecho: Creada la estructura de memoria del proyecto (`AGENTS.md` y `.agents/`).
- Pendiente: Revisar `.agents/PROJECT.md` y `.agents/ROADMAP.md` antes de iniciar la Fase 3.
