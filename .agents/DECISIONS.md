# Decisiones

Solo append. Una entrada por decisión (`D-001`, `D-002`...). Si una decisión se revierte, no la borres: cambia su estado y agrega una nueva entrada.

## D-001: Solo `struct`, sin `class` ni herencia (2026-12-06)
- Decisión: Usar únicamente `struct` (con composición y, más adelante, `interface`), descartando `class` con herencia estilo C#.
- Motivo: Go no tiene clases ni herencia; emular herencia de C# genera código Go verboso y con trampas de dispatch, rompiendo el objetivo de transpilar a Go limpio y legible.
- Alternativas descartadas: `class` con herencia estilo C#; tener `class` (referencia) y `struct` (valor) sin herencia.
- Estado: activa

## D-002: Sintaxis de arrays fijos `T[N]` y listas dinámicas `T[]` (2026-12-06)
- Decisión: `T[N]` transpila a array fijo `[N]T` en Go; `T[]` transpila a slice dinámico `[]T`. Las listas vacías usan `T[] nombre` (se elimina `[]T`). `.Add` y `.RemoveAt` solo aplican a `T[]`; `.Length` y `.Contains` aplican a ambos.
- Motivo: Mantener una sola sintaxis consistente de tipos y respetar la inmutabilidad de tamaño de los arrays fijos en Go.
- Alternativas descartadas: Mezclar `int[]` con `var vacia []int`.
- Estado: activa

## D-003: Paréntesis siempre opcionales en control de flujo (2026-12-06)
- Decisión: Permitir con o sin paréntesis en `if`, `while` y `for` (incluyendo `for (i in a..b)`).
- Motivo: Evita reglas ambiguas sobre cuándo una condición es "simple" y da comodidad a devs de C#/JS y Go/Rust.
- Alternativas descartadas: Paréntesis obligatorios; paréntesis opcionales solo para expresiones simples.
- Estado: activa

## D-004: Separar Interoperabilidad con Go (Fase 5) y Concurrencia (Fase 6) (2026-12-06)
- Decisión: Dividir la antigua Fase 5 en Fase 5 (Interoperabilidad con Go / `import`) y Fase 6 (Concurrencia / `async`/`await`), en ese orden.
- Motivo: Son áreas independientes y tener `import` antes permite probar `async`/`await` con paquetes reales de Go (`time`, `net/http`).
- Alternativas descartadas: Mantenerlas juntas; implementar concurrencia antes que `import`.
- Estado: activa

## D-005: `new Tipo{...}` como valor con pointer receivers en métodos (2026-12-06)
- Decisión: `new Usuario{...}` transpila a `Usuario{...}` (valor en Go); `Usuario?` transpila a `*Usuario` (nullable/referencia); los métodos declarados en `struct` generan pointer receivers (`func (u *Usuario) ...`).
- Motivo: Mantiene 100% consistente la distinción `T` (valor, no-nullable) vs `T?` (`*T`, referencia/nullable), genera Go idiomático y legible, y permite mutar estado en métodos gracias a que Go toma `&u` automáticamente.
- Alternativas descartadas: Hacer que `new Usuario{...}` siempre devuelva `*Usuario`.
- Estado: activa

## D-006: `this` en métodos y visibilidad controlada por `public`/`private` (2026-12-06)
- Decisión: Usar `this` para referenciar la instancia dentro de métodos de `struct`. Las keywords `public`/`private` (privado por defecto) definen la visibilidad y el transpilador normaliza la capitalización al generar Go (`public` → Mayúscula, `private` → minúscula).
- Motivo: Cercanía con C# y evitar que la regla de mayúsculas de Go sea una restricción sintáctica rígida en `go#` (queda solo como convención recomendada).
- Alternativas descartadas: Usar `self`; exigir error de compilación por mayúscula/minúscula.
- Estado: activa

## D-007: Parámetros por referencia `*Tipo` con llamada implícita `fn(u)` (2026-12-06)
- Decisión: Usar `*Tipo` en parámetros de función (`fun renombrar(*Usuario u)`) exclusivamente para paso por referencia mutable (separado de `Tipo?` nullable), y llamarlo de forma limpia como `renombrar(u)` sin operador en la llamada.
- Motivo: Evita agregar la keyword `ref`, no invierte el significado universal de `*u` (dereferencia en C/Go/Rust) y abstrae la ceremonia de `&u` en `go#`.
- Alternativas descartadas: `ref Tipo` / `ref u`; pasar `*u` en la llamada; exigir `&u` en la llamada.
- Estado: activa

## D-008: Permitir variables sin usar en `go#` (2026-12-06)
- Decisión: No heredar el error de compilación de Go por variables locales sin usar; el transpilador emitirá `_ = nombreVar` automáticamente cuando una variable no se use (y a futuro podrá emitir un warning).
- Motivo: Mejor ergonomía al desarrollar y prototipar en `go#`, sin fricción innecesaria al compilar el Go generado.
- Alternativas descartadas: Mantener la regla estricta de Go (error de compilación por variable sin usar).
- Estado: activa

## D-009: Variables/constantes top-level visibles en funciones y retornos nullables estrictos (2026-12-06)
- Decisión: Las declaraciones `var`/`const`/tipadas en el nivel superior de un archivo viven en scope de archivo/paquete (visibles desde cualquier `fun` del mismo archivo). Devolver un valor `T?` exige tipo de retorno `T?` (no se desreferencia implícitamente hacia `T`).
- Motivo: Evita errores `undefined` al acceder desde funciones a estado top-level (como en scripts top-level de C#/Python/JS) y mantiene la seguridad del sistema de nullables sin *null pointers* silenciosos.
- Alternativas descartadas: Encerrar `var`/`const` top-level dentro de `main()`; desreferenciar `T?` automáticamente en `return`.
- Estado: activa

## D-010: Privacidad a nivel de `struct` validada por `gos` (2026-12-06)
- Decisión: `private` (y miembros sin modificador) solo son accesibles con `.` dentro de los métodos del mismo `struct` (estilo C#/Kotlin), devolviendo error de transpilación si se acceden desde fuera. Se permite inicializar campos privados en `new Tipo{...}` mientras no existan constructores.
- Motivo: Quien escribe `private` en `go#` espera encapsulación real por `struct` incluso dentro del mismo archivo/paquete; a futuro se podrá agregar `internal` para visibilidad de paquete.
- Alternativas descartadas: Privacidad solo a nivel de paquete (estilo Go); bloquear también `new Tipo{...}` sin tener constructores.
- Estado: activa
