# Parser

Recursive descent for declarations and statements, one function per kind; Pratt for expressions. The grammar is LL(1): every decision is made on the current token alone.

## Statements and recovery

```mermaid
flowchart TD
    block["parseBlock"] --> cur{"current token"}
    cur -- "'}'" --> done["end of block"]
    cur -- "';'" --> empty["empty statement: skip"] --> cur
    cur -- "EOF" --> eofErr["error: expected '}'"]
    cur -- "anything else" --> stmt["parseStatement<br/>begin: remember the error count"]
    stmt --> kind{"first token"}
    kind -- "'{'" --> nested["parseBlock"]
    kind -- "if, for" --> compound["parseIf, parseFor<br/>end at their '}'"]
    kind -- "anything else" --> simple["parseSimpleStmt<br/>var, :=, =, a call, return, break, continue"]
    simple --> after{"after it"}
    after -- "';'" --> consume["consume it"]
    after -- "'}'" --> keep["leave it to the block"]
    after -- "anything else" --> skipStmt["error, then skip up to the next ';'<br/>or the block's '}'"]
    nested --> cur
    compound --> cur
    consume --> cur
    keep --> cur
    skipStmt --> cur
```

- **One error per statement.** `begin` remembers how many errors there were; `error` reports only if the statement has none yet. A missing `(` would otherwise bring a missing `)` and a bad expression with it.
- **Skipping pairs braces**, so a `;` inside a function literal doesn't end the broken statement around it.
- **A missing `{`** is reported, and the tokens up to the next `{` are skipped, unless a `;` or `}` comes first: then the block is taken as empty.
- **At the top level** only `func` is allowed; anything else is reported once and skipped up to the next top-level `func`.
- **The `;` after a `}`**, inserted by the lexer after `if {…}` at a newline, is an empty statement.

## Expressions: Pratt

```mermaid
flowchart TD
    expr["parseExpr(prec)"] --> prefix["parsePrefix<br/>literal, name, ( … ), -x, !x, func literal,<br/>[]T{…}, []T(n), string(n)"]
    prefix --> check{"the next token binds<br/>more strongly than prec?"}
    check -- "no" --> ret["return the expression"]
    check -- "yes" --> infix["parseInfix<br/>call, index, slice, or a binary operator:<br/>its right side is parseExpr(its own precedence)"]
    infix --> check
```

Precedence, from loosest to tightest:

| Level | Operators |
|---|---|
| or | `\|\|` |
| and | `&&` |
| compare | `== != < <= > >=` |
| sum | `+ -` |
| product | `* / %` |
| unary | `-x !x` |
| call | `f(…)` `x[i]` `x[i:j]` |

The right side of a binary operator is parsed at the operator's own level, so operators of one level group to the left: `a - b - c` is `(a - b) - c`.

## What comes out

`ast.Program` holds the top-level functions only. The tree is what was written: `else if` becomes an `else` block holding one `if`, and a syntax error leaves an `ast.BadExpr` in place. A program with syntax errors goes no further than the parser, so no other package ever sees a `BadExpr`.

Back: [Lexer](02-lexer.md) · Next: [Checker](04-checker.md)
