package gallery

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func typographySourceTester(p *typographyCompositionPreviewState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { p.nativeSource = native.Get; p.view(host, native.Peek()) })
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorTypographySourceStandaloneRecipes(t *testing.T) {
	var p typographyCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := ui.NewSignal(true)
	r := typographySourceTester(&p, backend, native, 560, 720, false)
	choose := func(value string) {
		t.Helper()
		chooseRouteComposition(t, r, "Typography configuration", value)
	}
	if len(typographyCompositionRecipes) != 15 {
		t.Fatal("the guide contains fifteen source previews")
	}
	for _, recipe := range typographyCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value {
			t.Fatalf("source selection %q built %q", recipe.Label, p.recipe)
		}
		if item, ok := typographyTextSamples[recipe.Value]; ok && !r.HasText(item.text) {
			t.Fatalf("%q did not render the fixed text %q: %v", recipe.Value, item.text, r.Texts())
		}
	}
	for i, sample := range []struct{ choice, title string }{
		{"Heading 1 (docs)", "Taxing Laughter: The Joke Tax Chronicles"},
		{"Heading 2 (docs)", "The People of the Kingdom"},
		{"Heading 3 (docs)", "The Joke Tax"},
		{"Heading 4 (docs)", "People stopped telling jokes"},
	} {
		choose(sample.choice)
		if heading := routeCompositionAccess(t, r, ui.RoleHeading, sample.title); heading.Level != i+1 {
			t.Fatalf("%q lost native heading rank %d: %+v", sample.choice, i+1, heading)
		}
	}
	choose("Blockquote (docs)")
	if !r.HasText(`"After all," he said, "everyone enjoys a good joke, so it's only fair that they should pay for the privilege."`) {
		t.Fatal("quote sample lost its fixed text")
	}
	choose("Typography List (docs)")
	routeCompositionAccess(t, r, ui.RoleList, "The Joke Tax")
	if !r.HasText("3rd level of one-liners : 20 gold coins") {
		t.Fatal("standalone list lost its original third item")
	}
	choose("Typography Table (docs)")
	table := routeCompositionAccess(t, r, ui.RoleTable, "King's Treasury / People's happiness")
	left := routeCompositionAccess(t, r, ui.RoleColumnHeader, "King's Treasury")
	right := routeCompositionAccess(t, r, ui.RoleColumnHeader, "People's happiness")
	if table.RowCount != 4 || table.ColumnCount != 2 || table.Bounds.W < 520 || right.Bounds.W <= left.Bounds.W {
		t.Fatalf("native table lost its data or text-based width: %+v left=%v, right=%v", table, left.Bounds, right.Bounds)
	}
	for _, value := range []string{"Empty", "Overflowing", "Modest", "Satisfied", "Full", "Ecstatic"} {
		routeCompositionAccess(t, r, ui.RoleCell, value)
	}
	popupCompositionSnapshot(t, r, "typography-standalone-table-light")

	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "Typography configuration")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("styled Gallery preference did not open a separate style chooser")
	}
	config := backend.surfaces[0]
	clickRouteComposition(t, config.tester, ui.RoleListItem, "Heading 1 (docs)")
	r.Frame()
	if !config.didClose || signalField(&p.recipe).Peek() != "h1" || !r.HasText("Taxing Laughter: The Joke Tax Chronicles") {
		t.Fatal("styled configuration did not open the selected fixed sample")
	}
}

func TestCreatorTypographySourceFullArticleAndTranslations(t *testing.T) {
	var p typographyCompositionPreviewState
	native := ui.NewSignal(true)
	r := typographySourceTester(&p, &sourcePopupBackend{}, native, 540, 640, false)
	const title = "Taxing Laughter: The Joke Tax Chronicles"
	routeCompositionAccess(t, r, ui.RoleArticle, title)
	for i, old := range []string{title, "The King's Plan", "The Joke Tax", "Jokester's Revolt", "The People's Rebellion"} {
		want := min(i+1, 3)
		if heading := routeCompositionAccess(t, r, ui.RoleHeading, old); heading.Level != want {
			t.Fatalf("article heading %q got level %d, want %d", old, heading.Level, want)
		}
	}
	moral := "The moral of the story is: never underestimate the power of a good laugh and always be careful of bad ideas."
	if !r.HasText(moral) {
		t.Fatal("complete article must contain its original ending below the fold")
	}
	initial := routeCompositionAccess(t, r, ui.RoleHeading, title).Bounds
	r.Scroll(ui.Point{X: 260, Y: 200}, 0, 115)
	before := routeCompositionAccess(t, r, ui.RoleHeading, title).Bounds
	link := routeCompositionAccess(t, r, ui.RoleLink, "a brilliant plan")
	if link.Offscreen || link.Bounds.H <= 0 || before.H >= initial.H {
		t.Fatalf("article test must scroll below the title to a visible link: heading=%v, link=%v", before, link.Bounds)
	}
	for range 4 {
		r.Key(0, ui.KeyTab)
		if routeCompositionAccess(t, r, ui.RoleLink, "a brilliant plan").Focused {
			break
		}
	}
	if !routeCompositionAccess(t, r, ui.RoleLink, "a brilliant plan").Focused {
		t.Fatal("native Tab did not reach the article fragment link")
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if after := routeCompositionAccess(t, r, ui.RoleHeading, title).Bounds; len(r.OpenedURLs()) != 0 || after.H != initial.H || after.Y > initial.Y {
		t.Fatalf("the source fragment did not return to the article start: initial=%v before=%v after=%v, external URLs=%v", initial, before, after, r.OpenedURLs())
	}
	popupCompositionSnapshot(t, r, "typography-article-light")
	r.Scroll(ui.Point{X: 260, Y: 200}, 0, 5000)
	if ending, ok := r.Find(moral); !ok || ending.Y < 0 || ending.Y+ending.H > 640 {
		t.Fatalf("native scrolling did not reveal the original ending: %v", ending)
	}
	popupCompositionSnapshot(t, r, "typography-article-ending-light")

	var translated typographyCompositionPreviewState
	r = typographySourceTester(&translated, &sourcePopupBackend{}, native, 294, 760, true)
	chooseRouteComposition(t, r, "Typography configuration", "Translated Typography")
	for _, example := range []struct {
		language, title, link, left, right, ending string
		rtl                                        bool
	}{
		{"العربية", "فرض الضرائب على الضحك: سجلات ضريبة النكتة", "خطة عبقرية", "خزينة الملك", "سعادة الشعب", "مغزى القصة هو: لا تستهن أبداً بقوة الضحك الجيد وكن دائماً حذراً من الأفكار السيئة.", true},
		{"עברית", "מיסוי הצחוק: כרוניקות מס הבדיחה", "תוכנית גאונית", "אוצר המלך", "אושר העם", "המוסר של הסיפור הוא: לעולם אל תזלזל בכוח של צחוק טוב ותמיד היזהר מרעיונות רעים.", true},
		{"English", title, "a brilliant plan", "King's Treasury", "People's happiness", moral, false},
	} {
		chooseRouteComposition(t, r, "Typography language", example.language)
		article := routeCompositionAccess(t, r, ui.RoleArticle, example.title)
		link := routeCompositionAccess(t, r, ui.RoleLink, example.link)
		r.Scroll(ui.Point{X: 147, Y: 400}, 0, 5000)
		head := routeCompositionAccess(t, r, ui.RoleColumnHeader, example.left)
		end := routeCompositionAccess(t, r, ui.RoleColumnHeader, example.right)
		if (head.Bounds.X > end.Bounds.X) != example.rtl || !r.HasText(example.ending) || !link.Focusable || article.Bounds.W > 294 {
			t.Fatalf("%q article lost mirrored columns, ending or inline link: article=%v, left=%v, right=%v", example.language, article.Bounds, head.Bounds, end.Bounds)
		}
		r.Scroll(ui.Point{X: 147, Y: 400}, 0, -5000)
		if example.language == "العربية" {
			popupCompositionSnapshot(t, r, "typography-article-arabic-dark-narrow")
		}
	}
}
