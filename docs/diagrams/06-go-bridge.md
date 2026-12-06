# Go bridge

How Go code calls a goyda function: directly with `Program.Call`, or from a template through `FuncMap`.

## A call from a template

```mermaid
sequenceDiagram
    participant T as text/template
    participant F as FuncMap function
    participant P as Program.Call
    participant I as interp.Call

    T->>F: price .Cents, as Go values
    F->>P: the same arguments, as any
    P->>P: check the name, the argument count
    P->>P: fromGo: each argument into a goyda value
    P->>I: goyda values
    I-->>P: the result, or a runtime error
    P->>P: toGo: the result into a Go value
    P-->>F: Go value, error
    F-->>T: (R, error), and an error stops Execute
```

`FuncMap` builds each function with `reflect.MakeFunc`, with the signature `func(any, …) (R, error)`: the parameters are `any`, so a template can pass any Go integer to an `int` parameter, and `R` is the Go type of the result.

Left out of `FuncMap`: `main`, functions without a result (`template.Funcs` would panic on them), and functions that take or return functions.

## Values at the boundary

| goyda | Go result | Go argument accepted |
|---|---|---|
| `int` | `int` | any integer type |
| `rune` | `rune` | any integer type |
| `bool` | `bool` | `bool` |
| `string` | `string` | any string type; invalid UTF-8 becomes U+FFFD |
| `[]T` | `[]T'`, `T'` for `T` | any slice or array whose elements convert |
| `func` | — | — |

A wrong argument is an `*errs.Error` without a line, `cannot use int as string value in argument 1 of greet`, never a panic.

## Streams

`Interpreter.Load` binds the program to `Stdout` and to `Stdin`: every call of the loaded program writes to the same `Stdout`, and reads `Stdin` on from where the last call stopped. A nil stream discards output or reads as empty.

Calls into one `Program` must not run concurrently: they share its streams and its input reader.

Back: [Interpreter](05-interpreter.md) · Next: [REPL](07-repl.md)
