// How to get entry field value during validation? See also #101
package main

import (
	"fmt"
	. "modernc.org/tk9.0"
	_ "modernc.org/tk9.0/themes/azure"
	"strconv"
)

func main() {
	ActivateTheme("azure light")
	style := Opts{Ipadx("1m"), Ipady("1m"), Padx("1m"), Pady("2m")}
	label := TLabel(Wraplength("100m"),
		Txt("The entry widget above accepts only odd numbers. This is validated in the 'focus out' event handler"))
	var entry *TEntryWidget
	var acceptedValue string
	entry = TEntry(Width(20), Textvariable(""), Validate("focusout"), Validatecommand(func(e *Event) {
		e.Result = "0" // False: Reject
		proposedValue := entry.Textvariable()

		defer func() {
			if e.Result == "0" {
				entry.Configure(Textvariable(acceptedValue))
				Focus(entry)
			}
		}()

		n, err := strconv.ParseInt(proposedValue, 10, 64)
		if err != nil {
			label.Configure(Txt(fmt.Sprintf("parsing %q: %v", proposedValue, err)))
			return
		}

		if n&1 == 0 {
			label.Configure(Txt(fmt.Sprintf("Not an odd number: %v.", n)))
			return
		}

		label.Configure(Txt(fmt.Sprintf("Accepting odd number: %v.", n)))
		acceptedValue = proposedValue
		e.Result = "1" // True: accepted
	}))
	Grid(TLabel(Txt("Input Number:")), Sticky("e"), style)
	Grid(entry, Row(0), Column(1), Sticky("w"), style)
	Grid(label, Columnspan(2), Sticky("ew"), style)
	Grid(TExit(), Columnspan(2), style)
	Focus(entry)
	App.SetResizable(false, false)
	App.Wait()
}
