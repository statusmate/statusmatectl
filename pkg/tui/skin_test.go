package tui

import (
	"strings"
	"testing"

	"github.com/derailed/tcell/v2"
)

// Every color name used in the built-in skins must resolve to a real color.
// A name tcell doesn't recognize silently becomes ColorDefault, which would
// quietly break the "default looks unchanged" promise — guard against it.
func TestSkinColorsResolve(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    *Styles
	}{
		{"default", defaultStyles()},
		{"dracula", resolveSkin("dracula")},
		{"nord", resolveSkin("nord")},
		{"gruvbox-dark", resolveSkin("gruvbox-dark")},
		{"solarized-dark", resolveSkin("solarized-dark")},
		{"solarized-light", resolveSkin("solarized-light")},
		{"monokai", resolveSkin("monokai")},
		{"one-dark", resolveSkin("one-dark")},
		{"rose-pine", resolveSkin("rose-pine")},
		{"everforest-dark", resolveSkin("everforest-dark")},
	} {
		s := tc.s
		colors := map[string]Color{
			"body.fg":         s.App.Body.FgColor,
			"body.bg":         s.App.Body.BgColor,
			"body.logo":       s.App.Body.LogoColor,
			"info.fg":         s.App.Info.FgColor,
			"info.section":    s.App.Info.SectionColor,
			"border.fg":       s.App.Frame.Border.FgColor,
			"border.focus":    s.App.Frame.Border.FocusColor,
			"menu.fg":         s.App.Frame.Menu.FgColor,
			"menu.key":        s.App.Frame.Menu.KeyColor,
			"menu.numKey":     s.App.Frame.Menu.NumKeyColor,
			"crumbs.fg":       s.App.Frame.Crumbs.FgColor,
			"crumbs.bg":       s.App.Frame.Crumbs.BgColor,
			"crumbs.active":   s.App.Frame.Crumbs.ActiveColor,
			"status.kill":     s.App.Frame.Status.KillColor,
			"status.modify":   s.App.Frame.Status.ModifyColor,
			"title.highlight": s.App.Frame.Title.HighlightColor,
			"table.header.fg": s.App.Views.Table.Header.FgColor,
			"table.cursor.bg": s.App.Views.Table.CursorBgColor,
			"sem.operational": s.Status.Operational,
			"sem.major":       s.Status.Major,
			"sem.unresolved":  s.Status.UnresolvedBg,
			"impact.major":    s.Impact.Major,
		}
		for field, c := range colors {
			if c.Color() == tcell.ColorDefault {
				t.Errorf("%s skin: %s = %q resolved to ColorDefault (unknown color name?)", tc.name, field, c)
			}
		}
	}
}

// availableSkins must surface every embedded built-in skin (by bare name) and
// keep the list sorted and de-duplicated.
func TestAvailableSkinsIncludesBuiltins(t *testing.T) {
	got := availableSkins()
	set := map[string]bool{}
	for i, n := range got {
		if set[n] {
			t.Errorf("duplicate skin name %q", n)
		}
		set[n] = true
		if i > 0 && got[i-1] > n {
			t.Errorf("skins not sorted: %q before %q", got[i-1], n)
		}
		if strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".yml") {
			t.Errorf("skin name %q should not carry a file suffix", n)
		}
	}
	for _, want := range []string{"dracula", "nord", "gruvbox-dark", "solarized-light", "monokai"} {
		if !set[want] {
			t.Errorf("availableSkins() missing built-in %q; got %v", want, got)
		}
	}
}

// apply installs into the global tview Theme; it must not panic.
func TestApplyDoesNotPanic(t *testing.T) {
	defaultStyles().apply()
	resolveSkin("dracula").apply()
}

// draculaYAML is the k9s-format example skin, including YAML anchors/aliases and
// bare top-level anchor keys that have no struct field.
const draculaYAML = `
foreground: &foreground "#f8f8f2"
background: &background "#282a36"
current_line: &current_line "#44475a"
pink: &pink "#ff79c6"
purple: &purple "#bd93f9"

app:
  body:
    fgColor: *foreground
    bgColor: *background
    logoColor: *purple
  frame:
    menu:
      fgColor: *foreground
      keyColor: *pink
    title:
      fgColor: *foreground
      bgColor: *current_line
`

func TestParseStylesResolvesAnchors(t *testing.T) {
	s, err := parseStyles([]byte(draculaYAML))
	if err != nil {
		t.Fatalf("parseStyles returned error for anchored YAML: %v", err)
	}

	cases := map[string]struct{ got, want Color }{
		"body.bgColor":   {s.App.Body.BgColor, "#282a36"},
		"body.fgColor":   {s.App.Body.FgColor, "#f8f8f2"},
		"body.logoColor": {s.App.Body.LogoColor, "#bd93f9"},
		"menu.keyColor":  {s.App.Frame.Menu.KeyColor, "#ff79c6"},
		"title.bgColor":  {s.App.Frame.Title.BgColor, "#44475a"},
	}
	for name, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", name, c.got, c.want)
		}
	}
}

// A file that omits the project-specific sections must keep their defaults so
// stock k9s skins work unchanged.
func TestParseStylesKeepsProjectDefaults(t *testing.T) {
	s, err := parseStyles([]byte(draculaYAML))
	if err != nil {
		t.Fatalf("parseStyles: %v", err)
	}
	def := defaultStyles()
	if s.Status.Investigation != def.Status.Investigation {
		t.Errorf("Status.Investigation = %q, want default %q",
			s.Status.Investigation, def.Status.Investigation)
	}
	if s.Impact.Operational != def.Impact.Operational {
		t.Errorf("Impact.Operational = %q, want default %q",
			s.Impact.Operational, def.Impact.Operational)
	}
}

// Only the fields present in a partial skin override; everything else matches
// the built-in defaults.
func TestParseStylesPartialOverlay(t *testing.T) {
	s, err := parseStyles([]byte("app:\n  body:\n    fgColor: \"#abcdef\"\n"))
	if err != nil {
		t.Fatalf("parseStyles: %v", err)
	}
	if s.App.Body.FgColor != "#abcdef" {
		t.Errorf("FgColor = %q, want %q", s.App.Body.FgColor, "#abcdef")
	}
	def := defaultStyles()
	if s.App.Body.BgColor != def.App.Body.BgColor {
		t.Errorf("BgColor = %q, want default %q", s.App.Body.BgColor, def.App.Body.BgColor)
	}
	if s.App.Frame.Menu.KeyColor != def.App.Frame.Menu.KeyColor {
		t.Errorf("Menu.KeyColor = %q, want default %q",
			s.App.Frame.Menu.KeyColor, def.App.Frame.Menu.KeyColor)
	}
}

// The embedded built-in dracula skin must load and override the base palette.
func TestResolveSkinBuiltinDracula(t *testing.T) {
	s := resolveSkin("dracula")
	if s.App.Body.BgColor != "#282a36" {
		t.Errorf("dracula body.bgColor = %q, want %q", s.App.Body.BgColor, "#282a36")
	}
	if s.Status.Major != "#ff5555" {
		t.Errorf("dracula status.major = %q, want %q", s.Status.Major, "#ff5555")
	}
}

// An unknown skin name falls back to the built-in defaults.
func TestResolveSkinUnknownFallsBack(t *testing.T) {
	s := resolveSkin("does-not-exist-xyz")
	if s.App.Body.BgColor != defaultStyles().App.Body.BgColor {
		t.Errorf("unknown skin did not fall back to defaults: bg=%q", s.App.Body.BgColor)
	}
}
