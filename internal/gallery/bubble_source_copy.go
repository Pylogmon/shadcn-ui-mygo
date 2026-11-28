package gallery

// Message text from the pinned MIT-licensed Bubble guide and Create examples.
const (
	bubbleCollapseText = `The accessibility review found two focus states that were visually too subtle in dark mode.

I checked the dialog, menu, and drawer paths because each one renders focusable controls inside a layered surface.

The dialog and drawer are fine. The menu needs the hover and focus tokens split so keyboard focus stays visible when the pointer is not involved.

I also recommend keeping the change in the style file instead of the primitive so the other themes can choose their own focus treatment later.`
	bubbleMarkdownGhost = "Ghost bubbles work for assistant text, **markdown**, and other content that should not be framed.\n" +
		"\n" +
		"This is perfect for assistant messages that should not have a frame and can take the full width of the container. You can also render `code` in it.\n" +
		"\n" +
		"Ghost bubbles are full width and can take the full width of the container.\n"
	bubbleCreateGhost = `Ghost bubbles work for assistant text and other content that should not be framed.

This is perfect for assistant messages that should not have a frame and can take the full width of the container.

Ghost bubbles are full width and can take the full width of the container.
`
	bubbleCreateCollapseGhost = `Ghost bubbles work for assistant text and other content that should not be framed.

This is perfect for assistant messages that should not have a frame and can take the full width of the container.

Use this for content that needs the whole row.`
)
