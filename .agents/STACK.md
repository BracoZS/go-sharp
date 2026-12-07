# Stack y convenciones

## Stack

| Capa | Tecnología | Versión | Nota |
|---|---|---|---|
| Lenguaje / Runtime | Go | 1.26.0 | Módulo `github.com/BracoZS/go-sharp` |
| Parser generator | goyacc (`golang.org/x/tools`) | v0.53.0 | Declarado como `tool` en `go.mod` |
| Distribución CLI | `go install ./cmd/gos` | — | Binario `gos`; emite `.go` en `out/` |
| SO soportados | TBD | TBD | — |

## Estructura del repositorio
- `cmd/gos/` — punto de entrada del CLI (`emit`, `build`, `run`)
- `internal/lexer/` — tokenizador e inserción automática de `;`
- `internal/parser/` — gramática `goyacc` (`parser.y`) y parser generado
- `internal/ast/` — nodos del árbol de sintaxis abstracta
- `internal/codegen/` — generación de código Go limpio
- `internal/transpiler/` — orquestación del transpilador y tests
- `examples/` — archivos `.gos` de ejemplo
- `DESIGN.md` — especificación borrador del lenguaje y plan por fases

## Comandos

| Acción | Comando |
|---|---|
| Generar parser | `make generate` (`go generate ./internal/...`) |
| Compilar CLI | `make build` (`go build -o gos ./cmd/gos`) |
| Instalar CLI | `go install ./cmd/gos` |
| Probar ejemplo | `make run-example` (`./gos run examples/hello.gos`) |
| Tests | `make test` (`go test -v ./cmd/... ./internal/...`) |
| Limpiar | `make clean` |

## Convenciones
- Código: TBD
- Errores: TBD
- Git: TBD
- Tests: tests end-to-end en `internal/transpiler/` que transpilan `.gos` y ejecutan el Go generado

## Evitar
- Editar a mano archivos generados por `goyacc` (`internal/parser/parser.go`, `internal/parser/y.output`) sin usar `make generate`.
