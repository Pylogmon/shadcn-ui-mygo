//go:build gallery_native_e2e

package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	"github.com/pylogmon/shadcn-ui-mygo/internal/gallery"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const nativeGalleryAppData = "SHADCN_GALLERY_TEST_APP_DATA"

func TestMain(m *testing.M) {
	if appData := os.Getenv(nativeGalleryAppData); appData != "" {
		mygo.App.SetPath(mygo.PathAppData, appData)
		if os.Getenv(nativeAppearanceMenu) == "1" {
			installNativeAppearanceMenu()
		}
		main()
		return
	}
	os.Exit(m.Run())
}

func TestNativeGalleryDialog(t *testing.T) {
	driver := launchNativeGallery(t, t.TempDir(), "-dark", "-page", "overlays")
	driver.waitForWindow(t)

	const title = "Edit profile"
	trigger := driver.tree(t).find("button", title)
	if trigger.ID == "" || slices.Contains(trigger.States, "offscreen") {
		t.Fatalf("could not find the visible %q button", title)
	}
	driver.call(t, "act", map[string]any{"window": driver.window, "id": trigger.ID, "action": "focus"}, nil)
	driver.keys(t, "Enter")
	tree := driver.tree(t)
	name := tree.find("textField", "Name")
	if tree.find("dialog", title).ID == "" || name.ID == "" || tree.Focus != name.ID {
		t.Fatal("Enter did not open the profile dialog and focus its Name field")
	}

	driver.keys(t, "Tab")
	tree = driver.tree(t)
	if email := tree.find("textField", "Email"); email.ID == "" || tree.Focus != email.ID {
		t.Fatal("Tab did not move focus to Email inside the dialog")
	}
	driver.keys(t, "Shift+Tab", "CmdOrCtrl+A")
	const draft = "Gallery verification"
	driver.input(t, map[string]string{"type": "text", "text": draft})
	if value := driver.tree(t).find("textField", "Name").Value; value != draft {
		t.Fatalf("the Name field contains %q after keyboard editing, want %q", value, draft)
	}

	driver.keys(t, "Escape")
	if tree, ok := driver.waitForTree(t, func(tree nativeGalleryTree) bool {
		return tree.find("dialog", title).ID == "" && tree.Focus == trigger.ID
	}); !ok {
		t.Fatalf("Escape did not dismiss the dialog and return focus to its opener (dialog visible: %t, focus: %q, opener: %q)",
			tree.find("dialog", title).ID != "", tree.Focus, trigger.ID)
	}
	driver.keys(t, "Enter")
	if value := driver.tree(t).find("textField", "Name").Value; value != draft {
		t.Fatalf("the reopened dialog contains %q, want the draft %q", value, draft)
	}
}

func TestNativeGalleryPreferences(t *testing.T) {
	preset := gallery.DefaultPreset()
	preset.Appearance = theme.LightMode
	appData, path := writeNativeGalleryPreset(t, preset)

	check := func(t *testing.T, d *nativeGalleryDriver, want string) {
		t.Helper()
		if got := d.tree(t).find("comboBox", "Appearance").Value; got != want {
			t.Fatalf("Gallery appearance is %q, want %q", got, want)
		}
	}
	if !t.Run("change theme", func(t *testing.T) {
		d := launchNativeGallery(t, appData)
		d.waitForWindow(t)
		check(t, d, "Light")
		button := d.tree(t).find("button", "Toggle theme")
		if button.ID == "" || slices.Contains(button.States, "offscreen") {
			t.Fatal("theme toggle is missing from the native window")
		}
		d.call(t, "act", map[string]any{"window": d.window, "id": button.ID, "action": "press"}, nil)
		d.idle(t)
		check(t, d, "Dark")
		saved, err := readGalleryState(path)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Config.Appearance != theme.DarkMode {
			t.Fatalf("saved appearance is %q, want dark", saved.Config.Appearance)
		}
	}) {
		return
	}
	t.Run("restart", func(t *testing.T) {
		d := launchNativeGallery(t, appData)
		d.waitForWindow(t)
		check(t, d, "Dark")
	})
}

func TestNativeGalleryLinuxSelectClick(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("GTK flyout gesture")
	}
	d := launchNativeGallery(t, t.TempDir())
	d.waitForWindow(t)
	parent := d.window
	trigger := d.tree(t).find("comboBox", "Appearance")
	if trigger.ID == "" || slices.Contains(trigger.States, "offscreen") {
		t.Fatal("Appearance selector is missing from the native window")
	}
	sendPointer := func(kind string, target nativeGalleryNode) {
		bounds := target.Bounds
		d.call(t, "input", map[string]any{"window": d.window, "events": []map[string]any{{
			"type": kind, "x": bounds.X + bounds.Width/2, "y": bounds.Y + bounds.Height/2,
		}}}, nil)
	}
	isFlyout := func(w nativeGalleryWindow) bool { return w.Visible && w.Kind == "content" && w.ID != parent }
	sendPointer("pointerDown", trigger)
	d.idle(t)
	if slices.ContainsFunc(d.windows(t), isFlyout) {
		t.Fatal("selector opened while the mouse button was still held")
	}
	sendPointer("pointerUp", trigger)
	d.window = d.findWindow(t, isFlyout)
	const choice = "Light"
	tree, ok := d.waitForTree(t, func(tree nativeGalleryTree) bool { return tree.find("listItem", choice).ID != "" })
	if !ok {
		t.Fatalf("the opened listbox is missing the %q option", choice)
	}
	sendPointer("click", tree.find("listItem", choice))
	d.window = parent
	if _, ok := d.waitForTree(t, func(tree nativeGalleryTree) bool {
		selected := tree.find("comboBox", "Appearance")
		return selected.Value == choice && !slices.Contains(selected.States, "expanded")
	}); !ok {
		t.Fatalf("clicking %q did not select it and close the listbox", choice)
	}
}

func writeNativeGalleryPreset(t *testing.T, preset gallery.Preset) (appData, path string) {
	t.Helper()
	appData = t.TempDir()
	path = filepath.Join(appData, "shadcn-ui-mygo", "gallery.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(preset.JSON()), 0o600); err != nil {
		t.Fatal(err)
	}
	return appData, path
}

func TestNativeGalleryPopover(t *testing.T) {
	d := launchNativeGallery(t, t.TempDir(), "-dark", "-page", "overlays")
	d.waitForWindow(t)
	parent := d.window
	trigger := d.tree(t).find("button", "Popover")
	if trigger.ID == "" || slices.Contains(trigger.States, "offscreen") {
		t.Fatal("Popover button is missing from the native window")
	}
	open := func() {
		t.Helper()
		d.keys(t, "Enter")
		d.window = d.findWindow(t, func(w nativeGalleryWindow) bool {
			return w.Visible && w.Kind == "content" && w.ID != parent
		})
		d.idle(t)
	}
	d.call(t, "act", map[string]any{"window": parent, "id": trigger.ID, "action": "focus"}, nil)
	open()

	field := d.tree(t).find("textField", "Layer name")
	if field.ID == "" || field.Value != "Sofia Davis" {
		t.Fatalf("unexpected Layer name in the separate popover window: %+v", field)
	}
	d.call(t, "act", map[string]any{"window": d.window, "id": field.ID, "action": "focus"}, nil)
	d.keys(t, "CmdOrCtrl+A")
	const draft = "Layer edited in the popover"
	d.input(t, map[string]string{"type": "text", "text": draft})
	if got := d.tree(t).find("textField", "Layer name").Value; got != draft {
		t.Fatalf("popover text is %q, want %q", got, draft)
	}

	child := d.window
	d.call(t, "input", map[string]any{"window": child, "events": []map[string]string{{"type": "key", "key": "Escape"}}}, nil)
	d.window = parent
	deadline := time.Now().Add(10 * time.Second)
	for {
		windows := d.windows(t)
		closed := !slices.ContainsFunc(windows, func(w nativeGalleryWindow) bool { return w.ID == child })
		focus := d.tree(t).Focus
		if closed && focus == trigger.ID {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Escape did not close the popover and restore focus: window closed=%t focus=%q opener=%q", closed, focus, trigger.ID)
		}
		time.Sleep(50 * time.Millisecond)
	}
	open()
	if got := d.tree(t).find("textField", "Layer name").Value; got != draft {
		t.Fatalf("reopened popover text is %q, want %q", got, draft)
	}
}

type nativeGalleryDriver struct {
	conn   net.Conn
	send   *json.Encoder
	read   *json.Decoder
	window int
}

func launchNativeGallery(t *testing.T, appData string, args ...string) *nativeGalleryDriver {
	t.Helper()
	// A short directory name keeps the socket within the Unix path limit.
	dir, err := os.MkdirTemp("", "gallery-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "e2e.sock")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	child := exec.CommandContext(ctx, exe, append([]string{"-lang", "en"}, args...)...)
	child.Env = append(os.Environ(), nativeGalleryAppData+"="+appData, "MYGO_AUTOMATION="+socket)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = child.Wait()
	})
	stop := time.Now().Add(20 * time.Second)
	for {
		conn, err := net.DialTimeout("unix", socket, 200*time.Millisecond)
		if err == nil {
			t.Cleanup(func() { _ = conn.Close() })
			return &nativeGalleryDriver{conn: conn, send: json.NewEncoder(conn), read: json.NewDecoder(conn)}
		}
		if time.Now().After(stop) {
			t.Fatalf("Gallery automation socket did not open: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (d *nativeGalleryDriver) waitForWindow(t *testing.T) {
	t.Helper()
	d.window = d.findWindow(t, func(w nativeGalleryWindow) bool {
		return w.Visible && w.Title == "shadcn/ui — Native Go" && w.Kind == "content"
	})
	d.idle(t)
}

type nativeGalleryWindow struct {
	ID            int
	Visible       bool
	Title, Kind   string
	ContentBounds nativeGalleryRect
}

func (d *nativeGalleryDriver) windows(t *testing.T) []nativeGalleryWindow {
	t.Helper()
	var result struct{ Windows []nativeGalleryWindow }
	d.call(t, "windows", nil, &result)
	return result.Windows
}

func (d *nativeGalleryDriver) findWindow(t *testing.T, match func(nativeGalleryWindow) bool) int {
	t.Helper()
	stop := time.Now().Add(20 * time.Second)
	for {
		for _, window := range d.windows(t) {
			if match(window) {
				return window.ID
			}
		}
		if time.Now().After(stop) {
			t.Fatal("Gallery did not open a visible native window")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

type nativeGalleryNode struct {
	ID, Role, Label, Value string
	States                 []string
	Bounds                 nativeGalleryRect
}

type nativeGalleryRect struct{ X, Y, Width, Height float64 }

type nativeGalleryTree struct {
	Focus string
	Nodes []nativeGalleryNode
}

func (tree nativeGalleryTree) find(role, label string) nativeGalleryNode {
	for _, node := range tree.Nodes {
		if node.Role == role && node.Label == label && !slices.Contains(node.States, "hidden") {
			return node
		}
	}
	return nativeGalleryNode{}
}

func (d *nativeGalleryDriver) tree(t *testing.T) nativeGalleryTree {
	t.Helper()
	var result nativeGalleryTree
	d.call(t, "tree", map[string]int{"window": d.window}, &result)
	return result
}

// A window can be idle before a posted callback or the next animation frame.
// Wait for the effect of the action in the accessibility tree.
func (d *nativeGalleryDriver) waitForTree(t *testing.T, ready func(nativeGalleryTree) bool) (nativeGalleryTree, bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		tree := d.tree(t)
		if ready(tree) {
			return tree, true
		}
		if time.Now().After(deadline) {
			return tree, false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (d *nativeGalleryDriver) keys(t *testing.T, keys ...string) {
	t.Helper()
	var events []map[string]string
	for _, key := range keys {
		events = append(events, map[string]string{"type": "key", "key": key})
	}
	d.input(t, events...)
}

func (d *nativeGalleryDriver) input(t *testing.T, events ...map[string]string) {
	t.Helper()
	d.call(t, "input", map[string]any{"window": d.window, "events": events}, nil)
	d.idle(t)
}

func (d *nativeGalleryDriver) idle(t *testing.T) {
	t.Helper()
	d.call(t, "idle", map[string]int{"window": d.window, "timeout": 7000}, nil)
}

func (d *nativeGalleryDriver) call(t *testing.T, method string, params, result any) {
	t.Helper()
	if err := d.conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	request := map[string]any{"id": method, "method": method}
	if params != nil {
		request["params"] = params
	}
	if err := d.send.Encode(request); err != nil {
		t.Fatalf("send %s: %v", method, err)
	}
	var reply struct {
		Result json.RawMessage
		Error  *struct{ Code, Message string }
	}
	if err := d.read.Decode(&reply); err != nil {
		t.Fatalf("read %s: %v", method, err)
	}
	if reply.Error != nil {
		t.Fatalf("%s: %s: %s", method, reply.Error.Code, reply.Error.Message)
	}
	if result != nil {
		if err := json.Unmarshal(reply.Result, result); err != nil {
			t.Fatalf("decode %s: %v", method, err)
		}
	}
}
