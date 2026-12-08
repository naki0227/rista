package interp

import "github.com/naki0227/rista/internal/ast"

// The compiler's side of appending in place (ADR 0022, append.go).
//
// `s = s + x + y` on a String compiles to
//
//	opAppendLoad s, x, opAppendPiece, y, opAppendPiece, opAppendStore s
//
// at the positions of opLoad s, the two opConcat and opStore s of the
// same statement compiled as +, so that a failure is reported where + would
// report it, and the debugger shows the variable unchanged until the
// statement ends.
//
// A variable that some statement of its function appends to is an owner.
// Wherever an owner is read and its value may be kept (assigned, passed,
// returned, put into an array, map, set or heap, or used as an operand of
// + or slice, which may give back the String itself), opLoadShare reads it
// instead of opLoad, so that the variable no longer owns its String and
// the next append copies it. Only operations that read the String and keep
// nothing of it read an owner with opLoad (read): len, s[i], comparisons,
// print, write, ord, chars, toInt, toFloat and the separator of join. A
// position missing from that list only makes appends slower, never wrong.

// appendInPlace is false only in tests that compare the in-place append
// with +.
var appendInPlace = true

// appends returns the + nodes of an assignment that appends to a String
// variable, in source order, or nil.
func (c *compiler) appends(s *ast.Assign) []*ast.Binary {
	if !appendInPlace || c.info.Types[s.Value] != ast.String {
		return nil
	}
	return ast.AppendPieces(s)
}

// appendTo compiles an assignment that appends; sums are its + nodes.
func (c *compiler) appendTo(s *ast.Assign, sums []*ast.Binary) {
	if !c.owners[s.Name] {
		// scanOwners missed the statement: loads of the variable would
		// not take its ownership away, and the append would change a
		// String that another variable holds.
		panic("interp: append to " + s.Name + " that findOwners did not find")
	}
	slot := c.slot(s.Name)
	c.emit(opAppendLoad, slot, sums[0].X.ExprPos())
	for _, sum := range sums {
		c.expr(sum.Y)
		c.emit(opAppendPiece, 0, sum.Pos)
	}
	c.emit(opAppendStore, slot, s.Pos)
}

// findOwners sets the owners of a function, or of the top level, before
// its statements are compiled. A function sees only its own variables and
// the checker allows no shadowing, but variables of sibling blocks may
// have the same name and different types: owners are names, and load
// shares only a String of such a name. A String of another block that
// does not append is shared needlessly, which costs nothing (its i is 0).
func (c *compiler) findOwners(stmts []ast.Stmt) {
	c.owners = nil
	c.scanOwners(stmts)
}

func (c *compiler) scanOwners(stmts []ast.Stmt) {
	for _, s := range stmts {
		switch s := s.(type) {
		case *ast.Assign:
			if c.appends(s) != nil {
				if c.owners == nil {
					c.owners = map[string]bool{}
				}
				c.owners[s.Name] = true
			}
		case *ast.Block:
			c.scanOwners(s.Stmts)
		case *ast.If:
			c.scanOwners(s.Then.Stmts)
			if s.Else != nil {
				c.scanOwners([]ast.Stmt{s.Else})
			}
		case *ast.For:
			c.scanOwners(s.Body.Stmts)
		}
	}
}

// load compiles reading the variable of an identifier whose value may be
// kept.
func (c *compiler) load(e *ast.Ident) {
	op := opLoad
	// Only a String: an Int, Float or Bool of the same name in another
	// block keeps its value in i, which opLoadShare sets to 0.
	if c.owners[e.Name] && c.info.Types[e] == ast.String {
		op = opLoadShare
	}
	c.emit(op, c.slot(e.Name), e.Pos)
}

// read compiles e where its value is read and nothing of it is kept, so
// that a variable keeps owning its String.
func (c *compiler) read(e ast.Expr) {
	if id, ok := e.(*ast.Ident); ok {
		c.emit(opLoad, c.slot(id.Name), id.Pos)
		return
	}
	c.expr(e)
}

// reads are the predeclared functions whose arguments are only read.
// join reads only its separator, its second argument.
func reads(name string, arg int) bool {
	switch name {
	case "len", "ord", "chars", "write", "toInt", "toFloat":
		return true
	case "join":
		return arg == 1
	}
	return false
}
