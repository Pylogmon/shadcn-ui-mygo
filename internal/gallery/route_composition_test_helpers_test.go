package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func routeCompositionAccess(t *testing.T, r *ui.Tester, role ui.Role, label string) ui.AccessInfo {
	t.Helper()
	info, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing role=%v label=%q", role, label)
	}
	return info
}

func clickRouteComposition(t *testing.T, r *ui.Tester, role ui.Role, label string) {
	t.Helper()
	b := routeCompositionAccess(t, r, role, label).Bounds
	r.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	r.Frame()
}

func chooseRouteComposition(t *testing.T, r *ui.Tester, name, value string) {
	t.Helper()
	clickRouteComposition(t, r, ui.RoleMenuButton, name)
	if err := r.ChooseMenuItem(value); err != nil {
		t.Fatal(err)
	}
	r.Frame()
}
