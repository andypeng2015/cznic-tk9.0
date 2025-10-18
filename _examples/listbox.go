// Adapted from https://www.tutorialspoint.com/tcl-tk/tk_listbox_widget.htm
package main

import (
	"time"

	. "modernc.org/tk9.0"
	_ "modernc.org/tk9.0/themes/azure"
)

const (
	eventCodeTKLBS = "<<ListboxSelect>>"
)

func main() {

	label := TLabel(
		Txt("No choice selected"),
	)

	lbsOneVal := func(l *ListboxWidget) []string {
		selectedAll := l.Curselection()
		selectedFirst := selectedAll[0]
		return l.Get(selectedFirst)
	}
	myList := Listbox()
	myList.Insert(0, "Choice1", "Choice2", "Choice3")
	myListSelAction := func() {
		label.Configure(
			Txt(lbsOneVal(myList)),
		)
	}
	Bind(
		myList,
		eventCodeTKLBS,
		Command(myListSelAction),
	)

	btInsertAction := func() {
		currTimeDate := time.Now().Format(time.RFC3339Nano)
		myList.Insert(
			END,
			currTimeDate,
		)
	}
	btInsert := TButton(
		Txt("Insert"),
		Command(btInsertAction),
	)

	btDelAction := func() {
		myList.Delete(END)
	}
	btDel := TButton(
		Txt("Delete"),
		Command(btDelAction),
	)

	// btUp & btDown demonstrate how to simulate the synthetic
	// <<ListboxSelect>> event programmatically.
	btUpAction := func() {
		selected := myList.Curselection()
		if len(selected) == 0 {
			myList.SelectionSet(END)
		} else if selected[0] > 0 {
			// if the listbox were in "extended" mode,
			// and more than one element were selected,
			// this branch would not fire, and the selection
			// would grow upward in the list.
			if len(selected) == 1 {
				myList.SelectionClear("0", END)
			}
			myList.SelectionSet(selected[0] - 1)
			myList.See(selected[0] - 1) // ensure the selection stays visible
		}
		myListSelAction()
	}
	btUp := TButton(
		Txt("⬆️"),
		Command(btUpAction),
	)

	btDownAction := func() {
		selected := myList.Curselection()
		if len(selected) == 0 {
			myList.SelectionSet(0)
		} else if selected[0] < myList.Size()-1 {
			if len(selected) == 1 {
				myList.SelectionClear("0", END)
			}
			myList.SelectionSet(selected[0] + 1)
			myList.See(selected[0] + 1)
		}
		myListSelAction()
	}
	btDown := TButton(
		Txt("⬇️"),
		Command(btDownAction),
	)

	elPadding := Opts{
		Padx("1m"),
		Pady("2m"),
		Ipadx("1m"),
		Ipady("1m"),
	}
	Grid(myList,
		Row(0),
		Column(0),
		Columnspan(3),
		elPadding,
		Sticky(NEWS),
	)
	Grid(label,
		Row(1),
		Column(0),
		Columnspan(3),
		elPadding,
	)
	Grid(btInsert,
		Row(2),
		Column(0),
		Columnspan(2),
		elPadding,
	)
	Grid(btUp,
		Row(2),
		Column(2),
		Columnspan(1),
		elPadding,
	)
	Grid(btDel,
		Row(3),
		Column(0),
		Columnspan(2),
		elPadding,
	)
	Grid(btDown,
		Row(3),
		Column(2),
		Columnspan(1),
		elPadding,
	)
	Grid(TExit(),
		Row(4),
		Column(0),
		Columnspan(3),
		elPadding,
	)

	ActivateTheme("azure light")
	App.SetResizable(false, false)
	App.WmTitle("Listbox example")
	App.Wait()
}
