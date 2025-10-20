package main

import (
	_ "embed"

	. "modernc.org/tk9.0"
)

//go:embed document-new.svg
var NEW_SVG string

//go:embed document-open.svg
var OPEN_SVG string

//go:embed document-save.svg
var SAVE_SVG string

const APPNAME = "Layouts"

type MyApp struct {
	toolbarFrame   *TFrameWidget
	newToolButton  *TButtonWidget
	openToolButton *TButtonWidget
	saveToolButton *TButtonWidget
	editFrame      *TFrameWidget
	editText       *TextWidget
	editVScrollbar *TScrollbarWidget
	statusFrame    *TFrameWidget
	statusLabel    *TLabelWidget
	statusModLabel *TLabelWidget
}

func main() {
	NewApp().Run()
}

func NewApp() *MyApp {
	app := &MyApp{}
	StyleThemeUse("clam")
	WmWithdraw(App)
	WmMinSize(App, 240, 320)
	App.WmTitle(APPNAME)
	WmProtocol(App, WM_DELETE_WINDOW, app.onQuit)
	app.makeWidgets()
	app.makeLayout()
	app.makeBindings()
	return app
}

func (me *MyApp) makeWidgets() {
	me.makeToolbar()
	me.makeCentralArea()
	me.makeStatusBar()
}

func (me *MyApp) makeToolbar() {
	me.toolbarFrame = TFrame(Relief(RAISED), Borderwidth(5))
	me.newToolButton = me.toolbarFrame.TButton(Image(NewPhoto(Data(NEW_SVG))))
	me.openToolButton = me.toolbarFrame.TButton(Image(NewPhoto(Data(OPEN_SVG))))
	me.saveToolButton = me.toolbarFrame.TButton(Image(NewPhoto(Data(SAVE_SVG))))
}

func (me *MyApp) makeCentralArea() {
	me.editFrame = TFrame()
	me.editText = me.editFrame.Text(Font(HELVETICA, 15),
		Wrap(WORD), Yscrollcommand(func(event *Event) {
			event.ScrollSet(me.editVScrollbar)
		}))
	me.editText.InsertML(MESSAGE)
	me.editVScrollbar = me.editFrame.TScrollbar(Command(
		func(event *Event) { event.Yview(me.editText) }))
}

func (me *MyApp) makeStatusBar() {
	me.statusFrame = TFrame(Relief(SUNKEN), Borderwidth(5))
	me.statusLabel = me.statusFrame.TLabel(Txt("Ready"))
	me.statusModLabel = me.statusFrame.TLabel(Txt("MOD"),
		Relief(GROOVE))
}

func (me *MyApp) makeLayout() {
	me.layoutToolbar()
	Grid(me.toolbarFrame, Row(0), Column(0), Sticky(WE))
	me.layoutCentralArea()
	Grid(me.editFrame, Row(1), Column(0), Sticky(NEWS))
	me.layoutStatusbar()
	Grid(me.statusFrame, Row(2), Column(0), Sticky(WE))
	GridColumnConfigure(App, 0, Weight(1))
	GridRowConfigure(App, 1, Weight(1))
	App.Configure(Padx(5), Pady(5))
}

func (me *MyApp) layoutToolbar() {
	opts := Opts{Sticky(W), Padx(2.5)}
	Grid(me.newToolButton, Row(0), Column(1), opts)
	Grid(me.openToolButton, Row(0), Column(2), opts)
	Grid(me.saveToolButton, Row(0), Column(3), opts)
}

func (me *MyApp) layoutCentralArea() {
	Grid(me.editText, Row(0), Column(0), Sticky(NEWS))
	Grid(me.editVScrollbar, Row(0), Column(1), Sticky(NS))
	GridRowConfigure(me.editFrame, 0, Weight(1))
	GridColumnConfigure(me.editFrame, 0, Weight(1))
}

func (me *MyApp) layoutStatusbar() {
	Grid(me.statusLabel, Row(0), Column(0), Sticky(WE))
	Grid(me.statusModLabel, Row(0), Column(2), Sticky(E))
	GridColumnConfigure(me.statusFrame, 0, Weight(1))
}

func (me *MyApp) makeBindings() {
	Bind(App, "<Escape>", Command(me.onQuit))
}

func (me *MyApp) Run() {
	WmGeometry(App, "480x320")
	App.Center()
	WmDeiconify(App)
	App.Wait()
}

func (me *MyApp) onQuit() { Destroy(App) }

const MESSAGE = `This example shows how to do nested layouts.
<br><br>The toolbar and status bar are laid out as one line grids inside a
frame.
<br><br>The central area is this Text widget and a vertical scrollbar, again
laid out as a one line grid.
<br><br>The toolbar frames and central area's frame are laid out as a grid
in the main window. So the overall grid has three grids nested inside it and
each of these nested grids has widgets nested inside.
<br><br>The key to using nested layouts is to create the nested widgets as
children of the widgets they are to be nested inside.
<br><br>Try resizing the window to see how the layout adapts.`
