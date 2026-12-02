# Diseño de `go-sharp` (`gos`)

Documento vivo donde registramos las decisiones de diseño del lenguaje.

## 1. Visión general

- **Objetivo:** Lenguaje propio con sintaxis minimalista que transpila a código Go legible.
- **CLI y extensión:** Comando `gos`, archivos fuente con extensión `.gos`.
- **Flujo inicial:** Compilar `.gos` a `.go` (`gos build` / `gos emit`) y ejecutar (`gos run`).

## 2. Estado actual

- [x] Setup mínimo del transpilador con `goyacc` y pipeline end-to-end.
- [x] Prueba de vida descartable: `print("hola mundo")`.
- [ ] Sintaxis base (bloques, fin de sentencia, comentarios).
- [ ] Variables, constantes y tipos básicos.
- [ ] Expresiones y operadores.
- [ ] Control de flujo (`if`, bucles, etc.).
- [ ] Funciones.
- [ ] Estructuras de datos e interoperabilidad con Go.

## 3. Decisiones pendientes

_(Aquí iremos anotando cada regla del lenguaje a medida que la definamos.)_
