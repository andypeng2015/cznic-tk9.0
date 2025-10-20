package main

import (
	"fmt"
	"strconv"
	"strings"

	. "modernc.org/tk9.0"
)

const APPNAME = "Modal"

type MyApp struct {
	percent      float64
	label        *TLabelWidget
	entry        *TEntryWidget
	buttonFrame  *TFrameWidget
	configButton *TButtonWidget
	quitButton   *TButtonWidget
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
	me.label = TLabel(Txt("This is modal.go; see also modeless.go"),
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
	data := ConfigDialogData{Percent: me.percent}
	dlg := NewConfigDialog(&data)
	dlg.ShowModal()
	if data.Ok {
		me.percent = data.Percent
		me.entry.Configure(Textvariable(fmt.Sprintf("%.0f%%",
			me.percent)))
	}
}

func (me *MyApp) onQuit() { Destroy(App) }

type ConfigDialogData struct {
	Ok      bool
	Percent float64
}

type ConfigDialog struct {
	data           *ConfigDialogData
	win            *ToplevelWidget
	percentLabel   *TLabelWidget
	percentSpinbox *TSpinboxWidget
	buttonFrame    *TFrameWidget
	okButton       *TButtonWidget
	cancelButton   *TButtonWidget
}

func NewConfigDialog(data *ConfigDialogData) *ConfigDialog {
	dlg := &ConfigDialog{data: data}
	dlg.win = App.Toplevel()
	dlg.win.WmTitle("Modal — Config")
	// WmAttributes(dlg.win, Type("dialog")) // TODO
	WmProtocol(dlg.win.Window, WM_DELETE_WINDOW, dlg.onCancel)
	dlg.percentLabel = dlg.win.TLabel(Txt("Percent"))
	dlg.percentSpinbox = dlg.win.TSpinbox(Format("%.0f%%"),
		Increment(1), From(0), To(100),
		Textvariable(fmt.Sprintf("%.0f%%", data.Percent)))
	dlg.buttonFrame = dlg.win.TFrame()
	dlg.okButton = dlg.buttonFrame.TButton(Txt("OK"),
		Command(dlg.onOk))
	dlg.cancelButton = dlg.buttonFrame.TButton(Txt("Cancel"),
		Command(dlg.onCancel))
	opts := Opts{Padx(3), Pady(3)}
	Grid(dlg.percentLabel, Row(0), Column(0), Sticky(W), opts)
	Grid(dlg.percentSpinbox, Row(0), Column(1), Sticky(WE), opts)
	Grid(dlg.buttonFrame, Row(1), Column(0), Columnspan(2), opts)
	Grid(dlg.okButton, Row(0), Column(0), Sticky(E), opts)
	Grid(dlg.cancelButton, Row(0), Column(1), Sticky(E), opts)
	GridColumnConfigure(dlg.win, 1, Weight(1))
	return dlg
}

func (me *ConfigDialog) onOk() {
	text := strings.TrimSuffix(me.percentSpinbox.Textvariable(), "%")
	if percent, err := strconv.ParseFloat(text, 64); err == nil {
		me.data.Percent = percent
		me.data.Ok = true
	}
	Destroy(me.win)
}

func (me *ConfigDialog) onCancel() { Destroy(me.win) }

func (me *ConfigDialog) ShowModal() {
	me.win.Raise(App)
	Focus(me.win)
	Focus(me.percentSpinbox)
	GrabSet(me.win)
	me.win.Center().Wait()
}
