package main

import (
	"fmt"
	"strconv"
	"strings"

	. "modernc.org/tk9.0"
)

const APPNAME = "Modeless"

type MyApp struct {
	percent      float64
	label        *TLabelWidget
	entry        *TEntryWidget
	buttonFrame  *TFrameWidget
	configButton *TButtonWidget
	quitButton   *TButtonWidget
	configDialog *ConfigDialog
}

func main() {
	NewApp().Run()
}

func NewApp() *MyApp {
	app := &MyApp{percent: 50}
	StyleThemeUse("clam")
	WmWithdraw(App)
	App.WmTitle(APPNAME)
	WmProtocol(App, WM_DELETE_WINDOW, app.onQuit)
	app.makeWidgets()
	app.makeLayout()
	app.makeBindings()
	return app
}

func (me *MyApp) makeWidgets() {
	me.label = TLabel(Txt("This is modeless.go; see also modal.go"),
		Relief(GROOVE), Background(LightYellow))
	me.entry = TEntry(Textvariable(fmt.Sprintf("%.0f%%", me.percent)))
	me.buttonFrame = TFrame()
	me.configButton = me.buttonFrame.TButton(Txt("Config…"), Command(me.onConfig))
	me.quitButton = me.buttonFrame.TButton(Txt("Quit"), Command(me.onQuit))
}

func (me *MyApp) makeLayout() {
	opts := Opts{Padx(3), Pady(3)}
	Grid(me.label, Row(0), Column(0), Sticky(WE), opts)
	Grid(me.entry, Row(1), Column(0), Sticky(WE), opts)
	Grid(me.buttonFrame, Row(2), Column(0), Columnspan(2), Sticky(WE), opts)
	GridColumnConfigure(App, 0, Weight(1))
	Grid(me.configButton, Row(0), Column(0), Sticky(W), opts)
	Grid(me.quitButton, Row(0), Column(1), Sticky(E), opts)
	GridColumnConfigure(me.buttonFrame, 1, Weight(1))
}

func (me *MyApp) makeBindings() {
	Bind(App, "<Escape>", Command(me.onQuit))
}

func (me *MyApp) Run() {
	App.Center()
	WmDeiconify(App)
	App.Wait()
}

func (me *MyApp) onConfig() {
	if me.configDialog == nil {
		me.configDialog = NewConfigDialog(me.entry, &me.percent)
	}
	me.configDialog.Show()
}

func (me *MyApp) onQuit() { Destroy(App) }

type ConfigDialog struct {
	notFirstUse    bool
	percent        *float64
	entry          *TEntryWidget
	win            *ToplevelWidget
	percentLabel   *TLabelWidget
	percentSpinbox *TSpinboxWidget
	closeButton    *TButtonWidget
}

func NewConfigDialog(entry *TEntryWidget,
	percent *float64) *ConfigDialog {
	dlg := &ConfigDialog{entry: entry, percent: percent}
	dlg.win = App.Toplevel()
	dlg.win.WmTitle("Modeless — Config")
	// WmAttributes(dlg.win, Type("dialog")) // TODO
	WmProtocol(dlg.win.Window, WM_DELETE_WINDOW, dlg.onHide)
	dlg.percentLabel = dlg.win.TLabel(Txt("Percent"))
	dlg.percentSpinbox = dlg.win.TSpinbox(Format("%.0f%%"),
		Increment(1), From(0), To(100),
		Textvariable(fmt.Sprintf("%.0f%%", *percent)),
		Command(dlg.onPercentChange))
	dlg.closeButton = dlg.win.TButton(Txt("Close"), Command(dlg.onHide))
	Grid(dlg.percentLabel, Row(0), Column(0), Sticky(W))
	Grid(dlg.percentSpinbox, Row(0), Column(1), Sticky(WE))
	Grid(dlg.closeButton, Row(1), Column(0), Columnspan(2))
	return dlg
}

func (me *ConfigDialog) onPercentChange() {
	text := strings.TrimSuffix(me.percentSpinbox.Textvariable(), "%")
	if percent, err := strconv.ParseFloat(text, 64); err == nil {
		*me.percent = percent
		me.entry.Configure(Textvariable(fmt.Sprintf("%.0f%%", percent)))
	}
}

func (me *ConfigDialog) onHide() {
	WmWithdraw(me.win.Window)
	GrabRelease(me.win)
}

func (me *ConfigDialog) Show() {
	WmDeiconify(me.win.Window)
	me.win.Raise(App)
	if me.notFirstUse {
		me.notFirstUse = true
		me.win.Center()
	}
	Focus(me.win)
	Focus(me.percentSpinbox)
}
