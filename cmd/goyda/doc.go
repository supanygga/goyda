// Command goyda runs a goyda program, starting at its main, or starts the REPL:
//
//	goyda file.gyd   runs the file
//	goyda            in a terminal: the REPL; with input from a pipe or a file: runs that input
//	goyda -          runs the program read from stdin, even in a terminal (finish it with Ctrl+Z, Enter)
//
// Exit code: 0 — ok; 1 — the program failed (compile or runtime errors, written to stderr);
// 2 — wrong arguments or the file can't be read.
package main
