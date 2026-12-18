// Package typeahead connects a keyboard-navigable list to the native input
// method while keeping its search prefix out of the accessible text value.
package typeahead

import "github.com/egoist/mygo/ui"

type Client struct {
	Commit            func(string)
	IgnoreComposition bool
	marked            string
	cursor            ui.TextInputRange
}

// Attach lets the input method read marked text while leaving the element's
// own accessible value and selection intact. MyGo reads both from a
// TextInputClient by default unless the element has an Access callback.
func Attach(element ui.Element, client *Client) ui.Element {
	return element.TextInputClient(client).Access(keepElementAccess)
}

// MyGo keeps the native accessibility node type internal.
func keepElementAccess[T any](*T) {}

func (c *Client) TextForRange(r ui.TextInputRange) (string, ui.TextInputRange) {
	n := ui.UTF16Len(c.marked)
	r.Start = max(0, min(r.Start, n))
	r.End = max(r.Start, min(r.End, n))
	return c.marked[ui.UTF16ByteOffset(c.marked, r.Start):ui.UTF16ByteOffset(c.marked, r.End)], r
}

func (c *Client) Selection() ui.TextInputSelection {
	return ui.TextInputSelection{Range: c.cursor}
}

func (c *Client) MarkedRange() (ui.TextInputRange, bool) {
	return ui.TextInputRange{End: ui.UTF16Len(c.marked)}, c.marked != ""
}

func (c *Client) ReplaceText(_ *ui.TextInputRange, text string) {
	composed := c.marked != ""
	c.marked, c.cursor = "", ui.TextInputRange{}
	if text != "" && c.Commit != nil && !(composed && c.IgnoreComposition) {
		c.Commit(text)
	}
}

func (c *Client) SetMarkedText(_ *ui.TextInputRange, text string, selection ui.TextInputRange) {
	c.marked, c.cursor = text, selection
}

func (c *Client) UnmarkText() { c.ReplaceText(nil, c.marked) }

func (*Client) BoundsForRange(ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	return ui.Rect{}, ui.TextInputRange{}, false
}

func (*Client) IndexForPoint(ui.Point) (int, bool) { return 0, false }
