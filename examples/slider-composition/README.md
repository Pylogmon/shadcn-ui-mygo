# Slider source compositions

Gallery's Forms & controls page offers **Slider configuration** with all seven
docs examples and six Create sections from shadcn/ui revision
`8ab27715521cbd4f87ae6886cd989cbb678f6de7`. The thirteen configurations retain
separate application drafts; [`source-map.json`](source-map.json) records the
nine original files, SHA-256 values, Git blobs, byte lengths and fixed URLs.

| Configuration | Source values and composition |
| --- | --- |
| Basic (docs) | One thumb at75, maximum100, step1 and320-DIP preview maximum |
| Range (docs) | Two independent endpoints25/50 and step5 |
| Multiple thumbs (docs) | Three native thumbs10/20/70 and step10 |
| Vertical pair (docs) | Independent50/25 values,160-DIP tracks and24-DIP gap, centered row |
| Controlled temperature (docs) | Visible Temperature label, joined0.3/0.7 readout,0–1 domain and0.1 step |
| Disabled (docs) | Actual disabled thumb at50; pointer and keyboard cannot change it |
| RTL slider | Value75, native reversed horizontal geometry and source Arabic/Hebrew/English directions |
| Create: Basic | Value50 rather than the docs'75; available native card width |
| Create: Range | Independent25/50 endpoints and step5 |
| Create: Multiple thumbs | Independent10/20/70 values and step10 |
| Create: Vertical pair | Independent50/25 values,160-DIP height and24-DIP gap |
| Create: Controlled temperature | Its own0.3/0.7 values, label, readout and fractional domain |
| Create: Disabled | Its own disabled value50 |

These are existing public `control.Slider`, `RangeSlider` and `SliderValues`
controls. The actual native focusable thumbs expose numeric ranges, steps,
orientation and disabled state; they handle keyboard and captured pointer
input. Range values remain ordered. The example does not add a submit, save or
network action where the source only edits local numbers.

Pass `DefaultValues` with a nil binding to let a slider own its values.
`Slider` takes one default value, `RangeSlider` takes two with both bindings
nil, and `SliderValues` takes a list. The component copies and normalizes the
defaults on mount. A bound slider reads its values from the caller. Empty
defaults and incomplete range bindings produce an inert track. [Pinned Base UI default value](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/root/SliderRoot.tsx#L119-L124)

Set `LargeStep` to a positive finite increment for Page Up, Page Down and
Shift+arrows. The default Go increment is the larger of the ordinary step and
one tenth of the range. Thumb limits and ordinary snapping apply to each edit.
The Gallery uses the pinned Base UI increment of 10, including for the
fractional Temperature examples. [Pinned Base UI keyboard handling](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/thumb/SliderThumb.tsx#L343-L403)

Set `Locale` or `Format` to localize each thumb's accessible value text.
`Format` accepts `i18n.NumberOptions` and uses the window's format locale
when `Locale` is empty. `FormatValue` takes precedence when supplied. Native
assistive technology receives the numeric value, step and the limits that
Home and End can reach on each thumb. For example, a neighboring thumb at 95
with a gap of 10 and step of 10 leaves 80 as the last reachable step for the
lower thumb on a scale starting at zero. Limits update as neighboring thumbs
move.
[Pinned Base UI accessible value text](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/thumb/SliderThumb.tsx#L285-L307)

`OnValueChange` reports applied edits as the user drags or uses the keyboard.
`OnValueCommitted` reports the last accepted pointer edit on release and reports
each accepted keyboard edit immediately. Both callbacks run during the current
build and receive an independent `SliderChange` snapshot with the ordered
values, thumb index and reason. [Pinned Base UI Slider callbacks](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/root/SliderRoot.tsx#L531-L567)

`OnBeforeValueChange` can reject a proposed edit and consult application state.
A touch tap proposes an edit when the native release confirms it. Pointer cancellation restores the
values from before the press, reports a `SliderChangeCancel` update if the
values changed, and leaves the gesture uncommitted. External normalization
updates the binding directly.

Pressing the track moves the nearest thumb. Grabbing a thumb preserves the
distance between the pointer and the thumb center while dragging, including in
RTL and vertical layouts. A track press that is equally close to two thumbs
selects the later thumb in value order. On overlap, the last focused thumb
stays in front. Grabbing a stack at the maximum picks its first thumb so it
can be dragged back down the track. [Pinned Base UI pointer handling](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/control/SliderControl.tsx#L163-L213)

A finger drag along the track adjusts the slider even inside a scroll view.
A perpendicular gesture pans the surrounding scroll view when that axis can
scroll. Releasing a captured drag outside the track still commits once. A canceled
touch restores the starting values.

The track and thumb follow the eight profiles in `theme.Tokens.Style`. For
example, Luma uses a 24 × 16 DIP horizontal thumb and a 16 × 24 DIP vertical
thumb. Sera uses a 2 DIP track and a square thumb filled with `Primary`.
Nova, Lyra, and Mira extend the grab area around their compact thumbs. Live
style changes preserve the focused thumb and an active drag continues from
the current pointer position.

The Vega thumb ring grows to 4 DIPs on pointer hover or keyboard focus over
150 ms. Rhea uses 200 ms, and Maia and Sera show the ring immediately.
Reversing an animated ring starts from the current appearance and shortens
the remaining duration. Reduced motion applies the final ring immediately.
[Eight fixed style profiles](../../pkg/control/testdata/shadcn-slider/style-metrics.json)

`ThumbAlignment` defaults to `SliderThumbInset`, which keeps the whole thumb
inside the track at both ends. Set `SliderThumbCenter` to place the thumb's
center directly on each endpoint. Both modes support horizontal, RTL and
vertical layouts. [Pinned Base UI thumb alignment](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/root/SliderRoot.tsx#L508-L515)

Set `ThumbCollision` to control what happens as dragged thumbs meet.

- `SliderThumbStop` keeps the current thumb between its neighbors. This is the
  zero value for existing Go callers.
- `SliderThumbPush` moves neighbors out of the way, keeping the minimum gap and
  the positions reached by pushed thumbs when the pointer reverses. The Gallery
  uses this mode to match the pinned Base UI default.
- `SliderThumbSwap` hands the drag and focus to the adjacent thumb when the
  pointer reaches it. `ThumbIDs`, labels and values remain in ordered slots.
  Rejection keeps the current drag slot and cancellation restores the starting
  values and thumb focus.

Keyboard edits stay within the focused thumb's available range in all modes.
[Pinned Base UI collision rules](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/slider/utils/resolveThumbCollision.ts#L33-L159)

Disabled styling applies one half-opacity layer to both track and thumb. The
fixed source Control uses `data-disabled:opacity-50`; Base UI1.6.0 renders the
visible Thumb as a div, so its `disabled:opacity-50` class does not add a second
layer. The real disabled native range input is hidden inside it. The native kit
keeps disabled input while avoiding additional default dimming on the root or
thumb. One existing Slider test now checks actual high-contrast pixels255→128
for explicit and inherited disabled states, along with rejected native input.
The source style and fixed Base UI behavior references are also recorded in the
source map.

The source's controlled readout joins decimal values with a comma and space.
Its display rounds native binary step noise to the declared tenth, without
modifying application numeric storage. Temperature retains its visible label
and group LabelledBy relation. The bare source examples supply no visible
labels; native-only accessible names identify Slider and the two vertical
sliders. The RTL source translations have no visible strings, so its language
selector changes direction without fabricating translations.

Docs explicitly use `max-w-xs`, represented by320 DIPs and shrinking with the
parent. Create supplies no explicit CSS width and fills its available native
card. Its vertical pair retains intrinsic width and is centered by the preview;
the docs row also centers the pair in its320-DIP maximum. Fixed height `h-40`,
gap6, controlled gap3 and label/readout gap2 map to160,24,12 and8 DIPs. Platform
font metrics and normal theme tokens remain native. No font, icon font, image
asset, dependency or runtime network loader is introduced.

Application state holds only values, strings, booleans and change counters.
Native Elements, Contexts and frame callbacks are constructed for each current
view and never retained. Selector menus follow the Gallery Flyout/Native
setting. Source drafts survive configuration/style changes and page hide/return.

`TestSliderCompositionsSourceWorkflow` is one real native-input flow covering
pointer and keyboard edits, ordered range limits, three-thumb identity,
disabled input, vertical height/gap and edits, controlled readout, RTL/narrow
geometry and independent drafts. Set
`GALLERY_SLIDER_COMPOSITION_SNAPSHOT_DIR` to export four representative software
PNGs. The injected selector Backend and these images do not establish actual
OS menu tracking, screen readers, IME, multi-display behavior, all fonts or the
complete platform/visual matrix.
