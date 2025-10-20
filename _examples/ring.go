package main

import (
	_ "embed"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	. "modernc.org/tk9.0"
)

const APPNAME = "Ring"

//go:embed bell.svg
var ICON_SVG string

type MyApp struct {
	button  *TButtonWidget
	when    time.Time
	message string
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage() // doesn't return
	}
	when := getRingTime(os.Args[1])
	message := titleCase(strings.Join(os.Args[2:], " "))
	now := time.Now()
	if when.After(now) {
		time.Sleep(when.Sub(now))
	}
	NewApp(when, message).Run()
}

func usage() {
	fmt.Println("usage: ring <H[:M]|+M> [message]")
	os.Exit(1)
}

func getRingTime(arg string) time.Time {
	when := time.Now()
	rx := regexp.MustCompile(`(\d\d?)(?::(\d\d?))?|(\+\d\d?)`)
	if matches := rx.FindStringSubmatch(os.Args[1]); len(matches) == 4 {
		if matches[3] != "" {
			if mins, err := strconv.Atoi(matches[3][1:]); err != nil {
				usage()
			} else {
				when = when.Add(time.Minute * time.Duration(mins))
			}
		} else {
			if hours, err := strconv.Atoi(matches[1]); err != nil {
				usage()
			} else {
				when = time.Date(when.Year(), when.Month(), when.Day(),
					hours, 0, 0, 0, when.Location())
			}
			if matches[2] != "" {
				if mins, err := strconv.Atoi(matches[2]); err != nil {
					usage()
				} else {
					when = time.Date(when.Year(), when.Month(), when.Day(),
						when.Hour(), mins, 0, 0, when.Location())
				}
			}
		}
	}
	return when
}

func titleCase(line string) string {
	rx := regexp.MustCompile(`\b(\pL)`)
	return rx.ReplaceAllStringFunc(line, func(x string) string {
		return strings.ToUpper(x)
	})
}

func NewApp(when time.Time, message string) *MyApp {
	app := &MyApp{when: when, message: message}
	StyleThemeUse("clam")
	WmWithdraw(App)
	WmAttributes(App, Topmost(true))
	App.IconPhoto(NewPhoto(Data(ICON_SVG)))
	App.WmTitle(APPNAME)
	App.Configure(Background(LightYellow), Pady(0), Padx(0))
	WmProtocol(App, WM_DELETE_WINDOW, app.onQuit)
	for _, key := range []string{"<Escape>", "<q>", "<Return>"} {
		Bind(App, key, Command(app.onQuit))
	}
	StyleConfigure("TButton", Font(HELVETICA, 36, BOLD),
		Background(LightYellow), Foreground(Red))
	app.button = TButton(Txt(app.getMesage()), Command(app.onQuit),
		Justify(CENTER))
	app.update()
	Pack(app.button, Fill(FILL_BOTH), Expand(true),
		Ipadx(15), Ipady(15))
	return app
}

func (me *MyApp) Run() {
	App.SetResizable(false, false)
	App.Center()
	WmDeiconify(App)
	Focus(me.button)
	App.Wait()
}

func (me *MyApp) getMesage() string {
	now := time.Now()
	if me.message == "" {
		return now.Format("15:04")
	} else {
		return now.Format("15:04") + "\n" + me.message
	}
}

func (me *MyApp) update() {
	me.button.Configure(Txt(me.getMesage()))
	TclAfter(time.Second*5, me.update)
}

func (me *MyApp) onQuit() { Destroy(App) }
