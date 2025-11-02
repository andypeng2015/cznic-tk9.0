// How to execute a function on the main GUI thread? See also #95
package main

import . "modernc.org/tk9.0"
import _ "modernc.org/tk9.0/themes/azure"
import "time"

func main() {
	ActivateTheme("azure light")
	style := Opts{Ipadx("1m"), Ipady("1m"), Padx("1m"), Pady("2m")}
	label := Label(Background("#eeeeee"))

	go func() {
		for t := range time.NewTicker(time.Second).C {
			PostEvent(func() {
				label.Configure(Txt(t.Format(time.DateTime)))
			}, false)
		}
	}()

	Grid(TLabel(Wraplength("100m"), Txt("The label below is updated by a goroutine running concurrently with "+
		"the main GUI thread. That means the GUI remains responsive to other UI events, like clicking the 'Exit' button"+
		" or editing the 'Entry' text.")), Columnspan(2))
	Grid(label, Sticky("w"), Columnspan(2), style)
	Grid(TLabel(Txt("Entry:")), Sticky(E), style)
	Grid(TEntry(), Row(2), Column(1), Sticky(W))
	Grid(TExit(), Columnspan(2), style)
	App.SetResizable(false, false)
	App.Wait()
}
