package tui

import (
	"fmt"
	"time"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
)

const viewSplash = "splash"

type SplashView struct {
	app  *App
	text *tview.TextView
}

func newSplashView(app *App) *SplashView {
	s := &SplashView{app: app}

	s.text = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetScrollable(true).
		SetWrap(false)
	s.text.SetBackgroundColor(skinBodyBg())
	s.text.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		app.dismiss()
		return nil
	})

	app.pages.AddPage(viewSplash, s.text, true, false)
	return s
}

func (s *SplashView) show() {
	s.text.SetText(splashContent())
	s.app.pages.Reset(viewSplash)
	s.app.tv.SetFocus(s.text)
	s.app.layout.ResizeItem(s.app.header, 0, 0)
	s.app.layout.ResizeItem(s.app.breadcrumbs, 0, 0)

	go func() {
		time.Sleep(2 * time.Second)
		s.app.tv.QueueUpdateDraw(s.app.dismiss)
	}()
}

func splashContent() string {
	w := skin.App.Body.FgColor.tag()         // frame/text
	logo := skin.App.Body.LogoColor.tag()    // banner
	dim := skin.App.Frame.Menu.FgColor.tag() // hint text
	hi := skin.App.Frame.Title.HighlightColor.tag()
	return fmt.Sprintf(`


[%[1]s::]  ____________________________________
 /                                    \
 |   [%[2]s::b]  ___ _        _                  [-:-:-][%[1]s::]  |
 |   [%[2]s::b] / __| |_ __ _| |_ _  _ ___       [-:-:-][%[1]s::]  |
 |   [%[2]s::b] \__ \  _/ _  |  _| || (_-<       [-:-:-][%[1]s::]  |
 |   [%[2]s::b] |___/\__\__,_|\__|\_,_/__/       [-:-:-][%[1]s::]  |
 |   [%[2]s::b]        _ __  __ _  __ _| |_ ___  [-:-:-][%[1]s::]  |
 |   [%[2]s::b]       | '  \/ _  |/ _  |  _/ -_) [-:-:-][%[1]s::]  |
 |   [%[2]s::b]       |_|_|_\__,_|\__,_|\__\___| [-:-:-][%[1]s::]  |
 |                                       |
 |   [%[3]s::]Press any key to continue...     [-:-:-][%[1]s::]   |
 \____________________________________/
[-:-:-][%[1]s::]

        [%[4]s::b]^__^[-:-:-]
                [%[4]s::b](oo)[-:-:-][%[1]s::]\_______[-:-:-]
[%[1]s::]                   (__)\       )\/\[-:-:-]
[%[1]s::]                       ||----w |[-:-:-]
[%[1]s::]                       ||     ||[-:-:-]
`, w, logo, dim, hi)
}
