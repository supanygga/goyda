package interp

import "github.com/supanygga/goyda/ast"

// Function is a function value: a top-level func or a function literal.
type Function struct {
	Name      string // "main", or "func literal"
	Params    []string
	HasResult bool // falling off the end of such a function is a runtime error
	Body      *ast.BlockStmt
	Env       *Env // where it was created: the closure
}

func newFunction(name string, sig *ast.Signature, body *ast.BlockStmt, env *Env) *Function {
	params := make([]string, len(sig.Params))
	for i, p := range sig.Params {
		params[i] = p.Name
	}
	return &Function{Name: name, Params: params, HasResult: sig.Result != nil, Body: body, Env: env}
}

// Builtin is a function implemented in Go, such as println.
type Builtin struct {
	Name string
	Fn   func(args []any, line int) any // line is the call's, for errors; nil result when there's none
}
