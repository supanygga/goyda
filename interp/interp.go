// Package interp walks a checked AST and executes it. It trusts the checker:
// a failing type assertion or a missing type here is an interpreter bug, not a user error.
package interp

import (
	"fmt"
	"io"

	"github.com/supanygga/goyda/ast"
	"github.com/supanygga/goyda/checker"
	"github.com/supanygga/goyda/errs"
	"github.com/supanygga/goyda/types"
)

type Interp struct {
	info    *checker.Info
	out     io.Writer
	input   Input
	globals *Env
}

// New prepares a checked program: output goes to out, readln, eof and getchar read from input.
// Nothing runs yet: Call runs a function.
func New(prog *ast.Program, info *checker.Info, out io.Writer, input Input) *Interp {
	in := &Interp{info: info, out: out, input: input}
	in.globals = NewEnv(in.builtins())
	for _, f := range prog.Funcs {
		in.globals.Define(f.Name, newFunction(f.Name, f.Sig, f.Body, in.globals))
	}
	return in
}

// Call runs a top-level function with our values (int64, []rune, …) and returns its result, nil if none.
// The caller guarantees the name exists and the arguments fit. A runtime error is returned as *errs.Error;
// one raised by the call itself (missing return) has line 0: there is no call in the source.
//
// Inside this package a runtime error is a panic (see fail): it has to leave any number of nested
// calls at once. This is the only place that recovers it. Any other panic is an interpreter bug and goes on.
func (in *Interp) Call(name string, args []any) (result any, err error) {
	fn, ok := in.globals.Get(name)
	if !ok {
		panic("interpreter bug: no function " + name)
	}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*errs.Error)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	return in.call(fn, args, 0), nil
}

// fail raises a runtime error; Call recovers it.
func fail(line int, format string, args ...any) {
	panic(errs.New(line, format, args...))
}

// typeOf is the static type of the value eval returns for e: an implicit conversion counts.
func (in *Interp) typeOf(e ast.Expr) types.Type {
	if t, ok := in.info.Convert[e]; ok {
		return t
	}
	t, ok := in.info.Types[e]
	if !ok {
		panic(fmt.Sprintf("checker bug: no type for %T at line %d", e, e.Lineno()))
	}
	return t
}

func (in *Interp) call(fn any, args []any, line int) any {
	switch f := fn.(type) {
	case *Builtin:
		return f.Fn(args, line)
	case *Function:
		env := NewEnv(f.Env)
		for i, name := range f.Params {
			env.Define(name, args[i])
		}
		c := in.execBlock(f.Body, env)
		if c.kind == ctrlReturn {
			return c.value
		}
		if f.HasResult {
			fail(line, "runtime error: missing return at end of %s", f.Name)
		}
		return nil
	case nil:
		fail(line, "runtime error: call of nil function")
	}
	panic(fmt.Sprintf("interpreter bug: call of %T", fn))
}
