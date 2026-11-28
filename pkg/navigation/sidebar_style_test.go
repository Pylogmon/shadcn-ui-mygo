package navigation

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var sidebarStyleGlyph = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M0 0h16v16H0z"/></svg>`))

func TestSidebarStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-sidebar/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixed map[theme.Style]struct {
		SourceSHA256                              string
		Heights                                   [3]float32
		Font, Inset, IconInset                    float32
		MenuGap, GroupGap, GroupY, LabelInset     float32
		MenuRadius, MenuRadiusOffset, ScopeRadius float32
		SubIcon, SubInset, Ring                   float32
		LabelUppercase                            bool
	}
	if err := json.Unmarshal(data, &fixed); err != nil {
		t.Fatal(err)
	}
	if len(fixed) != len(theme.Styles()) {
		t.Fatal("sidebar style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixed[preset]
			style := sidebarStyleOf(preset)
			if len(want.SourceSHA256) != 64 || style.font != want.Font || style.inset != want.Inset ||
				style.menuRadius != want.MenuRadius || style.menuRadiusOffset != want.MenuRadiusOffset || style.subInset != want.SubInset ||
				style.labelInset != want.LabelInset || style.ring != want.Ring {
				t.Fatalf("sidebar profile does not match fixed CSS: style=%+v source=%+v", style, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Radius = preset, 12
			tokens.Sidebar = ui.RGB(248, 240, 232)
			tokens.SidebarAccent = ui.RGB(208, 220, 245)
			tokens.SidebarAccentForeground = ui.RGB(31, 42, 69)
			tokens.SidebarRing = ui.RGB(35, 152, 73)
			state, selection := SidebarState{}, "first"
			var headerRadius, footerRadius float32
			props := SidebarLayoutProps{AvailableWidth: 900, Groups: []SidebarGroup{
				{Key: "primary", Label: "Workspace", Items: []SidebarItem{
					{Key: "first", Label: "First route", Icon: sidebarStyleGlyph},
					{Key: "small", Label: "Small route", Size: SidebarItemSmall},
					{Key: "large", Label: "Large route", Size: SidebarItemLarge, AlwaysShowChildren: true,
						Children: []SidebarItem{{Key: "child", Label: "Child route", Icon: sidebarStyleGlyph}}},
				}},
				{Key: "secondary", Label: "Account", Items: []SidebarItem{{Key: "another", Label: "Account route"}}},
			}}
			props.Header = func(c *ui.Context) { headerRadius = theme.TokensOf(c).Radius }
			props.Footer = func(c *ui.Context) { footerRadius = theme.TokensOf(c).Radius }
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					_, err := SidebarWith(c, nil, "styles", &selection, &state, props, nil)
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 850, 430, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			first := sidebarTestAccess(t, r, ui.RoleLink, "First route")
			small := sidebarTestAccess(t, r, ui.RoleLink, "Small route")
			large := sidebarTestAccess(t, r, ui.RoleLink, "Large route")
			child := sidebarTestAccess(t, r, ui.RoleLink, "Child route")
			group := sidebarTestAccess(t, r, ui.RoleGroup, "Workspace").Bounds
			account := sidebarTestAccess(t, r, ui.RoleGroup, "Account").Bounds
			if heights := [3]float32{first.Bounds.H, small.Bounds.H, large.Bounds.H}; heights != want.Heights || child.Bounds.H != 28 {
				t.Fatalf("row heights: got %v and submenu %g, want %v and 28", heights, child.Bounds.H, want.Heights)
			}
			if first.Bounds.Y-group.Y != 32+want.GroupY || small.Bounds.Y-first.Bounds.Y-first.Bounds.H != want.MenuGap ||
				large.Bounds.Y-small.Bounds.Y-small.Bounds.H != want.MenuGap || account.Y-group.Y-group.H != want.GroupGap {
				t.Fatalf("menu or group spacing differs: group=%+v first=%+v small=%+v large=%+v account=%+v", group, first.Bounds, small.Bounds, large.Bounds, account)
			}
			if headerRadius != tokens.Radius*want.ScopeRadius || footerRadius != tokens.Radius || first.Current != ui.CurrentPage {
				t.Fatalf("slot radius or active route changed: header=%g footer=%g current=%v", headerRadius, footerRadius, first.Current)
			}
			visual := "Workspace"
			if want.LabelUppercase {
				visual = "WORKSPACE"
			}
			if !r.HasText(visual) {
				t.Fatalf("missing visible group heading %q", visual)
			}
			pixel := func(x, y float32, expected ui.Color) {
				t.Helper()
				got := r.Image().RGBAAt(int(x), int(y))
				if got != (color.RGBA{R: expected.R, G: expected.G, B: expected.B, A: expected.A}) {
					t.Fatalf("pixel at (%g,%g): got %v want %v", x, y, got, expected)
				}
			}
			x, y := first.Bounds.X, first.Bounds.Y+first.Bounds.H/2
			pixel(x+want.IconInset-1, y, tokens.SidebarAccent)
			pixel(x+want.IconInset, y, tokens.SidebarAccentForeground)
			x, y = child.Bounds.X+want.SubInset, child.Bounds.Y+child.Bounds.H/2
			pixel(x+want.SubIcon-1, y, tokens.SidebarAccentForeground)
			pixel(x+want.SubIcon, y, tokens.Sidebar)
			r.Key(0, ui.KeyTab)
			if !r.Focused("First route") {
				t.Fatal("styling removed the first route from the keyboard order")
			}
			x, y = first.Bounds.X+first.Bounds.W/2, first.Bounds.Y
			pixel(x, y-want.Ring, tokens.SidebarRing)
			pixel(x, y-want.Ring-1, tokens.Sidebar)
		})
	}
}
