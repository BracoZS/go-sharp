# go-sharp (`go#` / `gos`)

Lenguaje de programación minimalista (inspirado en C#, Kotlin, Go, Rust, Python, JS, etc.) que transpila a código Go limpio y legible.

## Al iniciar sesión

1. Lee `.agents/STATUS.md`. Siempre: es corto y dice dónde nos quedamos.
2. Lee solo lo que la tarea necesite, usando esta tabla.
3. Nunca leas `.agents/LOG.md` completo. Si necesitas historial, lee solo las primeras 20 líneas.

| Necesitas | Lee |
|---|---|
| Trabajar en una funcionalidad | `.agents/specs/<feature>.md` (usa `.agents/specs/_TEMPLATE.md` para nuevas specs) |
| Escribir código o correr comandos | `.agents/STACK.md` |
| Saber qué entra o sale del proyecto | `.agents/PROJECT.md` |
| Ver la meta y qué sigue | `.agents/ROADMAP.md` |
| Ver el diseño del lenguaje | `DESIGN.md` |
| Proponer un cambio de arquitectura o stack | `.agents/DECISIONS.md` |

## Reglas de trabajo

- Trabaja solo en el foco actual (`← ACTUAL` en `.agents/ROADMAP.md`). Lo que esté en Siguiente, Más adelante o "No tocar todavía" en `.agents/STATUS.md` no se implementa, aunque parezca fácil.
- Una tarea por sesión. Si surge algo fuera de foco, anótalo en "Siguiente" de `.agents/STATUS.md` y sigue con la tarea actual.
- Para funcionalidades complejas, escribe o confirma los pasos en `.agents/specs/<feature>.md` antes de programar.
- Si falta información para decidir, pregunta; no asumas.
- Pregunta antes de tomar decisiones de arquitectura, stack o alcance, y regístralas en `.agents/DECISIONS.md` con su motivo.
- Escribe documentos y comentarios en español.
- Sirve de guía para el desarrollador para que el lenguaje quede sólido: avisa proactivamente de posibles fallos, bugs, ambigüedades o problemas de diseño que detectes.
- Heurística: una pregunta es más barata que rehacer las cosas de nuevo.
- Nunca escribas secretos (claves, tokens, contraseñas) en estos archivos.

## Guardar estado y cerrar sesión

**No** actualices `.agents/` tras ediciones pequeñas, ajustes o iteraciones en curso.

Actualiza `.agents/` solo cuando:
- El usuario diga "cerrar sesión" / "guardar estado".
- Justo antes de un commit (cuando el usuario pida hacer commit).
- Se complete el foco actual (o un criterio "Listo cuando" en `.agents/ROADMAP.md` / spec activa).
- Cambies a una tarea diferente.

Si hubo avance sustancial pero el usuario puede seguir iterando, no escribas aún; pregunta en una línea: "¿Actualizo `.agents/`?"

Al actualizar:

1. Sobrescribe `.agents/STATUS.md` con el estado real (máximo 40 líneas).
2. Agrega una entrada arriba en `.agents/LOG.md` (`## YYYY-MM-DD (HH:MM) — <título>`, 24h), justo debajo del encabezado.
3. Si se tomaron decisiones, agrégalas al final de `.agents/DECISIONS.md`.
4. Si el usuario descartó algo, agrégalo a "Fuera de alcance" en `.agents/PROJECT.md`.
5. En `.agents/ROADMAP.md`, marca lo completado; si el foco actual terminó, mueve el primer ítem de Siguiente a Foco actual.
6. Responde solo con un resumen de 3 líneas.

## Skills

| Tarea | Skill |
|---|---|
| Gestionar PRs, issues, Actions o API de GitHub | `github` |
| Configurar entorno, dependencias o scripts de setup | `env-setup` |
