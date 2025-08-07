package main

import "fmt"
import . "modernc.org/tk9.0"
import _ "modernc.org/tk9.0/themes/azure"

var colors = []string{LawnGreen, Azure, Beige, Blue, Brown, Cyan, DarkSalmon, DeepPink, DeepSkyBlue}

// The Grid function configures the placement of a widget within the widget's parent.
func populate(parent *Window, inner bool) {
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			switch {
			case !inner && y == 1 && x == 1:
				// Create a new nested parent for the inner grid.
				fr := parent.TFrame()
				populate(fr.Window, true)
				// Put the inner grid into the outer one.
				Grid(fr, Row(y), Column(x), Sticky(NEWS))
			default:
				Grid(parent.Button(Txt(fmt.Sprintf("x=%v y=%v\ninner=%v", x, y, inner)),
					Background(colors[3*y+x])), Row(y), Column(x), Sticky(NEWS))
			}
		}
	}
	// When the parent size changes, resize only the middle row/column of the grid.
	GridRowConfigure(parent, 1, Weight(1))
	GridColumnConfigure(parent, 1, Weight(1))
}

func main() {
	ActivateTheme("azure light")
	populate(App, false)
	Grid(TLabel(Txt(`
Try to resize the app window. In this example only the middle
row/column is resized both in the outer and in the inner grid.
`), Justify(CENTER)), Columnspan(3))
	Grid(TExit(), Column(1))
	App.Wait()
}
