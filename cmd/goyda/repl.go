package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/supanygga/goyda/ast"
	"github.com/supanygga/goyda/checker"
	"github.com/supanygga/goyda/errs"
	"github.com/supanygga/goyda/interp"
	"github.com/supanygga/goyda/lexer"
	"github.com/supanygga/goyda/parser"
	"github.com/supanygga/goyda/token"
	"github.com/supanygga/goyda/types"
)

const banner = "goyda REPL. Finish with Ctrl+Z, Enter (Ctrl+D on Linux/macOS)."

// The replay function and the variable holding an echoed value. `$` can't appear in a name,
// so no input can clash with them.
const (
	replFunc  = "$repl"
	valueName = "$value"
)

// repl works by replay. It keeps the statements of every input that succeeded; for a new input it builds
// one program from all of them, each input in a block nested in the one before, so later inputs see earlier
// variables and may shadow them. Then it checks and runs that program from the start, showing only the output
// not shown before. The language is deterministic, and what the program read comes back from the tape, so a
// replay prints exactly what the session printed. An input that fails is dropped, as if it was never typed.
//
// A function declaration becomes a variable holding a function: `func f(…) R {…}` is `var f func(…) R;
// f = func(…) R {…}`. So declaring f again shadows the old f, and earlier inputs keep calling the old one.
type repl struct {
	history [][]ast.Stmt // the statements of every input that succeeded
	shown   int          // bytes of program output shown so far: a replay skips them
	stdin   interp.Input // the REPL's lines and the program's input alike: `readln()` takes the next line typed
	tape    *tape
	out     *output
	stderr  io.Writer
}

func runREPL(stdin io.Reader, stdout, stderr io.Writer) {
	in := interp.NewInput(stdin)
	r := &repl{stdin: in, tape: &tape{real: in}, out: &output{w: stdout}, stderr: stderr}
	fmt.Fprintln(stdout, banner)
	for {
		src, ok := r.read()
		if !ok {
			break
		}
		if strings.TrimSpace(src) != "" {
			r.eval(src)
		}
	}
	fmt.Fprintln(stdout) // the last prompt is still on the screen
}

// read reads one input: lines until brackets, parentheses and braces balance. ok is false at the end of input.
func (r *repl) read() (src string, ok bool) {
	prompt := ">>> "
	var lines []string
	for {
		r.endLine()
		io.WriteString(r.out.w, prompt)
		line, ok := r.stdin.ReadLine()
		if !ok {
			return strings.Join(lines, "\n"), len(lines) > 0
		}
		lines = append(lines, line)
		src = strings.Join(lines, "\n")
		if depth(src) <= 0 {
			return src, true
		}
		prompt = "... "
	}
}

// depth counts the brackets left open in src. Strings and comments don't count: it goes by tokens.
func depth(src string) int {
	lx := lexer.New(src, &errs.Collector{}) // errors are reported when the input is parsed
	d := 0
	for t := lx.Next(); t.Type != token.EOF; t = lx.Next() {
		switch t.Type {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			d++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			d--
		}
	}
	return d
}

// eval runs one input. A single expression with a value is echoed; anything else runs as statements.
func (r *repl) eval(src string) {
	stmts, err := parseInput(src)
	if err != nil {
		r.report(err, src)
		return
	}
	if hasReturn(stmts) {
		r.report(errs.New(0, "return outside a function"), src)
		return
	}
	if len(stmts) == 1 {
		if e, ok := stmts[0].(*ast.ExprStmt); ok && r.echo(e.X, src) {
			return
		}
	}
	prog := r.program(stmts, nil)
	info, err := checker.Check(prog)
	if err == nil {
		_, err = r.execute(prog, info)
	}
	if err != nil {
		r.report(err, src)
		return
	}
	r.history = append(r.history, stmts)
}

// echo evaluates x and prints its value. It returns false if x has no value (a call such as println(…)):
// then the input runs as an ordinary statement.
//
// The value is kept as `$value := x;` — in the history too, so a call with side effects is replayed — and the
// replay function returns it; that needs x's type for the function's result, so x is checked first.
func (r *repl) echo(x ast.Expr, src string) bool {
	keep := []ast.Stmt{&ast.DefineStmt{Pos: ast.Pos{Line: x.Lineno()}, Name: valueName, Value: x}}
	info, err := checker.Check(r.program(keep, nil))
	if err != nil {
		if _, isCall := x.(*ast.CallExpr); isCall {
			return false // most likely a call with no value; if not, the statement reports the error
		}
		r.report(err, src)
		return true
	}
	t := info.Types[x]

	prog := r.program(append(keep, &ast.ReturnStmt{Value: &ast.Ident{Name: valueName}}), typeExpr(t))
	info, err = checker.Check(prog)
	var v any
	if err == nil {
		v, err = r.execute(prog, info)
	}
	if err != nil {
		r.report(err, src)
		return true
	}
	r.endLine()
	fmt.Fprintln(r.out.w, show(v, t))
	r.history = append(r.history, keep)
	return true
}

// program builds the replay: one function whose body runs every stored input, each in a block nested in the
// one before, and cur innermost. result is the function's result type, nil for none.
func (r *repl) program(cur []ast.Stmt, result ast.TypeExpr) *ast.Program {
	body := &ast.BlockStmt{Stmts: cur}
	for i := len(r.history) - 1; i >= 0; i-- {
		body = &ast.BlockStmt{Stmts: append(slices.Clone(r.history[i]), body)}
	}
	sig := &ast.Signature{Result: result}
	return &ast.Program{Funcs: []*ast.FuncDecl{{Name: replFunc, Sig: sig, Body: body}}}
}

// execute runs a checked replay. Output already shown is skipped, input already read comes from the tape.
// If the run succeeds, all of its output counts as shown and what it read goes on the tape. If it fails, the
// output of the failed input was shown and the lines it read were consumed, but neither comes again: dropped.
func (r *repl) execute(prog *ast.Program, info *checker.Info) (any, error) {
	r.out.skip, r.out.written = r.shown, 0
	r.tape.rewind()
	v, err := interp.New(prog, info, r.out, r.tape).Call(replFunc, nil)
	if err == nil {
		r.shown = r.out.written
		r.tape.commit()
	}
	return v, err
}

// tape is the program's input in the REPL. A replay must get what the session read, not read the stream again:
// every result of readln / eof / getchar in an input that succeeded is recorded, and a replay is served from the
// record, in order (the replay makes the same calls: the language is deterministic). Only past the end of the
// record does reading go to the real input.
type tape struct {
	real  interp.Input
	saved []read // the record of the inputs that succeeded
	pos   int    // the next one to give back in this replay
	fresh []read // read from the real input in this replay; recorded if it succeeds
}

// read is one result: of ReadLine (line, ok), ReadRune (r, ok) or EOF (ok).
type read struct {
	line string
	r    rune
	ok   bool
}

func (t *tape) rewind() { t.pos, t.fresh = 0, nil }
func (t *tape) commit() { t.saved, t.fresh = append(t.saved, t.fresh...), nil }

// next gives back the next recorded result, or reads a new one with readReal.
func (t *tape) next(readReal func() read) read {
	if t.pos < len(t.saved) {
		t.pos++
		return t.saved[t.pos-1]
	}
	x := readReal()
	t.fresh = append(t.fresh, x)
	return x
}

func (t *tape) ReadLine() (string, bool) {
	x := t.next(func() read { s, ok := t.real.ReadLine(); return read{line: s, ok: ok} })
	return x.line, x.ok
}

func (t *tape) ReadRune() (rune, bool) {
	x := t.next(func() read { c, ok := t.real.ReadRune(); return read{r: c, ok: ok} })
	return x.r, x.ok
}

func (t *tape) EOF() bool {
	return t.next(func() read { return read{ok: t.real.EOF()} }).ok
}

// report prints the errors of one input to stderr. Lines count within the input; a one-line input needs none.
func (r *repl) report(err error, src string) {
	var list errs.List
	var one *errs.Error
	switch {
	case errors.As(err, &list):
	case errors.As(err, &one):
		list = errs.List{one}
	default:
		list = errs.List{{Msg: err.Error()}}
	}
	r.endLine()
	oneLine := !strings.Contains(src, "\n")
	for _, e := range list {
		if oneLine {
			e = &errs.Error{Msg: e.Msg}
		}
		fmt.Fprintln(r.stderr, e)
	}
}

// endLine starts a new line if the program's output stopped in the middle of one,
// so a prompt or a message doesn't stick to it.
func (r *repl) endLine() {
	if r.out.midLine {
		fmt.Fprintln(r.out.w)
		r.out.midLine = false
	}
}

// parseInput parses one input into statements. Function declarations become variables holding functions;
// anything else is parsed as the statements of a function body.
func parseInput(src string) ([]ast.Stmt, error) {
	if declaresFuncs(src) {
		prog, err := parser.Parse(src)
		if err != nil {
			return nil, err
		}
		return funcsAsVars(prog.Funcs), nil
	}
	// On the same line as the input's first, so line numbers stay those of the input. The newline before
	// '}' ends the input's last statement, as at the end of any line.
	prog, err := parser.Parse("func main() { " + src + "\n}")
	if err != nil {
		return nil, err
	}
	if len(prog.Funcs) != 1 {
		return nil, errs.New(0, "unexpected '}'") // the input closed the wrapper early
	}
	return prog.Funcs[0].Body.Stmts, nil
}

// declaresFuncs: the input starts with `func NAME` — a declaration, not a function literal `func(`.
func declaresFuncs(src string) bool {
	lx := lexer.New(src, &errs.Collector{})
	return lx.Next().Type == token.FUNC && lx.Next().Type == token.IDENT
}

// funcsAsVars turns `func f(…) R {…}` into `var f func(…) R; f = func(…) R {…};`. All the vars come first,
// so functions declared in one input can call each other; the var before the assignment makes recursion work.
func funcsAsVars(funcs []*ast.FuncDecl) []ast.Stmt {
	var vars, assigns []ast.Stmt
	for _, f := range funcs {
		ft := &ast.FuncType{Pos: f.Pos, Result: f.Sig.Result}
		for _, p := range f.Sig.Params {
			ft.Params = append(ft.Params, p.Type)
		}
		vars = append(vars, &ast.VarStmt{Pos: f.Pos, Name: f.Name, Type: ft})
		assigns = append(assigns, &ast.AssignStmt{
			Pos:    f.Pos,
			Target: &ast.Ident{Pos: f.Pos, Name: f.Name},
			Value:  &ast.FuncLit{Pos: f.Pos, Sig: f.Sig, Body: f.Body},
		})
	}
	return append(vars, assigns...)
}

// hasReturn: a `return` outside any function literal. At the REPL's level it would cut every later replay short.
func hasReturn(stmts []ast.Stmt) bool {
	for _, s := range stmts {
		switch s := s.(type) {
		case *ast.ReturnStmt:
			return true
		case *ast.BlockStmt:
			if hasReturn(s.Stmts) {
				return true
			}
		case *ast.IfStmt:
			if hasReturn(s.Body.Stmts) || s.Else != nil && hasReturn(s.Else.Stmts) {
				return true
			}
		case *ast.ForStmt:
			if hasReturn(s.Body.Stmts) {
				return true
			}
		}
	}
	return false
}

// typeExpr writes a type back as source would: the replay function's result needs one.
func typeExpr(t types.Type) ast.TypeExpr {
	switch t := t.(type) {
	case types.Basic:
		return &ast.TypeName{Name: t.String()}
	case *types.Slice:
		return &ast.SliceType{Elem: typeExpr(t.Elem)}
	case *types.Func:
		ft := &ast.FuncType{}
		for _, p := range t.Params {
			ft.Params = append(ft.Params, typeExpr(p))
		}
		if t.Result != nil {
			ft.Result = typeExpr(t.Result)
		}
		return ft
	}
	panic("repl bug: no type expression for " + t.String())
}

// show formats an echoed value: like println, but strings are quoted, so "123" doesn't look like 123.
// A function shows its type, or nil.
func show(v any, t types.Type) string {
	switch t := t.(type) {
	case *types.Slice:
		xs := v.([]any)
		parts := make([]string, len(xs))
		for i, x := range xs {
			parts[i] = show(x, t.Elem)
		}
		return "[" + strings.Join(parts, " ") + "]"
	case *types.Func:
		if v == nil {
			return "nil"
		}
		return t.String()
	}
	if t == types.String {
		return strconv.Quote(string(v.([]rune)))
	}
	return fmt.Sprint(v) // int64, int32 (a rune prints as a number, as everywhere), bool
}

// output is stdout as a replay sees it: the first `skip` bytes were shown before and are dropped.
// It remembers whether what was shown last ended mid-line, so the next prompt starts on a line of its own.
type output struct {
	w       io.Writer
	skip    int  // bytes still to drop in this replay
	written int  // bytes this replay has written, dropped ones included
	midLine bool // the last byte shown wasn't a newline
}

func (o *output) Write(p []byte) (int, error) {
	n := len(p)
	o.written += n
	if o.skip >= n {
		o.skip -= n
		return n, nil
	}
	p = p[o.skip:]
	o.skip = 0
	o.midLine = p[len(p)-1] != '\n'
	if _, err := o.w.Write(p); err != nil {
		return 0, err
	}
	return n, nil
}
