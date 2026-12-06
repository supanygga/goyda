# The goyda language

goyda is a small statically typed language that looks like Go. A program is a set of functions; types are checked before anything runs, so a program with a type error never starts.

This page is the reference: every rule, with short examples. Whole programs by topic are in [examples/](../examples). How it differs from Go, for readers who know Go: [Differences from Go](differences-from-go.md).

- [Source text](#source-text)
- [Types](#types)
- [Programs and names](#programs-and-names)
- [Expressions](#expressions)
- [Statements](#statements)
- [Builtins](#builtins)
- [Errors](#errors)
- [Grammar](#grammar)

## Source text

Source is UTF-8. A comment starts with `//` and runs to the end of the line; there are no block comments.

### Semicolons

Statements end with `;`, but it is almost never written: a newline ends a statement when the last token on the line can end one:

- a name or a literal, `true`, `false`;
- `)`, `]`, `}`;
- `break`, `continue`, `return`.

After any other token a newline is just a space. So a statement goes on to the next line when its line ends with an operator, a comma or an opening bracket:

```go
total := price +
    tax
greet(
    "Ann",
)
```

The other side of the rule: `{` must stay on the line of its `func`, `if`, `for` or `else`, and `else` on the line of the `}` before it.

`;` is written only between statements on one line: `x := 1; y := 2`. It can be left out before a closing `}`: `if ok { return 1 }`. Writing it anyway is never an error.

A trailing comma is allowed in parameter lists, calls and slice literals.

### Names

A name is a letter or `_`, then letters, digits and `_`. Letters are any Unicode letters; digits are `0`–`9`. Names are case-sensitive.

Keywords, which can't be names:

```
func  var  if  else  for  return  break  continue  true  false
```

The type names `int`, `bool`, `string`, `rune` and the builtins are not keywords: they are predeclared names (see [Programs and names](#programs-and-names)).

### Literals

| Literal | Type | Examples |
|---|---|---|
| integer | `int` | `0`, `42`, `1000000`; decimal only. A negative number is `-` applied to a literal. |
| string | `string` | `"hello"`, `"café"`, `""` |
| character | `rune` | `'a'`, `'é'`, `'日'`, `'\n'`: exactly one character |
| boolean | `bool` | `true`, `false` |

Escapes in strings: `\n`, `\\`, `\"`. In characters: `\n`, `\\`, `\'`. There are no others.

A literal has exactly one type: `1` is an `int`, never a `rune`. An integer literal must fit in an `int`: at most 9223372036854775807.

Slice literals, function literals and constructors are expressions; see [Expressions](#expressions).

## Types

| Type | Values | Zero value |
|---|---|---|
| `int` | 64-bit signed integers; overflow wraps around | `0` |
| `rune` | one character, a 32-bit code point | `0` |
| `bool` | `true`, `false` | `false` |
| `string` | a sequence of runes | `""` |
| `[]T` | a sequence of values of type `T`, any `T` | empty |
| `func(P1, P2, …) R` | a function; `R` is left out for none | none: calling it is a runtime error |

There are no other types: no floats, maps, structs, pointers or fixed-size arrays, and no way to declare a type.

### Identical types

Two types are identical if they are written the same: `[]int` and `[]int`, `func(int) bool` and `func(int) bool`. Parameter names don't matter, only their types. `func(rune)` and `func(int)` are different types.

Wherever a value is used, its type must be identical to the one expected. The one exception is `int` and `rune`, which convert into each other (see [int and rune](#int-and-rune)).

### Values, not references

Strings and slices are values. Assigning one, passing it to a function or returning it gives the receiver its own copy:

```go
s := "cat"
t := s
t[0] = 'b'       // t is "bat", s is still "cat"
```

The copy costs nothing: nothing is ever changed in place underneath, so copies share memory until one of them is changed.

### Strings

A string is a sequence of runes, not bytes. `len(s)` counts characters and `s[i]` is the `i`-th character:

```go
s := "日本語"
len(s)           // 3
s[0]             // '日', a rune
```

Strings can be changed: `s[i] = r` replaces a character in the variable `s`. A string grows with `+`.

## Programs and names

A program is a list of function declarations. There are no global variables, constants, types or imports at the top level.

```go
func double(n int) int {
    return n * 2
}

func main() {
    println(double(21))
}
```

Running a program calls `main`, which must take no parameters and return nothing. A program loaded to have its functions called from Go needs no `main`.

Top-level functions see each other wherever they are declared, so functions can call each other in any order, recursion included. Two top-level functions can't have the same name.

### Variables

```go
var count int            // the zero value: 0
var name string = "Ann"
total := price * 3       // the type is the value's own: int
```

A variable declared with `var` has the type written; with `:=`, the type of its value. The value is computed before the new name exists, so `x := x + 1` in an inner block uses the outer `x`.

Unused variables and parameters are allowed.

### Scopes

Every `{}` is a scope: a block, a function body, the body of `if`, `else` and `for`. A name is visible from its declaration to the end of its block, in nested blocks too.

- A name can't be declared twice in the same block: a second `x := …` in one block is an error.
- A nested block may declare a name again; it shadows the outer one until the block ends.
- A function's parameters are a scope of their own around its body, so the body may shadow a parameter.
- The variables declared in a `for` init belong to the loop: visible in its condition, post statement and body.

### Predeclared names

Outside every program is the scope of predeclared names: the type names `int`, `bool`, `string`, `rune`; the [builtins](#builtins); and `EOF`, a `rune` equal to -1, what `getchar` returns at the end of input.

They can be shadowed by a declaration, but not assigned: `EOF = 0` is an error. Neither can a top-level function be assigned to.

## Expressions

### Operators

From the loosest to the tightest:

| Level | Operators |
|---|---|
| 1 | `\|\|` |
| 2 | `&&` |
| 3 | `==` `!=` `<` `<=` `>` `>=` |
| 4 | `+` `-` |
| 5 | `*` `/` `%` |
| 6 | unary `-` `!` |
| 7 | calls `f(x)`, indexing `x[i]`, slicing `x[i:j]` |

Operators of one level group to the left: `a - b - c` is `(a - b) - c`. Parentheses group as usual.

Both operands of a binary operator must have identical types, after runes are promoted to `int` (see below). Which operators work on which type:

| Type | Operators |
|---|---|
| `int` | `+ - * / %`, all six comparisons, unary `-` |
| `string` | `+` (joins), all six comparisons |
| `bool` | `&&`, `\|\|`, `!`, `==`, `!=` |
| `[]T`, functions | none: not even `==` |

- `/` truncates toward zero, and `%` takes the sign of the left operand: `-7 / 2` is `-3`, `-7 % 2` is `-1`. Dividing by zero, with `/` or `%`, is a runtime error.
- `int` arithmetic wraps around on overflow.
- Strings compare character by character, by code point: `"ab" < "abc"`, `"cafe" < "café"`.
- `&&` and `||` evaluate the right operand only if it matters: in `false && f()`, `f` is not called.

### int and rune

A rune is a number, like a `char` in C:

- **In an expression**, a `rune` operand is promoted to `int` first. So `s[i] - 'a'` is an `int`, `s[i] == 'a'` compares numbers, and a `rune` can be used as an index.
- **Stored**, an `int` becomes a `rune` wherever a `rune` is expected: in `var r rune = …`, `r = …`, `s[i] = …`, as an argument or as a returned value. It keeps the low 32 bits; nothing checks that the number is a valid character.
- `:=` takes the value's own type: `c := s[0]` is a `rune`, `n := s[0] + 1` is an `int`.

Function types don't convert: a `func(rune)` is not a `func(int)`.

### Indexing and slicing

Strings and slices are indexed the same way:

| Expression | Result |
|---|---|
| `x[i]` | the element at `i`: a `rune` for a string, a `T` for a `[]T` |
| `x[i:j]` | the elements from `i` up to, not including, `j`: same type as `x` |
| `x[:j]`, `x[i:]`, `x[:]` | a missing low bound is 0, a missing high bound is `len(x)` |

An index must be an `int` or a `rune`. Outside `0 ≤ i < len(x)` it's a runtime error; a slice outside `0 ≤ i ≤ j ≤ len(x)` is a runtime error too. Bounds are never clipped.

`x[i] = v` replaces an element (see [Assignment](#assignment)); nothing grows a string or a slice in place.

### Slice literals

```go
[]int{1, 2, 3}
[]string{}                       // empty
[][]int{[]int{1, 2}, []int{3}}   // inner literals spell out their type
[]int{xs..., 0, ys...}           // xs and ys spread their elements here
```

`xs...` spreads the elements of `xs`, which must have exactly the literal's type. It can appear anywhere in a literal, any number of times; this is how slices are joined and grown:

```go
xs = []int{xs..., x}             // append x
```

`...` is allowed only in slice literals.

### Constructors

A slice type or `string`, called like a function, builds a value of that type:

| Form | `[]T` | `string` |
|---|---|---|
| `T(n)` | `n` zero values: `[]int(3)` is `[0 0 0]` | `n` runes `'\0'`, invisible in output |
| `T(n, x)` | `n` copies of `x`: `[]int(3, 7)` is `[7 7 7]` | `n` copies of the rune `x`: `string(3, '-')` is `"---"` |

`n` is an `int`; a negative `n` is a runtime error. One character as a string is `string(1, r)`.

`string(…)` is always a constructor, even where a variable named `string` is in scope.

### Functions and calls

```go
func(a int, b int) int { return a + b }
```

A function literal is a value of a function type. It can use the variables around it, and it sees them, not copies: if it changes one, the change is visible outside, and the other way round.

```go
count := 0
inc := func() { count = count + 1 }
inc()
inc()            // count is 2
```

A call `f(a, b)` evaluates `f`, then the arguments from left to right, then runs the function. The number of arguments and their types must match the parameters. A call of a function without a result has no value: it can only be a statement.

A function with a result must end with `return`; falling off its end is a runtime error.

### Order of evaluation

Operands, arguments and slice literal elements are evaluated from left to right.

## Statements

### Expression statements

Only a call can stand alone as a statement: `f(x)` is fine, `x + 1` is an error.

### Assignment

```go
x = 5
s[0] = 'C'
grid[i][j] = 0
```

The left side is a variable, or an index chain starting at one. A part of a value that isn't in a variable can't be assigned: `f()[0] = 1` and `s[1:3] = "ab"` are errors.

In `x[i][j] = v` the indexes are evaluated first, left to right, then the value. Only the variable `x` changes: since strings and slices are values, any other variable holding the old value keeps it.

There is one name on each side: no `a, b = b, a`, no `+=`, no `++`.

### Blocks

`{ … }` groups statements and opens a scope.

### if

```go
if n < 0 {
    sign = -1
} else if n == 0 {
    sign = 0
} else {
    sign = 1
}
```

The condition must be a `bool`. The braces are required.

### for

```go
for { … }                            // forever, until break or return
for n > 0 { … }                      // while the condition holds
for i := 0; i < 10; i = i + 1 { … }  // init; condition; post
```

In the three-part form each part can be left out: `for ; i < n; { … }`. A missing condition is `true`.

- The init statement is a `:=`, a `var`, an assignment or a call.
- The post statement is an assignment or a call: it can't declare anything.
- Each iteration has its own copy of the variables the init declares, made before the post statement runs. So a function literal created in one iteration keeps that iteration's value:

```go
fs := []func() int{}
for i := 0; i < 3; i = i + 1 {
    fs = []func() int{fs..., func() int { return i }}
}
// fs[0](), fs[1](), fs[2]() return 0, 1, 2
```

`break` leaves the innermost `for`; `continue` goes on to its post statement and the next check of the condition. Both are allowed only inside a `for`, and not across a function literal.

### return

`return` ends the function. In a function with a result it must have a value of the result's type: `return x`. In one without, it must have none.

## Builtins

### Output

| Builtin | Does |
|---|---|
| `print(a, b, …)` | writes its arguments, with nothing between them |
| `println(a, b, …)` | the same, then a newline |
| `printf(format, a, …)` | writes its arguments formatted by `format` |
| `sprint`, `sprintln`, `sprintf` | the same, but return the text as a `string` instead of writing it |
| `putchar(r)` | writes one character |

They take any number of arguments of any type; `printf` and `sprintf` need a `string` format first.

How a value prints:

| Type | Prints as |
|---|---|
| `int` | the number: `42` |
| `rune` | the number too, like C: `'a'` prints `97`. Use `%c` or `putchar` for the character. |
| `bool` | `true`, `false` |
| `string` | its text, without quotes |
| `[]T` | the elements in brackets, separated by spaces: `[1 2 3]`, `[[1 2] [3]]` |
| function | an address; an unset function `0x0` |

The format works like C's `printf`: `%d`, `%s`, `%c`, `%x`, `%X`, `%o`, `%%`, with width, precision and flags (`%5d`, `%-10s`, `%05d`, `%.3s`); also `%v`, `%t` and `%q`. A format that doesn't fit its arguments isn't caught: the output shows what went wrong, as Go's `fmt` does.

`sprintf` is how a number becomes a string: `sprintf("%d", n)`.

### Strings and slices

| Builtin | Result |
|---|---|
| `len(x)` | `int`: the characters in a string, the elements of a slice |

### Input

The program reads its standard input.

| Builtin | Result |
|---|---|
| `readln()` | `string`: the next line, without its newline (`\n` or `\r\n`). Reading past the end is a runtime error. |
| `eof()` | `bool`: there is nothing more to read. In a terminal, it waits for the next line to know. |
| `getchar()` | `rune`: the next character; `\r\n` reads as `'\n'`. At the end, `EOF` (-1). |
| `atoi(s)` | `int`: the number in `s`, such as `"42"` or `"-7"`. Spaces or anything else that isn't a number, or a number out of range, is a runtime error. |

Reading a file line by line:

```go
for !eof() {
    line := readln()
    …
}
```

Character by character:

```go
for c := getchar(); c != EOF; c = getchar() {
    …
}
```

### Characters

Like C's `ctype.h`, but for any Unicode character:

| Builtin | Result |
|---|---|
| `isdigit(r)`, `isalpha(r)`, `isspace(r)`, `isupper(r)`, `islower(r)` | `bool` |
| `toupper(r)`, `tolower(r)` | `rune` |

`isalpha('é')` is `true`, `toupper('ж')` is `'Ж'`.

### Stopping

`fail(msg)` stops the program with the error `msg`, a `string`. Called from Go, the function's caller gets it as an error.

## Errors

### Compile errors

Before a program runs, it's checked: first its syntax, then its types. A program with syntax errors isn't type-checked, since its types would only add noise. Every error found is reported at once, each with its line, up to 10:

```
Error at line 3: cannot use value of type string as int value in variable declaration
Error at line 4: undefined: m
```

A program with any compile error doesn't run at all.

### Runtime errors

A runtime error stops the program at once, at the line where it happened. Output written before it stays. These are runtime errors:

- dividing by zero with `/` or `%`;
- an index or a slice bound out of range;
- a negative length in a constructor;
- calling a function variable that was never set;
- a function with a result falling off its end without `return`;
- `readln` past the end of input;
- `atoi` of something that isn't a number, or is out of range;
- `fail(msg)`.

There is no way to catch a runtime error inside the program.

## Grammar

The syntax in EBNF, as in the Go spec: `|` alternatives, `[ ]` optional, `{ }` repeated zero or more times, `"…"` a token as written. `";"` means a semicolon either written or inserted at a newline (see [Semicolons](#semicolons)).

```ebnf
Program        = { FuncDecl | ";" } .
FuncDecl       = "func" identifier Signature Block .
Signature      = "(" [ Param { "," Param } [ "," ] ] ")" [ Type ] .
Param          = identifier Type .

Type           = TypeName | SliceType | FuncType .
TypeName       = "int" | "bool" | "string" | "rune" .
SliceType      = "[" "]" Type .
FuncType       = "func" "(" [ Type { "," Type } [ "," ] ] ")" [ Type ] .

Block          = "{" { Statement } "}" .
Statement      = Block | IfStmt | ForStmt | SimpleStmt ";" | ";" .
SimpleStmt     = VarDecl | ShortVarDecl | Assignment | ExprStmt | ReturnStmt | "break" | "continue" .
VarDecl        = "var" identifier Type [ "=" Expression ] .
ShortVarDecl   = identifier ":=" Expression .
Assignment     = identifier { "[" Expression "]" } "=" Expression .
ExprStmt       = Expression .
ReturnStmt     = "return" [ Expression ] .
IfStmt         = "if" Expression Block [ "else" ( IfStmt | Block ) ] .
ForStmt        = "for" [ Expression | ForClause ] Block .
ForClause      = [ InitStmt ] ";" [ Expression ] ";" [ PostStmt ] .
InitStmt       = VarDecl | ShortVarDecl | Assignment | ExprStmt .
PostStmt       = Assignment | ExprStmt .

Expression     = UnaryExpr | Expression binary_op Expression .
UnaryExpr      = PrimaryExpr | unary_op UnaryExpr .
PrimaryExpr    = Operand | PrimaryExpr Arguments | PrimaryExpr Index | PrimaryExpr Slice .
Operand        = int_lit | string_lit | char_lit | "true" | "false" | identifier
               | SliceLit | Construct | FuncLit | "(" Expression ")" .
Arguments      = "(" [ Expression { "," Expression } [ "," ] ] ")" .
Index          = "[" Expression "]" .
Slice          = "[" [ Expression ] ":" [ Expression ] "]" .
SliceLit       = SliceType "{" [ Element { "," Element } [ "," ] ] "}" .
Element        = Expression [ "..." ] .
Construct      = ( "string" | SliceType ) Arguments .
FuncLit        = "func" Signature Block .

binary_op      = "||" | "&&" | rel_op | add_op | mul_op .
rel_op         = "==" | "!=" | "<" | "<=" | ">" | ">=" .
add_op         = "+" | "-" .
mul_op         = "*" | "/" | "%" .
unary_op       = "-" | "!" .

identifier     = letter { letter | digit } .
int_lit        = digit { digit } .
string_lit     = `"` { char | `\n` | `\\` | `\"` } `"` .
char_lit       = "'" ( char | `\n` | `\\` | `\'` ) "'" .
letter         = any Unicode letter | "_" .
digit          = "0" … "9" .
char           = any character except a newline, the quote and `\` .
```

Rules the grammar doesn't show:

- The `";"` after a `SimpleStmt` can be left out before the `}` that closes its block.
- Binary operators bind by the precedence levels in [Operators](#operators).
- An `ExprStmt` must be a call.
- `TypeName` is written as a name; any other name in a type is an error.
