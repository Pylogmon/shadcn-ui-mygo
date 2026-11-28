package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorDirectionKeepsLoginDraftAndScopesMirroring(t *testing.T) {
	var p directionCompositionPreviewState
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().MinWidth(0).Children(func() {
			ui.Row(c).FillWidth().Children(func() {
				ui.Button(c, "Outside first")
				ui.Button(c, "Outside second")
			})
			p.view(c, nil, true)
		})
	}, 380, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	checkLayout := func(signup, password, forgot string, rtl bool) {
		t.Helper()
		card := routeCompositionAccess(t, r, ui.RoleGroup, "Source card").Bounds
		signUp := routeCompositionAccess(t, r, ui.RoleButton, signup).Bounds
		forgotLink := routeCompositionAccess(t, r, ui.RoleLink, forgot).Bounds
		passwordField := routeCompositionAccess(t, r, ui.RoleTextField, password)
		if (signUp.X+signUp.W/2 < card.X+card.W/2) != rtl || (forgotLink.X+forgotLink.W/2 < card.X+card.W/2) != rtl || !passwordField.Password {
			t.Fatalf("direction did not mirror header and form actions: card=%v signUp=%v forgot=%v password=%+v", card, signUp, forgotLink, passwordField)
		}
		first := routeCompositionAccess(t, r, ui.RoleButton, "Outside first")
		second := routeCompositionAccess(t, r, ui.RoleButton, "Outside second")
		if first.Bounds.X >= second.Bounds.X {
			t.Fatal("the login card direction leaked to surrounding content")
		}
	}
	checkLayout("إنشاء حساب", "كلمة المرور", "نسيت كلمة المرور؟", true)
	clickRouteComposition(t, r, ui.RoleTextField, "البريد الإلكتروني *")
	r.Type("reader@example.com")
	clickRouteComposition(t, r, ui.RoleTextField, "كلمة المرور")
	r.Type("preview-only")

	chooseRouteComposition(t, r, "Direction language", "עברית")
	checkLayout("הירשם", "סיסמה", "שכחת את הסיסמה?", true)
	if got := routeCompositionAccess(t, r, ui.RoleTextField, "אימייל *").Value; got != "reader@example.com" {
		t.Fatalf("Hebrew changed the live input draft to %q", got)
	}
	chooseRouteComposition(t, r, "Direction language", "English")
	checkLayout("Sign Up", "Password", "Forgot your password?", false)
	if draft := p.login.login[3]; draft.email != "reader@example.com" || draft.password != "preview-only" {
		t.Fatal("choosing English discarded the login inputs")
	}
	clickRouteComposition(t, r, ui.RoleLink, "Forgot your password?")
	if p.login.action != "Local password-recovery preview" || len(r.OpenedURLs()) != 0 {
		t.Fatal("the source placeholder link did not use the local preview action")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Login")
	if !p.login.login[3].submitted {
		t.Fatal("the source form no longer submits its local draft after switching direction")
	}
	chooseRouteComposition(t, r, "Direction configuration", "Direction Usage (docs)")
	routeCompositionAccess(t, r, ui.RoleStatus, "Current direction: ltr")
	chooseRouteComposition(t, r, "Direction configuration", "Direction Login (docs)")
	if field := routeCompositionAccess(t, r, ui.RoleTextField, "Email *"); field.Value != "reader@example.com" {
		t.Fatal("returning to the login preview lost its real input draft")
	}
}

func TestCreatorDirectionUsageUpdatesOpenPreview(t *testing.T) {
	for _, native := range []bool{false, true} {
		name := "styled"
		if native {
			name = "native"
		}
		t.Run(name, func(t *testing.T) {
			var p directionCompositionPreviewState
			p.recipe, p.language = "usage", "ar"
			backend := &sourcePopupBackend{}
			host := desktop.NewHostWithBackend(backend)
			usingNative := native
			r := ui.NewTesterWith(func(c *ui.Context) {
				tokens := theme.Preset("blue", false)
				host.BeginFrame()
				defer host.EndFrame()
				theme.Scope(c, tokens).Fill().Background(tokens.Background).TextColor(tokens.Foreground).Children(func() {
					p.view(c, host, usingNative)
				})
			}, 344, 465, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			outer := routeCompositionAccess(t, r, ui.RoleStatus, "Current direction: rtl").Bounds
			trigger := routeCompositionAccess(t, r, ui.RoleButton, "Open direction preview").Bounds
			if outer.X <= trigger.X {
				t.Fatalf("the usage scope did not lay out from the right: %v / %v", outer, trigger)
			}
			clickRouteComposition(t, r, ui.RoleButton, "Open direction preview")
			if len(backend.surfaces) != 1 || !p.open {
				t.Fatalf("the Direction preview did not open: %q", p.popupError)
			}
			surface := backend.surfaces[0]
			if surface.spec.SystemPopover != native {
				t.Fatalf("the source preview ignored the requested popup style: %+v", surface.spec)
			}
			status := routeCompositionAccess(t, surface.tester, ui.RoleStatus, "Current direction: rtl").Bounds
			rtlClose := routeCompositionAccess(t, surface.tester, ui.RoleButton, "Close").Bounds
			popupCompositionSnapshot(t, surface.tester, "direction-rtl-"+name)
			p.language = "en"
			r.Frame()
			if !p.open || len(backend.surfaces) != 1 || surface.didClose {
				t.Fatal("changing the parent direction recreated or closed the child surface")
			}
			routeCompositionAccess(t, r, ui.RoleStatus, "Current direction: ltr")
			otherStatus := routeCompositionAccess(t, surface.tester, ui.RoleStatus, "Current direction: ltr").Bounds
			ltrClose := routeCompositionAccess(t, surface.tester, ui.RoleButton, "Close").Bounds
			if rtlClose.X >= ltrClose.X || status.X <= otherStatus.X {
				t.Fatalf("the popup status and close control did not mirror: %v/%v and %v/%v", status, otherStatus, rtlClose, ltrClose)
			}
			popupCompositionSnapshot(t, surface.tester, "direction-ltr-"+name)
			clickRouteComposition(t, surface.tester, ui.RoleButton, "Close")
			r.Frame()
			if p.open || !surface.didClose || !r.Focused("Open direction preview") {
				t.Fatal("closing the child did not restore the parent trigger")
			}
		})
	}
}
