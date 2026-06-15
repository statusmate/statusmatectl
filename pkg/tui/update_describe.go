package tui

import (
	"fmt"
	"strings"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/statusmate/statusmatectl/pkg/api"
)

type UpdateDescribeView struct {
	app  *App
	text *tview.TextView
	flex *tview.Flex
}

func newUpdateDescribeView(app *App) *UpdateDescribeView {
	d := &UpdateDescribeView{app: app}

	d.text = tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(false).
		SetWordWrap(true)

	d.text.SetBackgroundColor(skinBodyBg())
	d.text.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		if ev.Key() == tcell.KeyEscape {
			app.popPage()
			return nil
		}
		return ev
	})

	d.flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(d.text, 0, 1, true)
	d.flex.SetBorder(true)
	d.flex.SetTitle(" Update Describe ")
	d.flex.SetTitleAlign(tview.AlignCenter)
	d.flex.SetBackgroundColor(skinBodyBg())

	app.pages.AddPage(viewUpdateDescribe, d.flex, true, false)
	return d
}

func (d *UpdateDescribeView) show(u *api.Update[string]) {
	d.text.SetText("[#808080::]Loading...[-::]")
	d.app.pushPage(viewUpdateDescribe)
	d.app.tv.SetFocus(d.text)

	statusPageID := 0
	if d.app.statusPage != nil {
		statusPageID = d.app.statusPage.ID
	}

	go func() {
		var compMap map[int]api.Component
		if statusPageID != 0 {
			if m, err := d.app.client.ComponentMap(statusPageID); err == nil {
				compMap = m
			}
		}

		d.app.tv.QueueUpdateDraw(func() {
			d.render(u, compMap)
		})
	}()
}

func (d *UpdateDescribeView) render(u *api.Update[string], compMap map[int]api.Component) {
	const keyWidth = 16
	var sb strings.Builder

	field := func(key, val string) {
		fmt.Fprintf(&sb, "[yellow::b]%-*s[-::-]  [white::]%s[-::]\n", keyWidth, key+":", val)
	}
	fieldColor := func(key, val, color string) {
		fmt.Fprintf(&sb, "[yellow::b]%-*s[-::-]  [%s::]%s[-::]\n", keyWidth, key+":", color, val)
	}

	status := api.IncidentStatusType(u.Status)
	fieldColor("Status", formatIncidentStatus(status), colorTag(incidentStatusColor(status)))
	if !u.At.IsZero() {
		field("Time", u.At.Format("2006-01-02 15:04:05"))
	}
	if u.UUID != "" {
		field("UUID", tview.Escape(u.UUID))
	}
	notify, notifyColor := "false", "#808080"
	if u.Notify {
		notify, notifyColor = "true", "green"
	}
	fieldColor("Notify", notify, notifyColor)
	if u.Description != "" {
		sb.WriteString("\n")
		fmt.Fprintf(&sb, "[yellow::b]Description:[-::-]\n")
		fmt.Fprintf(&sb, "[white::]%s[-::]\n", tview.Escape(u.Description))
	}

	writeAffectedComponents(&sb, "Affected Components", u.Components, compMap)

	d.text.SetText(sb.String())
	d.text.ScrollToBeginning()
}
