# Interpreter

A tree-walking interpreter: `exec` runs a statement, `eval` computes an expression, both directly over the AST. It trusts the checker and checks no types itself.

## A call

```mermaid
flowchart TD
    callIn["interp.Call(name, args)"] --> recov["defer: recover a runtime error"]
    recov --> invoke["call: a new Env for the parameters,<br/>linked to the function's own Env"]
    invoke --> body["execBlock: a new Env,<br/>exec each statement"]
    body --> how{"how did it end?"}
    how -- "return" --> value["the result"]
    how -- "fell off the end" --> hasRes{"has a result?"}
    hasRes -- "no" --> none["nil"]
    hasRes -- "yes" --> missing["runtime error: missing return"]
    body -.->|"fail: a panic with *errs.Error,<br/>from any depth"| caught["recovered in Call,<br/>returned as an error"]
```

A runtime error has to leave any number of nested calls at once, so inside the package it's a panic carrying an `*errs.Error`. `Interp.Call` is the only place that recovers it; no panic leaves the package. Any other panic is an interpreter bug and goes on.

Each statement returns a `ctrl`: it finished normally, or it ended with `return`, `break` or `continue`. A block stops at the first statement that didn't finish normally and passes that on.

## Envs

```mermaid
flowchart BT
    blockEnv["Env of each block in the body"] --> callEnv["Env of the call: parameters"]
    callEnv --> closure["the function's Env:<br/>where it was created"]
    closure --> globals["globals: top-level functions"]
    globals --> builtins["builtins, EOF"]
```

A function value keeps the Env it was created in: for a top-level function that's the globals, for a function literal the Env around it. That's the whole of closures.

## eval

`eval` computes an expression, then applies the conversion the checker recorded for it in `Info.Convert`, if any: a rune widened to an int for an operator, an int stored into a rune. Binary operators read the operands' type from `Info.Types` to choose between `+` on ints and `+` on strings.

Values are plain Go values:

| Type | At runtime |
|---|---|
| `int` | `int64` |
| `rune` | `int32` |
| `bool` | `bool` |
| `string` | `[]rune` |
| `[]T` | `[]any` |
| `func` | `*Function`, `*Builtin`, or `nil` |

## Nothing changes in place

Strings and slices are values: assignment copies. Instead of copying on every assignment, nothing is ever changed in place. `m[i][j] = v` evaluates the indexes, then stores into `m` a changed copy of `m` holding a changed copy of `m[i]`:

```mermaid
flowchart LR
    old["m: [ row0, row1 ]"] --> newRow["copy of row1 with [j] = v"]
    newRow --> newM["copy of m with [1] = new row"]
    newM --> store["m = the new copy"]
```

So two variables can share one slice safely, and `t := s` costs nothing.

## Loop variables

Like Go 1.22: the variables a `for` declares live in an Env of the loop's own, and each iteration gets a copy of it before `post` runs. A closure made in one iteration keeps that iteration's `i`.

Back: [Checker](04-checker.md) · Next: [Go bridge](06-go-bridge.md)
