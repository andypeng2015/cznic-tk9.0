// Demonstrates BindAppend: adding a handler to the "Entry" widget class
// without discarding Tk's default text-entry behavior.
//
// A plain Bind on the class tag would replace the default <KeyPress> binding
// and break typing. Because BindAppend uses Tcl/Tk "+" semantics, normal text
// insertion keeps working while our handler also runs and counts the keys
// typed.
package main

import (
	"fmt"

	. "modernc.org/tk9.0"
)

func main() {
	var keys int
	status := Label(Txt("Keys typed: 0"))
	entry := Entry(Width(40))

	// Append to the Entry *class* binding, so this runs in addition to the
	// default text-entry behavior instead of replacing it.
	BindAppend("Entry", "<KeyPress>", Command(func(e *Event) {
		keys++
		status.Configure(Txt(fmt.Sprintf("Keys typed: %d (last: %q)", keys, e.Keysym)))
	}))

	Grid(Label(Txt("Type here:")), Sticky("w"), Padx("1m"), Pady("2m"))
	Grid(entry, Padx("1m"))
	Grid(status, Sticky("w"), Padx("1m"), Pady("2m"))
	Grid(TExit(), Pady("2m"))
	Focus(entry)
	App.Wait()
}
