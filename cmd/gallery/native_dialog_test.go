//go:build gallery_native_e2e

package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	_ "github.com/egoist/mygo/plugins/automation"
)

const nativeDialogChild = "SHADCN_GALLERY_NATIVE_DIALOG_CHILD"

func TestMain(m *testing.M) {
	if os.Getenv(nativeDialogChild) == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestNativeGalleryDialog(t *testing.T) {
	driver := launchNativeGallery(t)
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
	tree = driver.tree(t)
	if tree.find("dialog", title).ID != "" || tree.Focus != trigger.ID {
		t.Fatal("Escape did not dismiss the dialog and return focus to its opener")
	}
	driver.keys(t, "Enter")
	if value := driver.tree(t).find("textField", "Name").Value; value != draft {
		t.Fatalf("the reopened dialog contains %q, want the draft %q", value, draft)
	}
}

type nativeGalleryDriver struct {
	conn   net.Conn
	send   *json.Encoder
	read   *json.Decoder
	window int
}

func launchNativeGallery(t *testing.T) *nativeGalleryDriver {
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
	child := exec.CommandContext(ctx, exe, "-lang", "en", "-dark", "-page", "overlays")
	child.Env = append(os.Environ(), nativeDialogChild+"=1", "MYGO_AUTOMATION="+socket)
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
	stop := time.Now().Add(20 * time.Second)
	for {
		var result struct {
			Windows []struct {
				ID      int
				Visible bool
				Title   string
				Kind    string
			}
		}
		d.call(t, "windows", nil, &result)
		for _, window := range result.Windows {
			if window.Visible && window.Title == "shadcn/ui — Native Go" && window.Kind == "content" {
				d.window = window.ID
				d.idle(t)
				return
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
}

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
