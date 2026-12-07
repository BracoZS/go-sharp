# Roadmap

Solo se trabaja en el ítem marcado con `← ACTUAL`.

## Meta final
Contar con el transpilador `gos` funcional hasta la Fase 5 definida en `DESIGN.md` (estructuras, colecciones, imports de Go y `async`/`await`), generando código Go limpio y legible.

## Foco actual ← ACTUAL
Fase 3 — Estructuras y visibilidad (`struct`, campos y métodos `public`/`private`, `new Tipo{...}`, acceso con `.`).
Listo cuando:
- [ ] Se pueden declarar `struct` con campos y métodos `public`/`private` (privado por defecto) en `.gos` y transpilan a Go respetando visibilidad.
- [ ] Se soportan instancias con `new Tipo{...}` y acceso a campos/métodos con `.`.
- [ ] `make test` pasa con pruebas de Fase 3 sin romper Fases 0–2.

## Siguiente
1. **Fase 4 — Arrays y listas:** definir sintaxis de declaración/literales, indexado, `.Length`, `.Add`, `.RemoveAt`, `.Contains`, `for item in coleccion`. Listo cuando `make test` y un ejemplo `.gos` validan arrays, listas y sus métodos.
2. **Fase 5 — Imports de Go y `async`/`await`:** `import`, llamadas a paquetes Go, `async fun` y `await` sobre goroutines/channels. Listo cuando `make test` valida interoperabilidad con paquetes Go y ejecución concurrente.

## Más adelante
- TBD
