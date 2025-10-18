// Adapted from https://www.tutorialspoint.com/combobox-widget-in-python-tkinter
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	. "modernc.org/tk9.0"
	_ "modernc.org/tk9.0/themes/azure"
)

const (
	eventCodeTKCBS = "<<ComboboxSelected>>"
	NBSP           = '\u00A0'
)

func main() {

	list := []string{
		"Item first",
		"Item second",
		"Item third",
		"Item fourth",
		"Item fifth",
	}
	prepForCombo := func(l []string) Opt {
		prep := make([]string, len(l), len(l))
		for i, e := range l {
			prep[i] = strings.Replace(e, " ", string(NBSP), -1)
		}
		return Values(
			strings.Join(prep, " "),
		)
	}

	dropDown := TCombobox(prepForCombo(list))
	res := func() {
		sel := dropDown.Current(nil)
		i, err := strconv.Atoi(sel)
		if err != nil {
			fmt.Printf(
				"An error ‘%s’ occurred while converting the response from a combo box ‘%q’ to an integer.",
				err,
				sel,
			)
			os.Exit(1)
		}
		fmt.Printf("Selected element is ‘%s’\n", list[i])
		Destroy(App)
	}
	Bind(
		dropDown,
		eventCodeTKCBS,
		Command(res),
	)

	elPadding := Opts{
		Padx("1m"),
		Pady("1m"),
		Ipadx("1m"),
		Ipady("1m"),
	}
	Grid(
		dropDown,
		Row(0),
		Column(0),
		Sticky(NEWS),
		elPadding,
	)
	Grid(
		TExit(),
		Row(1),
		Column(0),
		elPadding,
	)

	ActivateTheme("azure light")
	App.WmTitle("TCombobox Example")
	App.Wait()
}
