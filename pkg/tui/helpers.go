package tui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/statusmate/statusmatectl/pkg/api"
)

func openInBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start() //nolint:errcheck
}

func shortUUID(uuid string) string {
	if len(uuid) > 8 {
		return uuid[:8]
	}
	return uuid
}

func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}

	r := []rune(s)

	if len(r) <= max {
		return s
	}

	if max <= 3 {
		return string(r[:max])
	}

	return string(r[:max-3]) + "..."
}

func formatAge(t *time.Time) string {
	if t == nil {
		return "-"
	}
	d := time.Since(*t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Format("2006-01-02 15:04")
}

func prettyStatus(s string) string {
	s = strings.TrimPrefix(s, "incident_")
	s = strings.TrimPrefix(s, "maintenance_")
	s = strings.ReplaceAll(s, "_", " ")
	if len(s) > 0 {
		s = strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}

func formatIncidentStatus(s api.IncidentStatusType) string {
	return prettyStatus(string(s))
}

func formatMaintenanceStatus(s api.MaintenanceStatusType) string {
	return prettyStatus(string(s))
}

func detailLabelCell(t string) *tview.TableCell {
	return tview.NewTableCell(t + ":").
		SetTextColor(skin.App.Frame.Menu.KeyColor.Color()).
		SetAlign(tview.AlignLeft)
}

func detailValueCell(t string) *tview.TableCell {
	return tview.NewTableCell(t).
		SetTextColor(skin.App.Body.FgColor.Color()).
		SetExpansion(1)
}

func detailSectionCell(t string) *tview.TableCell {
	return tview.NewTableCell(t).
		SetTextColor(skin.App.Frame.Title.HighlightColor.Color()).
		SetAttributes(tcell.AttrBold).
		SetExpansion(2)
}

func colorTag(c tcell.Color) string {
	r, g, b := c.RGB()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// componentName resolves an AffectedComponent ID to its name via compMap,
// falling back to the numeric ID when the component can't be resolved.
func componentName(id int, compMap map[int]api.Component) string {
	if comp, ok := compMap[id]; ok && comp.Name != "" {
		return comp.Name
	}
	return fmt.Sprintf("#%d", id)
}

// writeAffectedComponents appends a titled, colored COMPONENT/IMPACT table for
// the given affected components to sb. It renders nothing when comps is empty.
func writeAffectedComponents(sb *strings.Builder, title string, comps []api.AffectedComponent, compMap map[int]api.Component) {
	if len(comps) == 0 {
		return
	}
	const nameW = 32
	sb.WriteString("\n")
	fmt.Fprintf(sb, "[yellow::b]%s: [-::-]\n", title)
	fmt.Fprintf(sb, "[#808080::]%-*s  %s[-::]\n", nameW, "COMPONENT", "IMPACT")
	fmt.Fprintf(sb, "[#808080::]%s  %s[-::]\n", strings.Repeat("─", nameW), strings.Repeat("─", 20))
	for _, ac := range comps {
		color := colorTag(impactColor(ac.Impact))
		fmt.Fprintf(sb, "[white::]%-*s[-::]  [%s::]%s[-::]\n",
			nameW, tview.Escape(componentName(ac.Component, compMap)),
			color, string(ac.Impact),
		)
	}
}
