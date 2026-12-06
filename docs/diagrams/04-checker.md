# Checker

The checker walks the tree once, computes the type of every expression and reports type errors. It changes nothing in the tree: what it computes goes into `checker.Info`, which the interpreter reads.

## The order

```mermaid
flowchart TD
    start["checker.Check"] --> sigs["declare every function's signature<br/>in the package scope"]
    sigs --> bodies["check every body"]
    bodies --> mainSig["main, if present, must be func()"]
    mainSig --> out{"any errors?"}
    out -- "yes" --> list["errs.List"]
    out -- "no" --> info["Info"]
```

Signatures come first, so functions can call each other in any order, recursion included.

## Scopes

Every `{}` is a scope, linked to the one around it. A name is looked up from the innermost scope outwards; an inner one may shadow an outer one, but the same name twice in one scope is an error.

```mermaid
flowchart BT
    block["a block inside the body<br/>if, for, { }"] --> body["the function body"]
    body --> params["the parameters"]
    params --> pkg["package scope<br/>top-level functions"]
    pkg --> universe["universe<br/>builtins, EOF"]
```

Which scope a name was found in decides whether it can be assigned: a variable can; a top-level function (package scope) or a builtin or `EOF` (universe) can't.

A `for` gets a scope of its own around its body, holding what its init declares. A function literal's scope is linked to where the literal is written, which is what makes closures see the variables around them.

## Every store goes through expectType

A value is stored by `var`, `=`, `s[i] =`, an argument and `return`. All of them check the value the same way:

```mermaid
flowchart TD
    store["expectType(value, want)"] --> isBad{"either type invalid?"}
    isBad -- "yes" --> silent["accept silently:<br/>the error was already reported"]
    isBad -- "no" --> same{"identical?"}
    same -- "yes" --> ok["ok"]
    same -- "no" --> ints{"both int or rune?"}
    ints -- "yes" --> conv["ok, and record the conversion<br/>in Info.Convert"]
    ints -- "no" --> err["error: cannot use value of type T as U value"]
```

An expression with an error gets the type `types.Invalid`, and every check accepts it without a word. So one mistake gives one error, not one more for every use of its result.

## What Info holds

| Field | What | Used by the interpreter for |
|---|---|---|
| `Types` | every expression's own type | the operator to apply: `+` on ints or on strings |
| `Convert` | the implicit int ↔ rune conversions | converting a value right after computing it |
| `Vars` | the type of each `var` | its zero value |
| `Funcs` | every top-level function's signature | calls from Go: argument conversion, FuncMap |

Back: [Parser](03-parser.md) · Next: [Interpreter](05-interpreter.md)
