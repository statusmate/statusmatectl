package tui

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/statusmate/statusmatectl/pkg/api"
	"gopkg.in/yaml.v3"
)

// builtinSkins are skins shipped with the binary, selectable by name (without
// the .yaml suffix) even when no file exists in ~/.st4/skins.
//
//go:embed skins/*.yaml
var builtinSkins embed.FS

const skinsDir = "skins"

// skin is the process-wide active skin. It is set once at App startup (before
// any primitive is created) and read by the rendering helpers below. A package
// global mirrors k9s' approach and avoids threading a *Styles through every
// view constructor and helper.
var skin = defaultStyles()

// Color is a skin color value. It accepts any tcell color name (e.g. "navy")
// or a hex string (e.g. "#bd93f9"). An empty value resolves to the terminal
// default, which lets partial skin files leave fields untouched.
type Color string

// Color resolves the value to a concrete tcell color.
func (c Color) Color() tcell.Color {
	if c == "" {
		return tcell.ColorDefault
	}
	return tcell.GetColor(string(c)).TrueColor()
}

// tag returns the value as a tview dynamic-color markup tag (e.g. "#ff79c6").
func (c Color) tag() string { return colorTag(c.Color()) }

// Styles mirrors the k9s skin schema (under the top-level `app:` key) plus two
// project-specific sections, `status:` and `impact:`, for the semantic colors
// that have no k9s equivalent. Unknown top-level keys in a skin file — such as
// the bare YAML anchors (`foreground: &foreground ...`) — are ignored.
type Styles struct {
	App    AppStyles    `yaml:"app"`
	Status StatusStyles `yaml:"status"`
	Impact ImpactStyles `yaml:"impact"`
}

type AppStyles struct {
	Body   BodyStyles   `yaml:"body"`
	Prompt PromptStyles `yaml:"prompt"`
	Info   InfoStyles   `yaml:"info"`
	Dialog DialogStyles `yaml:"dialog"`
	Frame  FrameStyles  `yaml:"frame"`
	Views  ViewStyles   `yaml:"views"`
}

type BodyStyles struct {
	FgColor   Color `yaml:"fgColor"`
	BgColor   Color `yaml:"bgColor"`
	LogoColor Color `yaml:"logoColor"`
}

type PromptStyles struct {
	FgColor      Color `yaml:"fgColor"`
	BgColor      Color `yaml:"bgColor"`
	SuggestColor Color `yaml:"suggestColor"`
}

type InfoStyles struct {
	FgColor      Color `yaml:"fgColor"`
	SectionColor Color `yaml:"sectionColor"`
}

type DialogStyles struct {
	FgColor            Color `yaml:"fgColor"`
	BgColor            Color `yaml:"bgColor"`
	ButtonFgColor      Color `yaml:"buttonFgColor"`
	ButtonBgColor      Color `yaml:"buttonBgColor"`
	ButtonFocusFgColor Color `yaml:"buttonFocusFgColor"`
	ButtonFocusBgColor Color `yaml:"buttonFocusBgColor"`
	LabelFgColor       Color `yaml:"labelFgColor"`
	FieldFgColor       Color `yaml:"fieldFgColor"`
}

type FrameStyles struct {
	Border BorderStyles `yaml:"border"`
	Menu   MenuStyles   `yaml:"menu"`
	Crumbs CrumbStyles  `yaml:"crumbs"`
	Status FrameStatus  `yaml:"status"`
	Title  TitleStyles  `yaml:"title"`
}

type BorderStyles struct {
	FgColor    Color `yaml:"fgColor"`
	FocusColor Color `yaml:"focusColor"`
}

type MenuStyles struct {
	FgColor     Color `yaml:"fgColor"`
	KeyColor    Color `yaml:"keyColor"`
	NumKeyColor Color `yaml:"numKeyColor"`
}

type CrumbStyles struct {
	FgColor     Color `yaml:"fgColor"`
	BgColor     Color `yaml:"bgColor"`
	ActiveColor Color `yaml:"activeColor"`
}

// FrameStatus maps to k9s' frame.status block. Retained for skin-file
// compatibility; statusmate's own semantic colors live under Status/Impact.
type FrameStatus struct {
	NewColor       Color `yaml:"newColor"`
	ModifyColor    Color `yaml:"modifyColor"`
	AddColor       Color `yaml:"addColor"`
	ErrorColor     Color `yaml:"errorColor"`
	HighlightColor Color `yaml:"highlightColor"`
	KillColor      Color `yaml:"killColor"`
	CompletedColor Color `yaml:"completedColor"`
}

type TitleStyles struct {
	FgColor        Color `yaml:"fgColor"`
	BgColor        Color `yaml:"bgColor"`
	HighlightColor Color `yaml:"highlightColor"`
	CounterColor   Color `yaml:"counterColor"`
	FilterColor    Color `yaml:"filterColor"`
}

type ViewStyles struct {
	Table TableStyles `yaml:"table"`
	Yaml  YamlStyles  `yaml:"yaml"`
	Logs  LogStyles   `yaml:"logs"`
}

type TableStyles struct {
	FgColor       Color        `yaml:"fgColor"`
	BgColor       Color        `yaml:"bgColor"`
	CursorFgColor Color        `yaml:"cursorFgColor"`
	CursorBgColor Color        `yaml:"cursorBgColor"`
	Header        HeaderStyles `yaml:"header"`
}

type HeaderStyles struct {
	FgColor     Color `yaml:"fgColor"`
	BgColor     Color `yaml:"bgColor"`
	SorterColor Color `yaml:"sorterColor"`
}

type YamlStyles struct {
	KeyColor   Color `yaml:"keyColor"`
	ColonColor Color `yaml:"colonColor"`
	ValueColor Color `yaml:"valueColor"`
}

type LogStyles struct {
	FgColor Color `yaml:"fgColor"`
	BgColor Color `yaml:"bgColor"`
}

// StatusStyles holds statusmate's incident/maintenance semantic colors. Stock
// k9s skins simply omit this section and keep the defaults below.
type StatusStyles struct {
	Operational   Color `yaml:"operational"`
	Degraded      Color `yaml:"degraded"`
	Partial       Color `yaml:"partial"`
	Major         Color `yaml:"major"`
	Maintenance   Color `yaml:"maintenance"`
	Resolved      Color `yaml:"resolved"`
	Monitoring    Color `yaml:"monitoring"`
	Identified    Color `yaml:"identified"`
	Investigation Color `yaml:"investigation"`
	NotStarted    Color `yaml:"notStarted"`
	Completed     Color `yaml:"completed"`
	InProgress    Color `yaml:"inProgress"`
	// Highlighting for unresolved incident rows in the incidents table.
	UnresolvedFg       Color `yaml:"unresolvedFg"`
	UnresolvedBg       Color `yaml:"unresolvedBg"`
	UnresolvedCursorBg Color `yaml:"unresolvedCursorBg"`
}

// ImpactStyles holds component-impact colors.
type ImpactStyles struct {
	Operational Color `yaml:"operational"`
	Degraded    Color `yaml:"degraded"`
	Partial     Color `yaml:"partial"`
	Major       Color `yaml:"major"`
	Maintenance Color `yaml:"maintenance"`
}

// defaultStyles returns a fully-populated skin reproducing statusmate's
// original hardcoded colors. loadStyles unmarshals user skin files on top of a
// copy of this value, so any field a file omits keeps its default here.
func defaultStyles() *Styles {
	return &Styles{
		App: AppStyles{
			Body:   BodyStyles{FgColor: "white", BgColor: "black", LogoColor: "aqua"},
			Prompt: PromptStyles{FgColor: "white", BgColor: "black", SuggestColor: "gray"},
			Info:   InfoStyles{FgColor: "aqua", SectionColor: "yellow"},
			Dialog: DialogStyles{
				FgColor: "white", BgColor: "black",
				ButtonFgColor: "white", ButtonBgColor: "navy",
				ButtonFocusFgColor: "black", ButtonFocusBgColor: "yellow",
				LabelFgColor: "yellow", FieldFgColor: "white",
			},
			Frame: FrameStyles{
				Border: BorderStyles{FgColor: "white", FocusColor: "cornflowerblue"},
				Menu:   MenuStyles{FgColor: "gray", KeyColor: "blue", NumKeyColor: "fuchsia"},
				Crumbs: CrumbStyles{FgColor: "black", BgColor: "navy", ActiveColor: "yellow"},
				Status: FrameStatus{
					NewColor: "aqua", ModifyColor: "mediumpurple", AddColor: "green",
					ErrorColor: "red", HighlightColor: "orange", KillColor: "gray", CompletedColor: "gray",
				},
				Title: TitleStyles{
					FgColor: "white", BgColor: "black", HighlightColor: "yellow",
					CounterColor: "aqua", FilterColor: "green",
				},
			},
			Views: ViewStyles{
				Table: TableStyles{
					FgColor: "white", BgColor: "black",
					CursorFgColor: "white", CursorBgColor: "navy",
					Header: HeaderStyles{FgColor: "yellow", BgColor: "black", SorterColor: "aqua"},
				},
				Yaml: YamlStyles{KeyColor: "yellow", ColonColor: "white", ValueColor: "white"},
				Logs: LogStyles{FgColor: "white", BgColor: "black"},
			},
		},
		Status: StatusStyles{
			Operational: "green", Degraded: "yellow", Partial: "orange", Major: "red",
			Maintenance: "blue", Resolved: "green", Monitoring: "yellow",
			Identified: "orange", Investigation: "red", NotStarted: "gray",
			Completed: "green", InProgress: "yellow",
			UnresolvedFg: "red", UnresolvedBg: "#3c0000", UnresolvedCursorBg: "#a00000",
		},
		Impact: ImpactStyles{
			Operational: "green", Degraded: "yellow", Partial: "orange",
			Major: "red", Maintenance: "blue",
		},
	}
}

// parseStyles starts from the built-in defaults and overlays the YAML skin in
// data. yaml.v3 resolves anchors/aliases natively and merges only the keys
// present in data, leaving every other field at its default.
func parseStyles(data []byte) (*Styles, error) {
	s := defaultStyles()
	if len(data) == 0 {
		return s, nil
	}
	if err := yaml.Unmarshal(data, s); err != nil {
		return s, err
	}
	return s, nil
}

// resolveSkin loads the skin identified by name. Resolution order: a user file
// at ~/.st4/skins/<name>.yaml (or a direct path/.yaml file), then an embedded
// built-in skin, then the built-in defaults. Any failure falls back to
// defaults so the TUI always starts.
func resolveSkin(name string) *Styles {
	if name == "" {
		return defaultStyles()
	}
	if p, err := skinPath(name); err == nil {
		if data, err := os.ReadFile(p); err == nil {
			if s, err := parseStyles(data); err == nil {
				return s
			}
		}
	}
	if data, err := builtinSkins.ReadFile(skinsDir + "/" + name + ".yaml"); err == nil {
		if s, err := parseStyles(data); err == nil {
			return s
		}
	}
	return defaultStyles()
}

// skinPath maps a skin name to a file path. A name that is already a path or
// ends in .yaml/.yml is used as-is; otherwise it resolves to
// ~/.st4/skins/<name>.yaml.
func skinPath(name string) (string, error) {
	if strings.ContainsRune(name, filepath.Separator) ||
		strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
		return name, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not find home directory: %w", err)
	}
	return filepath.Join(home, ".st4", skinsDir, name+".yaml"), nil
}

// availableSkins lists every selectable skin name: the embedded built-ins plus
// any user files in ~/.st4/skins. Names are returned without the .yaml suffix,
// de-duplicated (a user file shadows a built-in of the same name) and sorted.
func availableSkins() []string {
	seen := map[string]struct{}{}
	add := func(name string) {
		name = strings.TrimSuffix(strings.TrimSuffix(name, ".yaml"), ".yml")
		if name == "" {
			return
		}
		seen[name] = struct{}{}
	}

	if entries, err := fs.ReadDir(builtinSkins, skinsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && isSkinFile(e.Name()) {
				add(e.Name())
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		if entries, err := os.ReadDir(filepath.Join(home, ".st4", skinsDir)); err == nil {
			for _, e := range entries {
				if !e.IsDir() && isSkinFile(e.Name()) {
					add(e.Name())
				}
			}
		}
	}

	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func isSkinFile(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}

// apply installs the skin into tview's global Theme so box-based primitives
// (borders, titles, backgrounds, focus) pick it up without per-call styling.
func (s *Styles) apply() {
	t := &tview.Styles
	t.PrimitiveBackgroundColor = s.App.Body.BgColor.Color()
	t.ContrastBackgroundColor = s.App.Views.Table.CursorBgColor.Color()
	t.MoreContrastBackgroundColor = s.App.Frame.Status.AddColor.Color()
	t.BorderColor = s.App.Frame.Border.FgColor.Color()
	t.FocusColor = s.App.Frame.Border.FocusColor.Color()
	t.TitleColor = s.App.Frame.Title.FgColor.Color()
	t.GraphicsColor = s.App.Frame.Border.FgColor.Color()
	t.PrimaryTextColor = s.App.Body.FgColor.Color()
	t.SecondaryTextColor = s.App.Frame.Title.HighlightColor.Color()
	t.TertiaryTextColor = s.App.Frame.Status.AddColor.Color()
	t.InverseTextColor = s.App.Frame.Menu.KeyColor.Color()
}

// --- rendering accessors used by the views -----------------------------------

func skinBodyFg() tcell.Color { return skin.App.Body.FgColor.Color() }
func skinBodyBg() tcell.Color { return skin.App.Body.BgColor.Color() }

// skinHeaderColor is the color of table header cells.
func skinHeaderColor() tcell.Color { return skin.App.Views.Table.Header.FgColor.Color() }

// skinSelectedStyle is the default selected-row style for tables.
func skinSelectedStyle() tcell.Style {
	return tcell.StyleDefault.
		Background(skin.App.Views.Table.CursorBgColor.Color()).
		Foreground(skin.App.Views.Table.CursorFgColor.Color())
}

// skinIncidentCursorStyle returns the selected-row style for the incidents
// table, highlighting unresolved incidents in red.
func skinIncidentCursorStyle(unresolved bool) tcell.Style {
	if unresolved {
		return tcell.StyleDefault.
			Background(skin.Status.UnresolvedCursorBg.Color()).
			Foreground(skin.App.Views.Table.CursorFgColor.Color())
	}
	return skinSelectedStyle()
}

// skinDimColor is the color for secondary/dim cell text (timestamps, flags).
func skinDimColor() tcell.Color { return skin.App.Frame.Status.KillColor.Color() }

func skinMenuKey() tcell.Color    { return skin.App.Frame.Menu.KeyColor.Color() }
func skinMenuNumKey() tcell.Color { return skin.App.Frame.Menu.NumKeyColor.Color() }
func skinMenuFg() tcell.Color     { return skin.App.Frame.Menu.FgColor.Color() }

// skinActiveColor is the highlight color for active menu/header labels.
func skinActiveColor() tcell.Color { return skin.App.Frame.Title.HighlightColor.Color() }

func skinInfoLabel() tcell.Color { return skin.App.Info.SectionColor.Color() }
func skinInfoValue() tcell.Color { return skin.App.Info.FgColor.Color() }

func incidentStatusColor(s api.IncidentStatusType) tcell.Color {
	switch s {
	case api.IncidentStatusResolved:
		return skin.Status.Resolved.Color()
	case api.IncidentStatusInvestigation:
		return skin.Status.Investigation.Color()
	case api.IncidentStatusMonitoring:
		return skin.Status.Monitoring.Color()
	case api.IncidentStatusIdentified:
		return skin.Status.Identified.Color()
	default:
		return skin.App.Body.FgColor.Color()
	}
}

func maintenanceStatusColor(s api.MaintenanceStatusType) tcell.Color {
	switch s {
	case api.MaintenanceStatusCompleted:
		return skin.Status.Completed.Color()
	case api.MaintenanceStatusInProgress:
		return skin.Status.InProgress.Color()
	case api.MaintenanceStatusNotStarted:
		return skin.Status.NotStarted.Color()
	default:
		return skin.App.Body.FgColor.Color()
	}
}

func impactColor(s api.ImpactType) tcell.Color {
	switch s {
	case api.ImpactTypeOperational:
		return skin.Impact.Operational.Color()
	case api.ImpactTypeMajorOutage:
		return skin.Impact.Major.Color()
	case api.ImpactTypePartialOutage:
		return skin.Impact.Partial.Color()
	case api.ImpactTypeDegradedPerformance:
		return skin.Impact.Degraded.Color()
	case api.ImpactTypeUnderMaintenance:
		return skin.Impact.Maintenance.Color()
	default:
		return skin.App.Body.FgColor.Color()
	}
}
