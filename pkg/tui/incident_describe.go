package tui

import (
	"fmt"
	"strings"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/statusmate/statusmatectl/pkg/api"
)

type IncidentDescribeView struct {
	app              *App
	text             *tview.TextView
	updatesTable     *tview.Table
	flex             *tview.Flex
	updateDescribe   *UpdateDescribeView
	displayedUpdates []api.Update[string]
}

func newIncidentDescribeView(app *App) *IncidentDescribeView {
	d := &IncidentDescribeView{app: app}

	d.text = tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(false)

	d.text.SetBackgroundColor(skinBodyBg())
	d.text.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyEscape:
			app.popPage()
			return nil
		case tcell.KeyTab, tcell.KeyBacktab:
			if len(d.displayedUpdates) > 0 {
				app.tv.SetFocus(d.updatesTable)
			}
			return nil
		}
		return ev
	})

	d.updatesTable = tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetSelectedStyle(skinSelectedStyle())
	d.updatesTable.SetBackgroundColor(skinBodyBg())
	d.updatesTable.SetBorder(true)
	d.updatesTable.SetTitle(" Updates ")
	d.updatesTable.SetTitleAlign(tview.AlignLeft)
	d.updatesTable.SetInputCapture(d.onUpdatesKey)

	d.flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(d.text, 0, 1, false).
		AddItem(d.updatesTable, 0, 1, true)
	d.flex.SetBorder(true)
	d.flex.SetTitle(" Incident Describe ")
	d.flex.SetTitleAlign(tview.AlignCenter)
	d.flex.SetBackgroundColor(skinBodyBg())

	d.updateDescribe = newUpdateDescribeView(app)

	app.pages.AddPage(viewIncDescribe, d.flex, true, false)
	return d
}

func (d *IncidentDescribeView) onUpdatesKey(ev *tcell.EventKey) *tcell.EventKey {
	switch ev.Key() {
	case tcell.KeyEscape:
		d.app.popPage()
		return nil
	case tcell.KeyEnter:
		if u := d.selectedUpdate(); u != nil {
			d.updateDescribe.show(u)
		}
		return nil
	case tcell.KeyTab, tcell.KeyBacktab:
		d.app.tv.SetFocus(d.text)
		return nil
	}
	return ev
}

func (d *IncidentDescribeView) selectedUpdate() *api.Update[string] {
	row, _ := d.updatesTable.GetSelection()
	if row <= 0 || row-1 >= len(d.displayedUpdates) {
		return nil
	}
	return &d.displayedUpdates[row-1]
}

func (d *IncidentDescribeView) show(inc *api.Incident) {
	d.text.SetText("[#808080::]Loading...[-::]")
	d.updatesTable.Clear()
	d.displayedUpdates = nil
	d.app.pushPage(viewIncDescribe)
	d.app.tv.SetFocus(d.updatesTable)

	uuid := ""
	if inc.UUID != nil {
		uuid = *inc.UUID
	}
	incID := 0
	if inc.ID != nil {
		incID = *inc.ID
	}
	statusPageID := 0
	if d.app.statusPage != nil {
		statusPageID = d.app.statusPage.ID
	}

	go func() {
		var fresh *api.Incident
		if uuid != "" {
			if f, err := d.app.client.GetIncidentByUUID(uuid); err == nil {
				fresh = f
			}
		}
		if fresh == nil {
			fresh = inc
		}

		var updates []api.Update[string]
		if incID != 0 {
			if res, err := d.app.client.GetPaginatedUpdates(
				api.NewAllPaginatedRequest(api.PaginatedRequestFilter{"incident": incID}),
			); err == nil {
				updates = res.Results
			}
		}

		var compMap map[int]api.Component
		if statusPageID != 0 {
			if m, err := d.app.client.ComponentMap(statusPageID); err == nil {
				compMap = m
			}
		}

		d.app.tv.QueueUpdateDraw(func() {
			d.render(fresh, updates, compMap)
		})
	}()
}

func (d *IncidentDescribeView) render(inc *api.Incident, updates []api.Update[string], compMap map[int]api.Component) {
	const keyWidth = 16
	var sb strings.Builder

	field := func(key, val string) {
		fmt.Fprintf(&sb, "[yellow::b]%-*s[-::-]  [white::]%s[-::]\n", keyWidth, key+":", val)
	}
	fieldColor := func(key, val, color string) {
		fmt.Fprintf(&sb, "[yellow::b]%-*s[-::-]  [%s::]%s[-::]\n", keyWidth, key+":", color, val)
	}
	boolVal := func(b bool) (string, string) {
		if b {
			return "true", "green"
		}
		return "false", "#808080"
	}

	field("Title", tview.Escape(inc.Title))
	fieldColor("Status", formatIncidentStatus(inc.Status), colorTag(incidentStatusColor(inc.Status)))
	if inc.UUID != nil {
		field("UUID", tview.Escape(*inc.UUID))
	}
	if inc.CreatedAt != nil {
		field("Created_at", inc.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	if !inc.StartAt.IsZero() {
		field("Start_at", inc.StartAt.Format("2006-01-02 15:04:05"))
	}
	if inc.EndAt != nil {
		field("End_at", inc.EndAt.Format("2006-01-02 15:04:05"))
	}
	if inc.Description != "" {
		field("Description", tview.Escape(inc.Description))
	}
	if inc.PrivateNote != "" {
		field("Private_note", tview.Escape(inc.PrivateNote))
	}
	v, c := boolVal(inc.Notify)
	fieldColor("Notify", v, c)
	v, c = boolVal(inc.ShowOnTop)
	fieldColor("Show_on_top", v, c)
	v, c = boolVal(inc.AffectUptime)
	fieldColor("Affect_uptime", v, c)

	d.text.SetText(sb.String())
	d.text.ScrollToBeginning()

	d.renderUpdates(updates)

	// With no updates the table is empty and useless; keep focus on the
	// scrollable metadata so the user can still read and Esc out.
	if len(updates) == 0 {
		d.app.tv.SetFocus(d.text)
	} else {
		d.app.tv.SetFocus(d.updatesTable)
	}
}

func (d *IncidentDescribeView) renderUpdates(updates []api.Update[string]) {
	d.displayedUpdates = updates
	d.updatesTable.Clear()

	for i, h := range []string{"STATUS", "TIME", "DESCRIPTION"} {
		cell := tview.NewTableCell(h).
			SetTextColor(skinHeaderColor()).
			SetAttributes(tcell.AttrBold).
			SetSelectable(false)
		if i == 2 {
			cell.SetExpansion(1)
		}
		d.updatesTable.SetCell(0, i, cell)
	}

	for i, u := range updates {
		row := i + 1
		status := api.IncidentStatusType(u.Status)
		d.updatesTable.SetCell(row, 0,
			tview.NewTableCell(formatIncidentStatus(status)).
				SetTextColor(incidentStatusColor(status)))
		d.updatesTable.SetCell(row, 1,
			tview.NewTableCell(u.At.Format("2006-01-02 15:04")).
				SetTextColor(skinBodyFg()))
		d.updatesTable.SetCell(row, 2,
			tview.NewTableCell(tview.Escape(u.Description)).
				SetTextColor(skinBodyFg()).
				SetExpansion(1))
	}

	if len(updates) > 0 {
		d.updatesTable.Select(1, 0)
	}
}
