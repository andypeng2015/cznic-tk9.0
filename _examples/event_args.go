package main

import "fmt"

import . "modernc.org/tk9.0"
import _ "modernc.org/tk9.0/themes/azure"

func main() {
	WmGeometry(App, "800x600")
	ActivateTheme("azure light")
	Grid(Label(Txt("Try out interacting with the scroll bars.\nWatch the terminal output.")), Sticky(WE))
	Grid(Scrollbar(Orient("horizontal"), Command(func(e *Event) { fmt.Printf("%s %v\n", e.W, e.Args) })), Sticky("ew"))
	Grid(TScrollbar(Orient("horizontal"), Command(func(e *Event) { fmt.Printf("%s %v\n", e.W, e.Args) })), Sticky("ew"))
	Grid(TExit(Txt("Exit")), Pady("3m"), Row(3))
	GridRowConfigure(App, 1, Weight(1))
	GridRowConfigure(App, 2, Weight(1))
	GridColumnConfigure(App, 0, Weight(1))
	App.Wait()
}
