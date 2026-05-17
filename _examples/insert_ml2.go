// Reproducer/test for https://gitlab.com/cznic/tk9.0/-/issues/112
package main

import (
	. "modernc.org/tk9.0"
	_ "modernc.org/tk9.0/themes/azure"
)

func main() {
	ActivateTheme("azure light")
	text := Text()

	text.TagConfigure("myredtag", Foreground("#ff0000"))
	text.TagConfigure("mygreentag", Foreground("#00ff00"))
	text.TagConfigure("mybluetag", Foreground("#0000ff"))
	text.InsertML("<myredtag>hello\tworld</myredtag><br>")                // \t is rendered as a single space
	text.InsertML("<mygreentag>hello<pre>\t</pre>world</mygreentag><br>") // \t is rendered correctly but the end tag of pre is also displayed
	text.InsertML("<mybluetag>hello <pre>\t</pre> world</mybluetag><br>") // even trying the work around from issue #68 is not working
	text.InsertML("<mybluetag>hello<pre> \t </pre>world</mybluetag><br>") // even trying the work around from issue #68 is not working

	text.Configure(State("disabled"))
	sty := Opts{Padx("2m"), Pady("2m"), Ipadx("1m"), Ipady("1m")}
	Grid(text, sty)
	Grid(TExit(), sty)
	App.SetResizable(false, false)
	App.Wait()
}
