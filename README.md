# go# (`go-sharp`)

Lenguaje de programación minimalista que transpila a Go. 

File extension: `.gos` (eg. `hello.gos`).

## Comandos rápidos

Compilar el comando `gos`:

```bash
make build
```

Usar `gos` con el ejemplo de prueba:

```bash
# Ver el código Go generado en consola
./gos emit examples/hello.gos

# Generar el archivo .go en disco (crea out/hello.go)
./gos build examples/hello.gos

# Transpilar a out/hello.go y ejecutar al instante
./gos run examples/hello.gos
```

Correr las pruebas automáticas:

```bash
make test
```

## Diseño del lenguaje

Las decisiones de diseño se documentan en [DESIGN.md](./DESIGN.md).
