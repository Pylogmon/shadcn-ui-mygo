# Independent disclosure composition

`display.CollapsibleRoot` separates a native disclosure's trigger from its
content. Both live in the current window; no popup or separate window is needed.
Pass an open pointer to bind it to application state. Passing `nil` lets
`CollapsibleRoot` and `CollapsibleWith` keep their own open state. Set
`DefaultOpen` to start open the first time this state is created. [Pinned Base UI Collapsible defaults](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/collapsible/root/CollapsibleRoot.tsx#L20-L37)

```go
display.CollapsibleRoot(c, &model.Expanded, display.CollapsibleRootProps{
    Label: "Radius settings",
}, func(s *display.CollapsibleScope) {
    ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
        ui.Grid(c).Grow(1).Columns(2).Gap(8).Children(func() {
            control.Input(c.Key("x"), &model.X, control.InputProps{Label: "Radius X"})
            control.Input(c.Key("y"), &model.Y, control.InputProps{Label: "Radius Y"})
            parts := s.Content(c, display.CollapsibleContentProps{MountClosed: true}, func(child *ui.Context) {
                control.Input(child, &model.DetailX, control.InputProps{Label: "Detail X"})
                control.Input(child, &model.DetailY, control.InputProps{Label: "Detail Y"})
            })
            parts.Root.ColumnSpan(2)
            parts.Content.Grid().Columns(2).Gap(8)
        })
        s.Trigger(c, display.CollapsibleTriggerProps{
            Label: "Expand radius settings",
            Style: func(tr ui.Element) {
                control.StyleButton(c, tr, "", control.ButtonProps{
                    Variant: control.Outline, Size: control.IconSmall,
                })
            },
        }, func(child *ui.Context) {
            material.Icon(child, outlined.UnfoldMore(), material.Props{Size: 16})
        })
    })
})
```

The two ordinary editors are outside the disclosure button. Content can be
declared before Trigger and inside a different native grid or column. It returns
the actual clipping `Root` and inner `Content`: apply grid span/width/alignment
to Root and padding/gap to Content, whose natural height drives the animation.
New content has no imposed padding. The legacy `CollapsibleWith` retains its
existing trigger-then-panel layout and 16-DIP bottom padding.

Each Root declares one Trigger and at most one Content. Scope methods are valid
only during that Root callback; retaining one and calling it later panics. The
Root clears its temporary Context, Element, native parts and builder references
before returning. Content executes once at the end of the same current build,
after native trigger input. It does not queue a handler for a later frame.

The actual children keep the declaration's scoped native Theme, font roles, menu
profile and direction while inheriting ordinary ancestor font, size and color.
The hidden theme reentry helper occupies no layout/AX space and is not a text
ancestor of those children. Content must use the Context passed to its builder.
Input binding, keyboard activation, expanded state and 200ms reversible progress
come from public MyGo CollapsibleBase. `Open` and `Progress` can build decorative
icons; the default chevron is a fixed 16-DIP SVG shared with Select.

Set `OnBeforeOpenChange` on `CollapsibleRoot` or `CollapsibleWith` to decide
whether to accept a trigger's proposed state. For example,
`func(nextOpen bool) bool { return nextOpen || !model.Dirty }` allows opening
and keeps the panel open while its draft has unsaved changes. Accepted changes
update the bound value and apply the panel state before calling
`OnOpenChange`. Returning false preserves the current animation target, mounted
content and expanded state. Programmatic updates to the bound value apply
directly. [Pinned Base UI Collapsible change handler](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/collapsible/root/useCollapsibleRoot.ts#L26-L36)

Disabled triggers stay in Tab order and are announced as unavailable. Enter,
Space, primary clicks and accessibility activation leave their state intact.
The trigger owns the action. Its visual label can contain text or icons.
[Pinned Base UI Collapsible trigger](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/collapsible/trigger/CollapsibleTrigger.tsx#L29-L52)

By default, an initially closed panel first builds when opened. Root
`KeepMounted` retains it after that first opening. Set `MountClosed` on
`CollapsibleContentProps` or `CollapsibleProps` to build the panel from the first
frame and retain it through every close, as Base UI's panel `keepMounted` does.
Both retention options preserve editor selection and local state. The Gallery's
Radius settings example uses `MountClosed` for the extra editors.
[Pinned Base UI Collapsible panel](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/collapsible/panel/CollapsiblePanel.tsx#L23-L30)

Closing immediately excludes content from input and accessibility, restores
trigger focus when the panel owned it, and retains pixels until height exit
completes. Both entry points hide the fully closed panel from layout and preserve
retained state.
This removes the closed grid row or the gap next to a legacy trigger. Reduced
motion converges immediately. Gate explicit `Focus` and `AutoFocus` calls on
the open state of their panel.

The initial zero-height clip can prevent a Draw callback from publishing natural
height. Both the new Root and legacy Accordion/Collapsible panel now seed that
measurement from the inner element's public previous-frame LayoutBounds, so a
first lazy opening has an actual intermediate height rather than appearing only
after the 200ms animation completes. Draw continues tracking later size changes.

`AccordionProps.StyleItem` is a synchronous current-build style callback receiving
`AccordionItemParts{Key,Open,Root,Trigger,Content}`. Content is the actual inner
panel, invalid while not mounted. It allows a single outer border, explicit
trigger/panel padding or per-item open color. Do not retain Parts or callbacks
in a model.

Set `AccordionProps.MountClosed` to build and retain all panels from the first
frame. An item can override that setting with `AccordionItem.MountClosed`, a
pointer to `true` or `false`. A `nil` item value inherits the root setting.
`AccordionItem.KeepMounted` still supports retention that starts after the
item first opens. [Pinned Base UI Accordion panel](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/accordion/panel/AccordionPanel.tsx#L26-L50)

An accepted change updates the whole open set before custom headers, panels,
or `StyleItem` run. When a single-mode accordion switches items, both sections
use that same set in the build that calls `OnChange`. [Pinned Base UI item state](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/accordion/item/AccordionItem.tsx#L42-L83)

`AccordionItem.Trigger` builds the visible label inside one native disclosure.
The disclosure owns the accessible name from `Title` and receives pointer and
keyboard input. Put independent actions inside the panel or beside the accordion.

Set `AccordionProps.TabOnly` to follow Base UI 1.6.0. Tab and Shift+Tab traverse
headers and open panel controls in document order. Disabled headers are also
focusable and announced as unavailable. Activation leaves them unchanged. The
default Go mode adds Up/Down/Home/End shortcuts for enabled headers and supports
`Loop` at the ends. [Pinned Base UI root](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/accordion/root/AccordionRoot.tsx#L195-L224) · [Pinned Base UI trigger](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/accordion/trigger/AccordionTrigger.tsx#L30-L37)

The default chevron points up as soon as an item expands and down as soon as it
collapses. The panel animates its measured height over 200 ms using the pinned
CSS ease-out curve. Reversing an unfinished animation starts at the current
height. Reduced motion settles at the accepted height immediately.
[Pinned shadcn Accordion wrapper](../pkg/display/testdata/shadcn-disclosure/accordion.tsx) · [Pinned timing utilities](https://github.com/Wombosvideo/tw-animate-css/blob/v1.4.0/src/tw-animate.css#L180-L185)

Accordion follows the eight profiles in `theme.Tokens.Style` for its trigger,
panel padding, type size and chevron. Maia, Luma, Mira, and Rhea draw a border
around the group and tint expanded items. `Bordered` gives each item its own
outline with at least 16 DIPs of horizontal padding. `StyleItem` can override
the resulting part styles. Restyling keeps the current open items and native
editor selection. [Eight fixed style profiles](../pkg/display/testdata/shadcn-disclosure/style-metrics.json)

Set `AccordionProps.DefaultOpenKeys` to give the Accordion its own selection.
It reads the keys once when the component mounts. Use `[]string{}` to start
with everything closed. Selection follows stable item keys, including when
an item is temporarily absent. `OpenKeys` binds the whole selection to the
caller and takes precedence over defaults and item `Open` pointers. Single
mode displays the first supplied key. With both root options omitted, each
item uses its own `Open` pointer, and a nil item pointer omits that item.
[Pinned Base UI Accordion defaults](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/accordion/root/AccordionRoot.tsx#L53-L69)

`AccordionProps.OnBeforeChange` receives the full proposed open set. In single
mode, opening another item proposes that item alone. In multiple mode, the
proposal includes the other open items. Root selections keep the supplied
order and append newly opened items. Per-item bindings report item order.
Returning false keeps the current set and its drafts. `OnChange` receives
the committed set after an accepted user action. [Pinned Base UI Accordion change handler](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/accordion/root/AccordionRoot.tsx#L70-L98)

The Gallery source recipes are documented in
[Disclosure examples](../examples/disclosure-composition/README.md). Original
wrappers, license and Vega reference are pinned in
[`testdata/shadcn-disclosure`](../pkg/display/testdata/shadcn-disclosure/README.md).
The native layout/state bridge is a Go adaptation rather than a DOM alias.
Headless native tests do not replace real platform, screen-reader or input-method
acceptance.
