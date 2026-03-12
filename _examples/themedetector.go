// Themereader demo

package main

import (
	"time"

	. "modernc.org/tk9.0"
	"modernc.org/tk9.0/extensions/themedetector"
	_ "modernc.org/tk9.0/themes/azure"
)

func main() {
	InitializeExtension("themedetector")
	preference, err := themedetector.GetPreference(2 * time.Second)
	if err != nil {
		panic(err)
	}
	information := ""
	switch preference {
	case themedetector.UnknownTheme:
		information = "Unknown Theme"
		ActivateTheme("azure light")
	case themedetector.LightTheme:
		information = "Light Theme"
		ActivateTheme("azure light")
	case themedetector.DarkTheme:
		information = "Dark Theme"
		ActivateTheme("azure dark")
	case themedetector.NoPreferredTheme:
		information = "No Preferred Theme"
		ActivateTheme("azure light")
	}
	style := Opts{Padx("1m"), Pady("2m"), Ipadx("1m"), Ipady("1m")}
	Pack(
		TLabel(Txt(information)),
		TExit(),
		style,
	)
	App.Wait()
}
