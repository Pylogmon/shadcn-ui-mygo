# Menu content geometry and selection

`overlay.MenuItem` is shared by styled desktop menus, context menus and menubars. `Inset` changes a row's logical start padding from 8 to 32 pixels; `GroupInset` independently changes the group caption introduced by that item. These values follow the pinned Vega `px-2` and `data-inset:pl-8` source and mirror with the current direction. Defaults remain 8 pixels.

Checkbox and radio rows reserve logical end padding 32 pixels. The selected state uses a decorative 16-pixel shared Check SVG at logical end 8 pixels. An independent `Icon` stays at the start of the row, including checked and radio rows. NativeOS menu presentation ignores visual inset flags and uses its platform images/state rendering.

Styled desktop action rows close after activation. Checkbox and radio rows remain open by default, following Base UI 1.6.0 `closeOnClick=false`. `CloseOnSelect *bool` can override an individual row. `MenuContentProps.KeepOpenOnSelect` (and corresponding Menu/Menubar props) takes priority over any request to close. `desktop.Select` explicitly closes its internal radio-backed options when it commits a value.

Keyboard navigation and typeahead reveal the highlighted row once. Pointer hover and clicks update the highlight without requesting a reveal, so long menus and `desktop.Select` preserve manual scrolling even when the previous highlight is offscreen.

NativeOS menus and legacy `overlay.InWindow*` menus retain MyGo's menu-selection tracking; `CloseOnSelect` does not override that lifecycle. Legacy styled rows share the inset and indicator geometry. Business actions should update application-owned data through the current callback. Persist models and public handles; never retain a frame Context or Element.

The source defaults and originals are recorded in `pkg/desktop/testdata/shadcn-menu/close-on-click/manifest.json`. This API adds no font dependency.

`desktop.MenuProps.Width` sets the styled root panel width. With `Width` unset, `MinWidth` raises the default for that root. Standard `ContextMenu` panels measure their content, starting at 144 DIPs. Standard `DropdownMenu` panels use the trigger's width in native window DIPs, starting at 128 DIPs. `desktop.Menu` and custom `ItemContent` default to 192 DIPs. [Pinned Vega styles](../pkg/desktop/testdata/shadcn-menu/shadcn/style-vega.css) · [Pinned Base Dropdown wrapper](../pkg/desktop/testdata/shadcn-menu/shadcn/base/dropdown-menu.tsx)

A positive `MenuItem.SubmenuWidth` sets the width of its direct child panel. Standard Context and Dropdown submenus measure their own rows, starting at 128 and 96 DIPs respectively. Standard Menubar submenus measure from 128 DIPs when the shared width is unset. Generic menus and custom renderers use the styled root width as their submenu fallback. Nested panels have a logical 4-DIP gap, and retiring panels reserve their maximum width during exit. The standard backend updates dimensions in the same Flyout. Custom content and callback changes still use the caller's `Revision`. The OS controls the dimensions of system menus.

On `desktop.ContextMenu`, a touch press held by the target opens the Flyout after 500 ms. It anchors to a 10-DIP square at the original contact point. Release, cancellation, or movement greater than 10 DIPs on either axis cancels a pending hold. The gesture reads MyGo's captured press state and preserves the target's input callbacks. MyGo still governs primary click delivery if the platform sends the release back to the target. System context menus follow the operating system's gestures. [Base UI 1.6.0 context trigger](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/context-menu/trigger/ContextMenuTrigger.tsx#L107-L143)
