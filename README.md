# goyda

[![CI](https://github.com/supanygga/goyda/actions/workflows/ci.yml/badge.svg)](https://github.com/supanygga/goyda/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/supanygga/goyda.svg)](https://pkg.go.dev/github.com/supanygga/goyda)
[![Release](https://img.shields.io/github/v/release/supanygga/goyda)](https://github.com/supanygga/goyda/releases/latest)

`goyda` is a small statically typed language and its interpreter, written in Go with no dependencies outside the standard library. It was made for short user-defined functions that Go templates call on the fly; use it however you like: call its functions from Go, run whole programs from a file, or try things in the REPL.

```go
func price(cents int) string {
    if cents < 0 {
        fail("price must not be negative")
    }
    return sprintf("%d.%02d $", cents / 100, cents % 100)
}
```

## Install

```sh
go get github.com/supanygga/goyda                       # the library
go install github.com/supanygga/goyda/cmd/goyda@latest  # the command
```

## From Go

`Load` parses and checks a program once; `FuncMap` hands its functions to `text/template` or `html/template`.

```go
prog, err := goyda.Load(src) // the price function above
if err != nil {
	log.Fatal(err) // every compile error, one per line
}
tmpl := template.Must(template.New("page").Funcs(prog.FuncMap()).Parse("Total: {{ price .Cents }}"))
tmpl.Execute(os.Stdout, map[string]int{"Cents": 2240}) // Total: 22.40 $
```

- Each function becomes `func(any, …) (R, error)`: an `int` parameter takes any Go integer, a `string` any string, a slice any slice or array whose elements convert. A runtime error or `fail(msg)` stops the template with an error.
- `prog.Call("price", 2240)` calls a function directly and returns a Go value.
- `goyda.Run(src)` runs a whole program, starting at `main`. Set the streams with `&goyda.Interpreter{Stdin: …, Stdout: …, Stderr: …}`; the zero value reads nothing and discards output.
- Errors carry a line: `Error at line 3: undefined: y`. Compile errors come all at once, as an `errs.List`; a runtime error is one `*errs.Error`. `errors.As(err, &e)` with `e *errs.Error` works for both.

## From the command line

```sh
goyda hello.gyd               # runs main
goyda sum.gyd < numbers.txt   # with data on stdin
goyda                         # the REPL
```

```
>>> x := 2
>>> x * 21
42
>>> func sq(n int) int { return n * n }
>>> sq(x)
4
```

Exit code: 0 — ok, 1 — the program failed, 2 — wrong arguments or an unreadable file.

## The language at a glance

```go
func count(words []string, min int) int {
    n := 0
    for i := 0; i < len(words); i = i + 1 {
        if len(words[i]) >= min {
            n = n + 1
        }
    }
    return n
}

func main() {
    words := []string{"go", "templates", "café"}
    words = []string{words..., "interpreters"} // a slice grows by a literal with a spread
    s := "café"
    s[0] = 'C'                                 // strings are runes, and they can change
    printf("%d %s %c\n", count(words, 3), s, s[1])
}
```

- Types: `int`, `bool`, `string`, `rune`, `[]T`, `func(…) R`. Strings and slices are values: assignment copies.
- `rune` and `int` convert into each other implicitly, like in C; `len` and `s[i]` count runes, not bytes.
- Builtins: `print`, `println`, `printf`, `sprint`, `sprintln`, `sprintf`, `len`, `fail`; for stdin `readln`, `eof`, `getchar`, `putchar`, `atoi`; `isdigit`, `isalpha`, `isspace`, `isupper`, `islower`, `toupper`, `tolower` (for any Unicode letter); the constant `EOF`.
- `;` is optional. Functions have at most one result.

## Limitations

- No floats, maps, structs, pointers, packages, `switch`, `++`, multiple results or goroutines.
- Calls into one loaded program must not run concurrently: synchronise them yourself.
- A runaway recursion overflows Go's stack and crashes the process.

## More

- **The whole language**: [docs/language.md](docs/language.md); for readers who know Go, [the differences from Go](docs/differences-from-go.md).
- **Examples**: programs by topic in [examples/](examples), each with its expected output; the Go side in [example_test.go](example_test.go).
- **How it works inside**, as diagrams:
  1. [Overview](docs/diagrams/01-overview.md): from source text to a result, and where errors stop it.
  2. [Lexer](docs/diagrams/02-lexer.md): tokens, and where a semicolon is inserted.
  3. [Parser](docs/diagrams/03-parser.md): statements, Pratt expressions, recovery after an error.
  4. [Checker](docs/diagrams/04-checker.md): scopes, types, and the conversions it records for the interpreter.
  5. [Interpreter](docs/diagrams/05-interpreter.md): environments, values, calls and runtime errors.
  6. [Go bridge](docs/diagrams/06-go-bridge.md): how Go values become goyda values and back.
  7. [REPL](docs/diagrams/07-repl.md): replaying the session, and the input tape.

## License

MIT, see [LICENSE](LICENSE).
