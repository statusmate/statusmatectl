package tui

import (
	"fmt"
	"strings"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
)

// SkinsView is a theme picker: a list of available skins on the left and a live
// preview of the highlighted skin on the right. The preview renders from an
// explicitly-resolved *Styles (never the global skin) so it reflects the
// highlighted theme without re-skinning the running app. Pressing Enter applies
// and persists the selected skin.
type SkinsView struct {
	app        *App
	flex       *tview.Flex
	list       *tview.Table
	preview    *tview.TextView
	skins      []string
	displayed  []string
	filterText string
}

func newSkinsView(app *App) *SkinsView {
	v := &SkinsView{app: app}

	v.list = tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false). // no header row: skin names start at row 0
		SetSelectedStyle(skinSelectedStyle())
	v.list.SetBorder(true)
	v.list.SetTitle(" Skins ")
	v.list.SetTitleAlign(tview.AlignCenter)
	v.list.SetBackgroundColor(skinBodyBg())
	v.list.SetInputCapture(v.onKey)
	v.list.SetSelectionChangedFunc(func(int, int) { v.renderPreview() })

	v.preview = tview.NewTextView()
	v.preview.SetDynamicColors(true)
	v.preview.SetBorder(true)
	v.preview.SetTitle(" Preview ")
	v.preview.SetTitleAlign(tview.AlignCenter)

	v.flex = tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(v.list, 32, 0, true).
		AddItem(v.preview, 0, 1, false)

	return v
}

func (v *SkinsView) root() tview.Primitive { return v.flex }

func (v *SkinsView) refresh() {
	v.skins = availableSkins()
	v.render()
}

func (v *SkinsView) filter(text string) {
	v.filterText = text
	v.render()
}

func (v *SkinsView) clearFilter() {
	v.filterText = ""
	v.render()
}

func (v *SkinsView) render() {
	lower := strings.ToLower(v.filterText)
	v.displayed = v.displayed[:0]
	for _, name := range v.skins {
		if lower == "" || strings.Contains(strings.ToLower(name), lower) {
			v.displayed = append(v.displayed, name)
		}
	}

	if lower != "" {
		v.list.SetTitle(fmt.Sprintf(" Skins [%d/%d] ", len(v.displayed), len(v.skins)))
	} else {
		v.list.SetTitle(fmt.Sprintf(" Skins [%d] ", len(v.skins)))
	}
	v.list.Clear()

	active := v.app.skinName
	for i, name := range v.displayed {
		label := name
		if name == active {
			label = "* " + name
		} else {
			label = "  " + name
		}
		color := skinBodyFg()
		if name == active {
			color = skinActiveColor()
		}
		v.list.SetCell(i, 0, tview.NewTableCell(label).
			SetTextColor(color).
			SetExpansion(1))
	}

	if len(v.displayed) > 0 {
		v.list.Select(0, 0) // fires SelectionChangedFunc → renderPreview
	} else {
		v.renderPreview()
	}
}

// selected returns the highlighted skin name, or "" if the list is empty.
func (v *SkinsView) selected() string {
	row, _ := v.list.GetSelection()
	if row < 0 || row >= len(v.displayed) {
		return ""
	}
	return v.displayed[row]
}

func (v *SkinsView) onKey(ev *tcell.EventKey) *tcell.EventKey {
	if ev.Key() == tcell.KeyEnter {
		if name := v.selected(); name != "" {
			v.app.applySkin(name)
		}
		return nil
	}
	return ev
}

// renderPreview draws a representative sample of the highlighted skin, reading
// colors off a freshly-resolved *Styles rather than the global skin.
func (v *SkinsView) renderPreview() {
	name := v.selected()
	if name == "" {
		v.preview.Clear()
		v.preview.SetBackgroundColor(skinBodyBg())
		return
	}
	s := resolveSkin(name)
	v.preview.SetBackgroundColor(s.App.Body.BgColor.Color())

	bodyFg := s.App.Body.FgColor.tag()
	bodyBg := s.App.Body.BgColor.tag()
	dim := s.App.Frame.Status.KillColor.tag()
	headerFg := s.App.Views.Table.Header.FgColor.tag()
	headerBg := s.App.Views.Table.Header.BgColor.tag()
	cursorFg := s.App.Views.Table.CursorFgColor.tag()
	cursorBg := s.App.Views.Table.CursorBgColor.tag()
	titleFg := s.App.Frame.Title.FgColor.tag()
	titleBg := s.App.Frame.Title.BgColor.tag()
	highlight := s.App.Frame.Title.HighlightColor.tag()
	logo := s.App.Body.LogoColor.tag()

	var b strings.Builder

	fmt.Fprintf(&b, " [%s::b]%s[-:-:-]\n\n", logo, name)

	// Title bar sample. Avoid literal square brackets — the preview enables
	// dynamic colors, which would parse "[3]" as a color tag.
	fmt.Fprintf(&b, "[%s:%s:b] Incidents (3) [-:-:-]\n\n", titleFg, titleBg)

	// Table header + rows (one selected).
	fmt.Fprintf(&b, "[%s:%s:b] %-13s %-18s %-8s [-:-:-]\n", headerFg, headerBg, "STATUS", "TITLE", "UPDATED")

	rows := []struct {
		status string
		color  Color
		title  string
		age    string
	}{
		{"Investigating", s.Status.Investigation, "API latency", "2m"},
		{"Monitoring", s.Status.Monitoring, "DB failover", "14m"},
		{"Resolved", s.Status.Resolved, "Cache warmup", "1h"},
	}
	for i, r := range rows {
		if i == 0 { // selected row
			fmt.Fprintf(&b, "[%s:%s:] %-13s %-18s %-8s [-:-:-]\n",
				cursorFg, cursorBg, r.status, r.title, r.age)
			continue
		}
		fmt.Fprintf(&b, "[%s:%s:] [%s::]%-13s[%s:%s:] %-18s [%s::]%-8s[-:-:-]\n",
			bodyFg, bodyBg, r.color.tag(), r.status, bodyFg, bodyBg, r.title, dim, r.age)
	}

	// Component impact swatches.
	fmt.Fprintf(&b, "\n [%s::b]Impact[-:-:-]   ", highlight)
	for _, sw := range []struct {
		label string
		c     Color
	}{
		{"operational", s.Impact.Operational},
		{"degraded", s.Impact.Degraded},
		{"partial", s.Impact.Partial},
		{"major", s.Impact.Major},
		{"maint", s.Impact.Maintenance},
	} {
		fmt.Fprintf(&b, "[%s::]●[%s::] %s  ", sw.c.tag(), bodyFg, sw.label)
	}
	b.WriteString("\n")

	// Accent / menu key sample.
	fmt.Fprintf(&b, "\n [%s::]menu[-:-:-]  [%s::b]<key>[-:-:-]  [%s::]suggest[-:-:-]\n",
		s.App.Frame.Menu.FgColor.tag(), s.App.Frame.Menu.KeyColor.tag(), s.App.Prompt.SuggestColor.tag())

	fmt.Fprintf(&b, "\n [%s::]Press [%s::b]Enter[%s::] to apply this theme.[-:-:-]",
		dim, highlight, dim)

	v.preview.SetText(b.String())
	v.preview.ScrollToBeginning()
}
