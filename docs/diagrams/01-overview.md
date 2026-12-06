# Overview

From source text to a result. Each stage hands the next one a finished product: tokens, a tree, a table of types. A stage that finds errors stops the way: a program with syntax errors isn't type-checked, a program with type errors isn't run.

```mermaid
flowchart TD
    src["source text"] --> lexer["lexer<br/>tokens, ';' inserted at newlines"]
    lexer --> parser["parser.Parse<br/>*ast.Program"]
    parser -- "syntax errors" --> e1["errs.List"]
    parser --> checker["checker.Check<br/>Info: Types, Vars, Convert, Funcs"]
    checker -- "type errors" --> e2["errs.List"]
    checker --> setup["interp.New<br/>builtins and functions in Envs"]
    setup --> prog["goyda.Program"]

    prog --> fromGo["Program.Call, FuncMap"]
    prog --> run["Interpreter.Run<br/>calls main"]
    fromGo --> walk["interp.Call<br/>exec and eval over the tree"]
    run --> walk
    walk -- "runtime error, fail(msg)" --> e3["*errs.Error"]
    walk --> result["result as a Go value"]
```

- `Interpreter.Load` is everything down to `goyda.Program`; `Run` is `Load`, then `main`.
- The lexer and the parser share one `errs.Collector`, so syntax errors from both come in one `errs.List`, in source order; after 10, "too many errors".
- The checker doesn't change the tree: what it computes goes into `checker.Info`, and the interpreter reads types from there instead of checking anything itself.
- A runtime error stops the call at once, from any depth, and comes back to Go as one `*errs.Error`.

## Packages

```mermaid
flowchart LR
    cmd["cmd/goyda<br/>CLI, REPL"] --> goyda
    cmd --> parser
    cmd --> checker
    cmd --> interp
    cmd --> lexer
    goyda["goyda<br/>Interpreter, Program"] --> parser
    goyda --> checker
    goyda --> interp
    parser --> lexer
    lexer --> token
    parser --> ast
    checker --> ast
    checker --> types
    interp --> checker
    interp --> ast
    ast --> op
```

`errs` is used by every stage and is left out. The REPL goes past `goyda` to the stages themselves: it rebuilds and reruns a program for every input (see [REPL](07-repl.md)).

Next: [Lexer](02-lexer.md) · [Parser](03-parser.md) · [Checker](04-checker.md) · [Interpreter](05-interpreter.md) · [Go bridge](06-go-bridge.md) · [REPL](07-repl.md)
