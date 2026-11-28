"""Print component fixture metrics from verified shadcn CSS."""

import hashlib
import json
import re
import sys
from pathlib import Path


repo = Path(__file__).resolve().parents[4]
css_dir = Path(sys.argv[1])
manifest = json.loads((repo / "docs/upstream.json").read_text())
sources = {
    row["path"].rsplit("/", 1)[-1]: row["sha256"]
    for rows in manifest.values()
    if isinstance(rows, list)
    for row in rows
    if isinstance(row, dict)
    and "/styles/style-" in row.get("path", "")
    and "sha256" in row
}


def read_verified(path, expected):
    source = path.read_bytes()
    if hashlib.sha256(source).hexdigest() != expected:
        raise ValueError(f"SHA-256 mismatch for {path}")
    return source.decode()


global_hash = "c5e271374236f23bcfd559ce64aaf6b8641ee7276156c0f803dd9cb24277af12"
globals_css = read_verified(css_dir / "globals.css", global_hash)
radius = {
    key: float(value)
    for key, value in re.findall(r"--radius-([0-9a-z]+): calc\(var\(--radius\) \* ([\d.]+)\)", globals_css)
}
radius.update(lg=1.0, none=0.0)


def button_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-button" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    base = classes("")
    base_radius = re.search(r"\brounded-([0-9a-z]+)", base).group(1)
    icon_size = r"\]:size-([\d.]+)"
    fallback_icon = float(re.search(icon_size, base).group(1)) * 4
    style = {
        "sourceSHA256": digest,
        "ringWidth": int(re.search(r"focus-visible:ring-(?:\[)?(\d+)", base).group(1)),
        "ringAlpha": int(re.search(r"focus-visible:ring-ring/(\d+)", base).group(1)) / 100,
        "sizes": {},
    }
    for key in ("default", "sm", "lg", "icon", "xs", "icon-xs", "icon-sm", "icon-lg"):
        size = classes("-size-" + key)

        def dips(pattern, default=0):
            match = re.search(pattern, size)
            return float(match.group(1)) * 4 if match else default

        cap = re.search(r" rounded-\[min\(var\(--radius-md\),(\d+)px\)\]", " " + size)
        rounded = re.search(r"(?:^| )rounded-([0-9a-z]+) ", size + " ")
        radius_name = rounded.group(1) if rounded else "md" if cap else base_radius
        radius_at_20 = radius[radius_name] * 20
        metrics = {
            "height": dips(r"^(?:h|size)-(\d+)"),
            "icon": dips(icon_size, fallback_icon),
            "radiusAt20": min(radius_at_20, int(cap.group(1))) if cap else radius_at_20,
        }
        if not key.startswith("icon"):
            metrics.update(
                padding=dips(r"(?:^| )px-([\d.]+)"),
                leading=dips(r"has-data-\[icon=inline-start\]:pl-([\d.]+)"),
                gap=dips(r"(?:^| )gap-([\d.]+)"),
            )
        style["sizes"][key] = metrics
    return style


def input_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        found = re.search(rule, source, re.M)
        return found.group(1) if found else ""

    def number(rule, pattern, factor=1):
        found = re.search(pattern, rule)
        return float(found.group(1)) * factor if found else 0

    def rounded(rule):
        found = re.search(r"(?:^| )rounded-([0-9a-z]+)", rule)
        return radius[found.group(1)] if found else 0

    field, textarea, group = [classes(name) for name in ("input", "textarea", "input-group")]
    light = number(field, r"(?:^| )bg-input/(\d+)", .01)
    dark = re.search(r"dark:bg-input/(\d+)", field)
    block = re.search(r"has-data-\[align=block-start\]:rounded-([0-9a-z]+)", group)
    return {
        "sourceSHA256": digest,
        "height": number(field, r"(?:^| )h-(\d+)", 4),
        "paddingX": number(field, r"(?:^| )px-([\d.]+)", 4),
        "paddingY": number(field, r"(?:^| )py-([\d.]+)", 4),
        "textareaPaddingY": number(textarea, r"(?:^| )py-([\d.]+)", 4),
        "radius": rounded(field),
        "textareaRadius": rounded(textarea),
        "groupRadius": rounded(group),
        "blockGroupRadius": radius[block.group(1)] if block else rounded(group),
        "background": light,
        "darkBackground": int(dark.group(1)) / 100 if dark else light,
        "ringWidth": number(field, r"focus-visible:ring-(?:\[)?(\d+)"),
        "ringAlpha": number(field, r"focus-visible:ring-ring/(\d+)", .01),
        "underline": "border-b-input" in field.split(),
        "transparentBorder": "border-transparent" in field.split() and "border-b-input" not in field.split(),
        "disabledFill": "disabled:bg-input/50" in field.split(),
        "shadow": "shadow-xs" in field.split(),
    }


def otp_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-input-otp" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1):
        found = re.search(pattern, rule)
        return float(found.group(1)) * factor if found else 0

    group, slot, separator = [classes(suffix) for suffix in ("-group", "-slot", "-separator")]
    light = number(slot, r"(?:^| )bg-input/(\d+)", .01)
    dark = re.search(r"dark:bg-input/(\d+)", slot)
    text_size = re.search(r"(?:^| )text-(sm|xs)(/relaxed)?", slot)
    return {
        "sourceSHA256": digest,
        "slotSize": number(slot, r"(?:^| )size-([\d.]+)", 4),
        "slotGap": number(group, r"(?:^| )gap-([\d.]+)", 4),
        "gap": number(classes(""), r"(?:^| )gap-([\d.]+)", 4),
        "separatorSize": number(separator, r"\]:size-([\d.]+)", 4),
        "font": 12 if text_size.group(1) == "xs" else 14,
        "lineHeight": 1.625 if text_size.group(2) else 4 / 3 if text_size.group(1) == "xs" else 20 / 14,
        "radius": radius[re.search(r"(?:^| )rounded-([0-9a-z]+)", group).group(1)],
        "background": light,
        "darkBackground": int(dark.group(1)) / 100 if dark else light,
        "ringWidth": number(slot, r"data-\[active=true\]:ring-(?:\[)?(\d+)"),
        "groupRingWidth": number(group, r"has-aria-invalid:ring-(?:\[)?(\d+)"),
        "ringAlpha": number(slot, r"data-\[active=true\]:ring-ring/(\d+)", .01),
        "duration": int(number(slot, r"(?:^| )duration-(\d+)")),
        "underline": "border-b-input" in slot.split(),
        "shadow": "shadow-xs" in slot.split(),
    }


def choice_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def token(rule, pattern):
        return re.search(r"(?:^| )" + pattern + r"(?: |$)", rule)

    def length(rule, prefix):
        match = token(rule, re.escape(prefix) + r"(\[[\d.]+px\]|[\d.]+)")
        if not match:
            return None
        value = match.group(1)
        return float(value[1:-3]) if value.startswith("[") else float(value) * 4

    def opacity(rule, prefix, default):
        match = token(rule, re.escape(prefix) + r"(?:/(\d+))?")
        return (int(match.group(1)) / 100 if match.group(1) else 1) if match else default

    def ring(rule):
        return {
            "width": int(token(rule, r"focus-visible:ring-(?:\[)?(\d+)(?:px\])?").group(1)),
            "alpha": opacity(rule, "focus-visible:ring-ring", 0),
        }

    def mark(rule):
        light = opacity(rule, "bg-input", 0)
        return {
            "size": length(rule, "size-"),
            "background": light,
            "darkBackground": opacity(rule, "dark:bg-input", light),
            "transparentBorder": "border-transparent" in rule.split(),
            "shadow": "shadow-xs" in rule.split(),
            "ring": ring(rule),
        }

    def corner(rule):
        match = token(rule, r"rounded-(none|full|2xl)")
        return match.group(1) if match else "none"

    def thumb_size(size):
        prefix = f"group-data-[size={size}]/switch:"
        square = length(thumb, prefix + "size-")
        return {
            "width": length(track, f"data-[size={size}]:w-"),
            "height": length(track, f"data-[size={size}]:h-"),
            "thumbWidth": square if square else length(thumb, prefix + "w-"),
            "thumbHeight": square if square else length(thumb, prefix + "h-"),
        }

    checkbox, radio, dot = [classes(name) for name in ("checkbox", "radio-group-item", "radio-group-indicator-icon")]
    track, thumb = classes("switch"), classes("switch-thumb")
    check_radius = token(checkbox, r"rounded-\[(\d+)px\]")
    switch_light = opacity(track, "data-unchecked:bg-input", 0)
    adjustment = re.search(r":translate-x-\[calc\(100%([+-]\d+)px\)\]", thumb)
    unchecked = re.search(r"data-unchecked:translate-x-([\d.]+)", thumb)
    return {
        "sourceSHA256": digest,
        "checkbox": mark(checkbox),
        "checkboxRadius": int(check_radius.group(1)) if check_radius else 0,
        "radio": mark(radio),
        "radioCorner": corner(radio),
        "radioGap": length(classes("radio-group"), "gap-"),
        "radioDot": length(dot, "size-"),
        "darkRadioDot": length(dot, "dark:size-") or length(dot, "size-"),
        "radioForeground": "bg-foreground" in dot.split(),
        "switchTrack": {
            "regular": thumb_size("default"),
            "small": thumb_size("sm"),
            "borderWidth": 2 if "border-2" in track.split() else 1,
            "checkedBorder": "data-checked:border-primary" in track.split(),
            "uncheckedBorderAlpha": opacity(track, "data-unchecked:border-input", 0),
            "background": switch_light,
            "darkBackground": opacity(track, "dark:data-unchecked:bg-input", switch_light),
            "uncheckedOffset": float(unchecked.group(1)) * 4,
            "checkedAdjustment": int(adjustment.group(1)),
            "corner": corner(track),
            "ring": ring(track),
            "trackShadow": "shadow-xs" in track.split(),
            "thumbShadow": "shadow-sm" in thumb.split(),
        },
    }


def field_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1):
        result = re.search(pattern, rule)
        return float(result.group(1)) * factor if result else 0

    def gap(name):
        return number(classes(name), r"(?:^| )gap-([\d.]+)", 4)

    def font(rule, prefix=""):
        match = re.search(r"(?:^| )" + re.escape(prefix) + r"text-(xs|sm|base)", rule)
        return {"xs": 12, "sm": 14, "base": 16}[match.group(1)]

    label, card, legend = [classes(name) for name in ("label", "field-label", "field-legend")]
    radius_name = re.search(r":rounded-([\w]+)", card).group(1)
    return {
        "sourceSHA256": digest,
        "gap": gap("field"),
        "groupGap": gap("field-group"),
        "setGap": gap("field-set"),
        "contentGap": gap("field-content"),
        "legendMargin": number(legend, r"(?:^| )mb-([\d.]+)", 4),
        "legendSize": font(legend, "data-[variant=legend]:"),
        "legendLabelSize": font(legend, "data-[variant=label]:"),
        "labelSize": font(label),
        "titleSize": font(classes("field-title")),
        "descriptionSize": font(classes("field-description")),
        "errorSize": font(classes("field-error")),
        "uppercase": "uppercase" in label.split(),
        "cardPadding": number(card, r"\*:data-\[slot=field\]:p-([\d.]+)", 4),
        "cardRadius": radius[radius_name],
        "cardRingWidth": number(card, r":ring-(?:\[)?(\d+)"),
        "cardRingAlpha": number(card, r":ring-ring/(\d+)", .01),
        "cardFocusBorder": ":focus-visible]:border-ring" in card,
        "cardInputFill": "has-data-checked:bg-input/30" in card.split(),
        "cardInputHover": ":hover:bg-input/40" in card,
        "cardSelectedBorder": "has-data-checked:border-primary/30" in card.split(),
    }


def toggle_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-toggle" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1, default=0):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else default

    def corner(rule, default):
        named = re.search(r"(?:^| )rounded-(\w+)", rule)
        cap = re.search(r"rounded-\[min\(var\(--radius-md\),(\d+)px\)\]", rule)
        if cap:
            return min(radius["md"] * 20, int(cap.group(1)))
        return radius[named.group(1)] * 20 if named else default

    def font(rule, fallback):
        named = re.search(r"(?:^| )text-(xs|sm)(?: |$)", rule)
        custom = re.search(r"text-\[([\d.]+)rem\]", rule)
        if custom:
            return float(custom.group(1)) * 16
        return {"xs": 12, "sm": 14}[named.group(1)] if named else fallback

    base, group, item = [classes(suffix) for suffix in ("", "-group", "-group-item")]
    base_icon = number(base, r"\]:size-([\d.]+)", 4)
    base_radius = corner(base, 0)
    group_radius = re.search(r"(?:^|[: ])rounded-(\w+)", group).group(1)
    joined_radius = re.search(r"first:rounded-(?:l-)?(\w+)", item).group(1)
    sizes = {}
    for size in ("default", "sm", "lg"):
        rule = classes("-size-" + size)
        sizes[size] = {
            "height": number(rule, r"(?:^| )h-(\d+)", 4),
            "padding": number(rule, r"(?:^| )px-([\d.]+)", 4),
            "leading": number(rule, r"has-data-\[icon=inline-start\]:pl-([\d.]+)", 4),
            "font": font(rule, font(base, 14)),
            "icon": number(rule, r"\]:size-([\d.]+)", 4, base_icon),
            "radiusAt20": corner(rule, base_radius),
            "groupRadiusAt20": corner(group.split("data-[size=sm]:", 1)[-1], radius[group_radius] * 20)
            if size == "sm" and "data-[size=sm]:" in group else radius[group_radius] * 20,
        }
    transition = "all" if "transition-all" in base else "colors" if "transition-colors" in base else "shadow"
    return {
        "sourceSHA256": digest,
        "gap": number(base, r"(?:^| )gap-([\d.]+)", 4),
        "joinedPadding": number(item, r"group-data-\[spacing=0\]/toggle-group:px-([\d.]+)", 4),
        "joinedRadiusAt20": radius[joined_radius] * 20,
        "groupRadiusOnlyJoinedOutline": "data-[spacing=0]:data-[variant=outline]:rounded-" in group,
        "ringAlpha": number(base, r"focus-visible:ring-ring/(\d+)", .01),
        "uppercase": "uppercase" in base.split(),
        "outlineShadow": "shadow-xs" in classes("-variant-outline").split(),
        "transition": transition,
        "sizes": sizes,
    }


def select_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else 0

    def space(rule, prefix):
        return number(rule, r"(?:^| )" + re.escape(prefix) + r"([\d.]+)(?: |$)", 4)

    def rounded(rule):
        return radius[re.search(r"(?:^| )rounded-(\w+)", rule).group(1)]

    trigger, icon, panel, row, group, caption, native = (
        classes(name) for name in (
            "select-trigger", "select-trigger-icon", "select-content",
            "select-item", "select-group", "select-label", "native-select",
        )
    )
    font = 12 if "text-xs" in trigger else 14
    line = 1.625 if "text-xs/relaxed" in trigger else 4 / 3 if font == 12 else 20 / 14
    icon_size = space(icon, "size-")
    return {
        "sourceSHA256": digest,
        "regular": number(trigger, r"data-\[size=default\]:h-(\d+)", 4),
        "small": number(trigger, r"data-\[size=sm\]:h-(\d+)", 4),
        "nativeRegular": space(native, "h-"),
        "nativeSmall": number(native, r"data-\[size=sm\]:h-(\d+)", 4),
        "font": font,
        "icon": icon_size,
        "triggerRadius": rounded(trigger),
        "ring": number(trigger, r"focus-visible:ring-(?:\[)?(\d+)"),
        "ringAlpha": number(trigger, r"focus-visible:ring-ring/(\d+)", .01),
        "underline": "border-b-input" in trigger.split(),
        "panelWidth": space(panel, "min-w-"),
        "panelRadius": rounded(panel),
        "rowHeight": max(space(row, "min-h-"), font * line + 2 * space(row, "py-")),
        "rowStart": space(row, "pl-") or space(row, "px-"),
        "rowRadius": rounded(row),
        "groupPad": space(group, "p-"),
        "captionY": space(caption, "py-"),
        "arrowHeight": space(classes("select-scroll-down-button"), "py-") * 2 + icon_size,
    }


def combobox_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-combobox-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else 0

    popup, listbox, chips, chip = (classes(name) for name in ("content", "list", "chips", "chip"))
    return {
        "sourceSHA256": digest,
        "popupHeight": number(popup, r"\*:data-\[slot=input-group\]:h-(\d+)", 4),
        "popupMargin": number(popup, r"\*:data-\[slot=input-group\]:m-([\d.]+)", 4),
        "popupFill": number(popup, r"\*:data-\[slot=input-group\]:bg-input/(\d+)", .01),
        "listPadding": number(listbox, r"(?:^| )p-([\d.]+)", 4),
        "chipsHeight": number(chips, r"(?:^| )min-h-(\d+)", 4),
        "chipsPadding": number(chips, r"(?:^| )px-([\d.]+)", 4),
        "chipsWithValuesPadding": number(chips, r"has-data-\[slot=combobox-chip\]:px-([\d.]+)", 4),
        "chipsGap": number(chips, r"(?:^| )gap-([\d.]+)", 4),
        "chipHeight": number(chip, r"h-\[calc\(--spacing\(([\d.]+)\)\)\]", 4),
        "chipPadding": number(chip, r"(?:^| )px-([\d.]+)", 4),
    }


def command_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def space(rule, prefix):
        match = re.search(r"(?:^| )" + re.escape(prefix) + r"([\d.]+)!?(?: |$)", rule)
        return float(match.group(1)) * 4 if match else 0

    def rounded(rule, prefix="rounded-"):
        match = re.search(r"(?:^| )" + re.escape(prefix) + r"(\w+)", rule)
        return radius[match.group(1)] if match else 0

    panel, wrapper, search, row, group, separators = (
        classes("command" + suffix) for suffix in (
            "", "-input-wrapper", "-input-group", "-item", "-group", "-separator",
        )
    )
    input_group = classes("input-group")
    heading = "**:[[cmdk-group-heading]]:"
    font = 12 if "text-xs" in row else 14
    line = 1.625 if "text-xs/relaxed" in row else 4 / 3 if font == 12 else 20 / 14
    return {
        "sourceSHA256": digest,
        "dialogWidth": 384 if "sm:max-w-sm" in classes("dialog-content") else 448,
        "rootPadding": space(panel, "p-"),
        "radius": rounded(panel),
        "inputHeight": space(search, "h-") or space(input_group, "h-"),
        "inputRadius": rounded(search) or rounded(input_group),
        "inputDivider": "border-b" in wrapper.split(),
        "underline": "border-b-input" in search.split(),
        "font": font,
        "icon": space(classes("command-input-icon"), "size-"),
        "shortcut": 10 if "text-[0.625rem]" in classes("command-shortcut") else 12,
        "rowHeight": max(space(row, "min-h-"), font * line + 2 * space(row, "py-")),
        "rowX": space(row, "px-"),
        "rowRadius": rounded(row),
        "dialogRowRadius": rounded(row, "in-data-[slot=dialog-content]:rounded-"),
        "groupPadding": space(group, "p-"),
        "headingX": space(group, heading + "px-"),
        "headingHeight": 16 + 2 * space(group, heading + "py-"),
        "uppercaseHeading": heading + "uppercase" in group.split(),
        "scrollPad": space(classes("command-list"), "scroll-py-"),
        "separatorX": space(separators, "-mx-"),
        "separatorY": space(separators, "my-"),
    }


def slider_metrics(source, digest):
    def classes(part):
        rule = r"^  \.cn-slider" + re.escape(part) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1, default=0):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else default

    def rounded(rule):
        match = re.search(r"(?:^| )rounded-(\w+)", rule)
        return {**radius, "full": -1}.get(match.group(1), 0) if match else 0

    track, thumb = classes("-track"), classes("-thumb")
    size = number(thumb, r"(?:^| )size-([\d.]+)", 4)
    ring_alpha = number(thumb, r"(?:^| )ring-ring/(\d+)", .01)
    return {
        "sourceSHA256": digest,
        "trackSize": number(track, r"data-horizontal:h-([\d.]+)", 4),
        "trackRadius": rounded(track),
        "trackAlpha": number(track, r"bg-input/(\d+)", .01),
        "thumbLength": size or number(thumb, r"(?:^| )w-([\d.]+)", 4),
        "thumbCross": size or number(thumb, r"(?:^| )h-([\d.]+)", 4),
        "thumbRadius": rounded(thumb),
        "hitSlop": number(thumb, r"after:-inset-([\d.]+)", 4),
        "ringWidth": number(thumb, r"hover:ring-(\d+)"),
        "ringAlpha": ring_alpha or number(thumb, r"hover:ring-ring/(\d+)", .01),
        "ringDuration": 0 if "transition-colors" in thumb.split() else int(number(thumb, r"duration-(\d+)", default=150)),
        "primaryFill": "bg-primary" in thumb.split(),
        "border": "border" in thumb.split(),
        "primaryBorder": "border-primary" in thumb.split(),
        "activeRing": "active:ring-" in thumb,
    }


def loading_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def rounded(rule):
        match = re.search(r"(?:^| )rounded-(\w+)", rule)
        return {**radius, "full": -1}[match.group(1)] if match else 0

    def text_metrics(rule):
        if "text-xs/relaxed" in rule:
            return 12, 1.625
        if "text-xs" in rule:
            return 12, 4 / 3
        return 14, 20 / 14

    track, label, value, skeleton = (classes(name) for name in ("progress-track", "progress-label", "progress-value", "skeleton"))
    font, line = text_metrics(label)
    value_font, value_line = text_metrics(value)
    return {
        "sourceSHA256": digest,
        "trackHeight": float(re.search(r"\bh-([\d.]+)", track).group(1)) * 4,
        "trackRadius": rounded(track),
        "labelFont": font,
        "labelLine": line,
        "labelWeight": 600 if "font-semibold" in label else 500 if "font-medium" in label else 400,
        "uppercase": "uppercase" in label.split(),
        "valueFont": value_font,
        "valueLine": value_line,
        "skeletonRadius": rounded(skeleton),
    }


def badge_metrics(source, digest):
    base = re.search(r"^  \.cn-badge \{\n    @apply ([^;]+);", source, re.M).group(1)
    outline = re.search(r"^  \.cn-badge-variant-outline \{\n    @apply ([^;]+);", source, re.M).group(1)

    def number(rule, pattern, factor=4):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else 0

    rounded = re.search(r"\brounded-(\w+)", base).group(1)
    return {
        "sourceSHA256": digest,
        "height": number(base, r"(?:^| )h-([\d.]+)"),
        "radiusScale": {**radius, "full": -1}[rounded],
        "border": int("border" in base.split()),
        "paddingX": number(base, r"(?:^| )px-([\d.]+)"),
        "paddingY": number(base, r"(?:^| )py-([\d.]+)"),
        "iconSide": number(base, r"icon=inline-start\]:pl-([\d.]+)"),
        "font": 10 if "text-[0.625rem]" in base else 12,
        "weight": 600 if "font-semibold" in base else 500,
        "gap": number(base, r"(?:^| )gap-([\d.]+)"),
        "icon": number(base, r"\[&>svg\]:size-([\d.]+)"),
        "textOnly": "uppercase" in base.split(),
        "outlineFill": number(outline, r"(?:^| )bg-input/(\d+)", .01),
        "darkOutlineFill": number(outline, r"dark:bg-input/(\d+)", .01) or number(outline, r"(?:^| )bg-input/(\d+)", .01),
    }


def card_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-card" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=1):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else 0

    card, header, title, description, footer = (classes(part) for part in ("", "-header", "-title", "-description", "-footer"))
    corner = re.search(r"\brounded-(?:\[min\(var\(--radius-)?(\w+)", card)
    font = 12 if "text-xs/relaxed" in card else 14
    title_font = 18 if "text-lg" in title else 14 if "text-sm" in title.split() else 16
    title_line = 1.375 if "leading-snug" in title else {14: 20 / 14, 16: 24 / 16, 18: 28 / 18}[title_font]
    ring = number(card, r"(?:^| )ring-foreground/(\d+)", .01)
    shadow = re.search(r"(?:^| )shadow-(\w+)", card)
    return {
        "sourceSHA256": digest,
        "spacing": number(card, r"(?:^| )\[--card-spacing:--spacing\((\d+)\)\]", 4),
        "smallSpacing": number(card, r"data-\[size=sm\]:\[--card-spacing:--spacing\((\d+)\)\]", 4),
        "headerGap": number(header, r"(?:^| )gap-([\d.]+)", 4),
        "radius": radius[corner.group(1)] if corner else 0,
        "radiusCap": number(card, r"rounded-\[min\(var\(--radius-\w+\),(\d+)px\)\]"),
        "ringAlpha": ring,
        "darkRingAlpha": number(card, r"dark:ring-foreground/(\d+)", .01) or ring,
        "bodyFont": font,
        "bodyLine": 1.625 if font == 12 else 20 / 14,
        "descriptionLine": 1.625 if "relaxed" in description else 20 / 14,
        "titleFont": title_font,
        "smallTitleFont": 14 if "group-data-[size=sm]/card:text-sm" in title else title_font,
        "titleLine": title_line,
        "titleWeight": 600 if "font-semibold" in title else 500,
        "uppercase": "uppercase" in title.split(),
        "fittedFooter": "has-data-[slot=card-footer]:pb-0" in card and "border-t" in footer.split(),
        "mutedFooter": "bg-muted/50" in footer.split(),
        "shadow": {"xs": 1, "sm": 2, "md": 3}[shadow.group(1)] if shadow else 0,
    }


def tabs_metrics(source, digest):
    def classes(part):
        rule = r"^  \.cn-tabs-" + re.escape(part) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern, factor=4, default=0):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else default

    def rounded(rule, prefix="", default=0):
        match = re.search(r"(?:^| )" + re.escape(prefix) + r"rounded-(\w+)", rule)
        return {**radius, "full": -1}[match.group(1)] if match else default

    tabs, trigger, panel = (classes(name) for name in ("list", "trigger", "content"))
    vertical = r"group-data-vertical/tabs:"
    pad = number(tabs, r"(?:^| )p-([\d.]+)", default=3)
    x, y = (number(trigger, r"(?:^| )p" + axis + r"-([\d.]+)") for axis in "xy")
    font, panel_font = (12 if "text-xs" in rule else 14 for rule in (trigger, panel))
    return {
        "sourceSHA256": digest,
        "listHeight": number(tabs, r"group-data-horizontal/tabs:h-([\d.]+)"),
        "listPad": pad,
        "verticalListPad": number(tabs, vertical + r"p-([\d.]+)", default=pad),
        "listRadius": rounded(tabs),
        "verticalListRadius": rounded(tabs, vertical, default=rounded(tabs)),
        "x": x,
        "y": y,
        "verticalX": number(trigger, vertical + r"px-([\d.]+)", default=x),
        "verticalY": number(trigger, vertical + r"py-(?:\[calc\(--spacing\()?([\d.]+)", default=y),
        "radius": rounded(trigger),
        "verticalRadius": rounded(trigger, vertical, default=rounded(trigger)),
        "gap": number(trigger, r"(?:^| )gap-([\d.]+)"),
        "icon": number(trigger, r"\]:size-([\d.]+)"),
        "iconStart": number(trigger, r"icon=inline-start\]:pl-([\d.]+)"),
        "font": font,
        "line": 4 / 3 if font == 12 else 20 / 14,
        "panelFont": panel_font,
        "panelLine": 1.625 if "text-xs/relaxed" in panel else 20 / 14,
        "weight": 600 if "font-semibold" in trigger else 500,
        "uppercase": "uppercase" in trigger.split(),
        "shadow": "data-active:shadow-sm" in trigger,
        "transparentBorder": "border-transparent!" in trigger.split(),
    }


def accordion_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-accordion" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        match = re.search(rule, source, re.M)
        return match.group(1) if match else ""

    def number(rule, pattern, factor=4, default=0):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else default

    def rounded(rule):
        match = re.search(r"(?:^| )rounded-(\w+)", rule)
        return radius[match.group(1)] if match else 0

    root, trigger, panel, inner = (classes(part) for part in ("", "-trigger", "-content", "-content-inner"))
    padding = number(trigger, r"(?:^| )p-([\d.]+)")
    font = 12 if "text-xs" in trigger else 14
    return {
        "sourceSHA256": digest,
        "rootRadius": rounded(root),
        "triggerRadius": rounded(trigger),
        "x": padding,
        "y": padding or number(trigger, r"(?:^| )py-([\d.]+)"),
        "panelX": number(panel, r"(?:^| )px-([\d.]+)"),
        "panelBottom": number(inner, r"(?:^| )pb-([\d.]+)"),
        "gap": number(trigger, r"(?:^| )gap-([\d.]+)", default=16),
        "font": font,
        "line": 1.625 if "text-xs/relaxed" in trigger else 4 / 3 if font == 12 else 20 / 14,
        "icon": number(trigger, r"\]:size-([\d.]+)"),
        "ring": number(trigger, r"focus-visible:ring-(\d+)", 1),
        "ringAlpha": number(trigger, r"focus-visible:ring-ring/(\d+)", .01),
        "weight": 600 if "font-semibold" in trigger else 500,
    }


def status_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M).group(1)

    def number(rule, pattern):
        match = re.search(pattern, rule)
        return float(match.group(1)) * 4 if match else 0

    def space(rule, prefix):
        return number(rule, r"(?:^| )" + re.escape(prefix) + r"(?:\[calc\(--spacing\()?([\d.]+)")

    def rounded(rule):
        match = re.search(r"(?:^| )rounded-(\w+)", rule)
        return radius[match.group(1)] if match else 0

    alert, alert_title, alert_description, action = (
        classes(name) for name in ("alert", "alert-title", "alert-description", "alert-action")
    )
    empty, empty_header, media, empty_title, empty_description, content = (
        classes(name) for name in ("empty", "empty-header", "empty-media-icon", "empty-title", "empty-description", "empty-content")
    )
    return {
        "sourceSHA256": digest,
        "alert": {
            "radius": rounded(alert), "x": space(alert, "px-"), "y": space(alert, "py-"),
            "gap": space(alert, "gap-"), "iconGap": number(alert, r"\]:gap-x-([\d.]+)"),
            "icon": number(alert, r"\]:size-([\d.]+)"), "iconTop": number(alert, r"\]:translate-y-([\d.]+)"),
            "font": 12 if "text-xs" in alert else 14, "weight": 600 if "font-semibold" in alert_title else 500,
            "paragraphGap": number(alert_description, r"\]:mb-([\d.]+)"),
            "actionTop": space(action, "top-"), "actionEnd": space(action, "right-"),
            "stripe": "after:w-0.5" in alert.split(),
        },
        "empty": {
            "radius": rounded(empty), "padding": space(empty, "p-"), "headerGap": space(empty_header, "gap-"),
            "descriptionTop": space(empty_description, "mt-"), "mediaSize": space(media, "size-"),
            "mediaRadius": rounded(media), "icon": number(media, r"\]:size-([\d.]+)"),
            "font": 12 if "text-xs" in content else 14, "contentGap": space(content, "gap-"),
            "titleFont": 18 if "text-lg" in empty_title else 14,
            "weight": 600 if "font-semibold" in empty_title else 500,
            "uppercase": "uppercase" in empty_title.split(),
        },
    }


def modal_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        match = re.search(rule, source, re.M)
        return match.group(1) if match else ""

    def number(rule, pattern, factor=4):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else 0

    def token(rule, prefix):
        return number(rule, r"(?:^| )" + re.escape(prefix) + r"([\d.]+)")

    def rounded(rule):
        match = re.search(r"(?:^| )rounded-(?:\[min\(var\(--radius-)?(\w+)", rule)
        return {**radius, "full": -1}[match.group(1)] if match else 0

    def width(rule, prefix):
        match = re.search(re.escape(prefix) + r"(xs|sm|md|lg|64)(?: |$)", rule)
        return {"xs": 320, "sm": 384, "md": 448, "lg": 512, "64": 256}[match.group(1)]

    overlay, dialog, alert, sheet, media = (
        classes(name) for name in ("dialog-overlay", "dialog-content", "alert-dialog-content", "sheet-content", "alert-dialog-media")
    )
    ring = number(dialog, r"(?:^| )ring-foreground/(\d+)", .01)
    return {
        "sourceSHA256": digest,
        "shade": number(overlay, r"bg-black/(\d+)", .01),
        "blur": 8 if "backdrop-blur-sm" in overlay else 4,
        "dialogWidth": width(dialog, "sm:max-w-"),
        "dialogPadding": token(dialog, "p-"),
        "dialogGap": token(dialog, "gap-"),
        "dialogRadius": rounded(dialog),
        "dialogRadiusCap": number(dialog, r"rounded-\[min\(var\(--radius-\w+\),(\d+)px\)\]", 1),
        "ring": ring,
        "darkRing": number(dialog, r"dark:ring-foreground/(\d+)", .01) or ring,
        "footerFill": "bg-muted/50" in classes("dialog-footer").split(),
        "dialogCloseInset": token(classes("dialog-close"), "top-"),
        "sheetCloseInset": token(classes("sheet-close"), "top-"),
        "dialogCloseSize": token(classes("button-size-icon-sm"), "size-"),
        "alertWidth": width(alert, "data-[size=default]:sm:max-w-"),
        "smallAlertWidth": width(alert, "data-[size=sm]:max-w-"),
        "alertGap": token(alert, "gap-"),
        "mediaSize": token(media, "size-"),
        "mediaRadius": rounded(media),
        "mediaIcon": number(media, r"\]:size-([\d.]+)"),
        "sheetPadding": token(classes("sheet-header"), "p-"),
        "sheetGap": token(sheet, "gap-"),
    }


def drawer_metrics(source, digest):
    def classes(name):
        return re.search(r"^  \.cn-drawer-" + name + r" \{\n    @apply ([^;]+);", source, re.M).group(1)

    def number(rule, pattern, factor=1):
        match = re.search(pattern, rule)
        return float(match.group(1)) * factor if match else 0

    def text(rule, default):
        match = re.search(r"(?:^| )text-(xs|sm|base|lg)(/relaxed)?(?: |$)", rule)
        if not match:
            return default
        size, line = {"xs": (12, 16), "sm": (14, 20), "base": (16, 24), "lg": (18, 28)}[match[1]]
        return size, 1.625 if match[2] or "leading-relaxed" in rule.split() else line / size

    popup, overlay, handle = (classes(name) for name in ("popup", "overlay", "swipe-handle"))
    header, title, description = (classes(name) for name in ("header-base", "title", "description"))
    gap = number(header, r"(?:^| )gap-([\d.]+)", 4)
    corner = re.search(r"rounded-(?:(?:t|r|b|l)-|\[min\(var\(--radius-)?(\w+)", popup)[1]
    length = number(handle, r"axis=y\]/drawer-popup:after:w-\[([\d.]+)px\]")
    body_font, body_line = text(popup, (14, 20 / 14))
    title_font, title_line = text(title, (body_font, body_line))
    description_font, description_line = text(description, (body_font, body_line))
    return {
        "sourceSHA256": digest,
        "inset": number(popup, r"--drawer-inset:--spacing\(([\d.]+)\)", 4),
        "radius": radius[corner],
        "radiusCap": number(popup, r"rounded-\[min\(var\(--radius-\w+\),(\d+)px\)\]"),
        "shadow": "shadow-xl" in popup.split(),
        "gripLength": length or number(handle, r"axis=y\]/drawer-popup:after:w-([\d.]+)", 4),
        "gripWidth": number(handle, r"axis=y\]/drawer-popup:after:h-([\d.]+)", 4),
        "squareGrip": "after:rounded-none" in handle.split(),
        "gap": gap,
        "wideGap": number(header, r"md:gap-([\d.]+)", 4) or gap,
        "bodyFont": body_font,
        "bodyLine": body_line,
        "titleFont": title_font,
        "titleLine": title_line,
        "uppercase": "uppercase" in title.split(),
        "weight": 600 if "font-semibold" in title.split() else 500,
        "descriptionFont": description_font,
        "descriptionLine": description_line,
        "descriptionTop": number(description, r"(?:^| )mt-([\d.]+)", 4),
        "shade": number(overlay, r"bg-black/(\d+)", .01),
        "blur": 8 if "backdrop-blur-sm" in overlay else 4,
    }


def popup_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def token(words, prefix, factor=4):
        value = next((word[len(prefix):] for word in words if word.startswith(prefix)), "0")
        return float(value) * factor

    def text(words, default):
        for word in words:
            match = re.fullmatch(r"text-(xs|sm|base)(/relaxed)?", word)
            if match:
                size, line = {"xs": (12, 16), "sm": (14, 20), "base": (16, 24)}[match[1]]
                return size, 1.625 if match[2] or "leading-relaxed" in words else line / size
        return default

    def surface(words):
        font, line = text(words, (14, 20 / 14))
        ring = token(words, "ring-foreground/", .01)
        corner = next((word.removeprefix("rounded-") for word in words if word.startswith("rounded-")), "none")
        return {
            "padding": token(words, "p-"),
            "radius": radius[corner],
            "ring": ring,
            "darkRing": token(words, "dark:ring-foreground/", .01) or ring,
            "font": font,
            "line": line,
            "shadow": 3 if "shadow-2xl" in words else 2 if "shadow-lg" in words else 1,
        }

    popup, hover = classes("popover-content"), classes("hover-card-content")
    header, title, description = classes("popover-header"), classes("popover-title"), classes("popover-description")
    header_font, header_line = text(header, (14, 20 / 14))
    title_font, title_line = text(title, (header_font, header_line))
    _, description_line = text(description, (header_font, header_line))
    return {
        "sourceSHA256": digest,
        "popover": surface(popup),
        "hoverCard": surface(hover),
        "gap": token(popup, "gap-"),
        "hoverWidth": int(token(hover, "w-")),
        "headerGap": token(header, "gap-"),
        "titleFont": title_font,
        "titleLine": title_line,
        "titleWeight": 600 if "font-semibold" in title else 500,
        "titleUppercase": "uppercase" in title,
        "descriptionLine": description_line,
        "descriptionTop": token(description, "mt-"),
    }


def tooltip_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        return next(float(word[len(prefix):]) * 4 for word in words if word.startswith(prefix))

    def rounded(words, prefix):
        name = next(word[len(prefix):] for word in words if word.startswith(prefix))
        return float(name.removeprefix("[").removesuffix("px]")) if name.startswith("[") else radius[name]

    bubble, arrow, key = classes("tooltip-content"), classes("tooltip-arrow"), classes("kbd")
    side_inset = re.search(r"data-\[side=right\]:translate-x-\[([\d.]+)px\]", " ".join(arrow))
    font = re.search(r"text-\[([\d.]+)rem\]", " ".join(key))
    return {
        "sourceSHA256": digest,
        "bubbleRadius": rounded(bubble, "rounded-"),
        "bubblePaddingX": spacing(bubble, "px-"),
        "bubblePaddingY": spacing(bubble, "py-"),
        "bubbleGap": spacing(bubble, "gap-"),
        "bubbleWithKeyRightPadding": spacing(bubble, "has-data-[slot=kbd]:pr-"),
        "arrowRadius": rounded(arrow, "rounded-"),
        "arrowInset": float(side_inset[1]) if side_inset else 0,
        "keyRadius": rounded(key, "rounded-") if "rounded-xs" not in key else 0,
        "keyRadiusAbsolute": 2 if "rounded-xs" in key else 0,
        "keyInTooltipRadius": rounded(bubble, "**:data-[slot=kbd]:rounded-"),
        "keyHeight": spacing(key, "h-"),
        "keyMinWidth": spacing(key, "min-w-"),
        "keyPadding": spacing(key, "px-"),
        "keyFont": float(font[1]) * 16 if font else 12,
    }


def item_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-item" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix, default=None):
        value = next((word[len(prefix):] for word in words if word.startswith(prefix)), None)
        return float(value) * 4 if value is not None else default

    def rounded(words, prefix, default=0):
        value = next((word[len(prefix):] for word in words if word.startswith(prefix)), None)
        return radius[value] if value is not None else default

    def text(words):
        match = next(match for word in words if (match := re.fullmatch(r"text-(xs|sm)(/relaxed)?", word)))
        size, line = {"xs": (12, 16), "sm": (14, 20)}[match[1]]
        for flag, value in (("leading-snug", 1.375), ("leading-normal", 1.5), ("leading-relaxed", 1.625)):
            if flag in words:
                return size, value
        return size, 1.625 if match[2] else line / size

    root, title, description = classes(""), classes("-title"), classes("-description")
    content, media = classes("-content"), classes("-media-variant-image")
    body_font, body_line = text(root)
    title_font, title_line = text(title)
    sizes = []
    for size in ("default", "sm", "xs"):
        words = classes("-size-" + size)
        override = "group-data-[size=" + size + "]/item:"
        description_override = [word.removeprefix(override) for word in description if word.startswith(override)]
        desc_font, desc_line = text(description_override + description)
        sizes.append({
            "x": spacing(words, "px-"),
            "y": spacing(words, "py-"),
            "gap": spacing(words, "gap-"),
            "contentGap": spacing(content, override + "gap-", spacing(content, "gap-")),
            "descriptionFont": desc_font,
            "descriptionLine": desc_line,
            "imageSize": spacing(media, override + "size-", spacing(media, "size-")),
            "imageRadius": rounded(media, override + "rounded-", rounded(media, "rounded-")),
        })
    return {
        "sourceSHA256": digest,
        "sizes": sizes,
        "radius": rounded(root, "rounded-"),
        "font": body_font,
        "line": body_line,
        "titleFont": title_font,
        "titleLine": title_line,
        "titleWeight": 600 if "font-semibold" in title else 500,
        "titleUppercase": "uppercase" in title,
    }


def avatar_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-avatar" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        return next(float(word[len(prefix):]) * 4 for word in words if word.startswith(prefix))

    avatar, count = classes(""), classes("-group-count")
    small, large = ("group-has-data-[size=" + size + "]/avatar-group:" for size in ("sm", "lg"))
    font = re.search(r"text-(xs|sm)(/relaxed)?", " ".join(count))
    size, line = {"xs": (12, 16), "sm": (14, 20)}[font[1]]
    return {
        "sourceSHA256": digest,
        "diameters": [spacing(avatar, key) for key in ("size-", "data-[size=sm]:size-", "data-[size=lg]:size-")],
        "countDiameters": [spacing(count, key + "size-") for key in ("", small, large)],
        "countIconSizes": [spacing(count, key + "[&>svg]:size-") for key in ("", small, large)],
        "countFont": size,
        "countLine": 1.625 if font[2] else line / size,
    }


def routes_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix, default=None):
        value = next((word[len(prefix):].rstrip("!") for word in words if word.startswith(prefix)), None)
        return float(value) * 4 if value is not None else default

    crumb = classes("breadcrumb-list")
    dots = classes("breadcrumb-ellipsis")
    pages = classes("pagination-ellipsis")
    font = re.search(r"text-(xs|sm)(/relaxed)?", " ".join(crumb))
    size, line = {"xs": (12, 16), "sm": (14, 20)}[font[1]]
    gap = spacing(crumb, "gap-")
    return {
        "sourceSHA256": digest,
        "crumbFont": size,
        "crumbLine": 1.625 if font[2] else line / size,
        "crumbGap": gap,
        "crumbWideGap": spacing(crumb, "sm:gap-", gap),
        "crumbItemGap": spacing(classes("breadcrumb-item"), "gap-"),
        "crumbEllipsis": spacing(dots, "size-"),
        "crumbDots": spacing(dots, "[&>svg]:size-"),
        "crumbUppercase": "uppercase" in crumb,
        "pageGap": spacing(classes("pagination-content"), "gap-"),
        "pageEllipsis": spacing(pages, "size-"),
        "pageDots": next(float(word.rsplit(":size-", 1)[1]) * 4 for word in pages if ":size-" in word),
        "pageArrowPadding": spacing(classes("pagination-previous"), "pl-"),
        "pageIconButton": spacing(classes("button-size-icon"), "size-"),
    }


def table_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-table" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        return next(float(word[len(prefix):]) * 4 for word in words if word.startswith(prefix))

    sizes = {"text-xs": (12, 16), "text-sm": (14, 20)}

    def text(words, default=None):
        return next((sizes[word] for word in words if word in sizes), default)

    head, cell, caption = classes("-head"), classes("-cell"), classes("-caption")
    font = text(classes(""))
    return {
        "sourceSHA256": digest,
        "bodyType": font,
        "headType": text(head, font),
        "captionType": text(caption, font),
        "headHeight": spacing(head, "h-"),
        "headInset": spacing(head, "px-"),
        "cellInset": spacing(cell, "p-"),
        "captionGap": spacing(caption, "mt-"),
        "headUppercase": "uppercase" in head,
    }


def button_group_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-button-group" + suffix + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        return next((float(word[len(prefix):]) * 4 for word in words if word.startswith(prefix)), 0)

    text, group = classes("-text"), classes("")
    font = next(match for word in text if (match := re.fullmatch(r"text-(xs|sm)(/relaxed)?", word)))
    size, line = {"xs": (12, 16), "sm": (14, 20)}[font[1]]
    outline = "has-[>[data-variant=outline]]:"
    return {
        "sourceSHA256": digest,
        "textFont": size,
        "textLine": 1.625 if font[2] else line / size,
        "textWeight": 600 if "font-semibold" in text else 500,
        "textInset": spacing(text, "px-"),
        "textGap": spacing(text, "gap-"),
        "textIcon": spacing(text, "[&_svg:not([class*='size-'])]:size-"),
        "textUppercase": "uppercase" in text,
        "textFill": "bg-muted" in text,
        "textUnderline": "border-b-input" in text,
        "outlineFields": outline + "[&>input]:border-border" in group,
        "inputInset": spacing(group, "*:data-[slot=input]:px-"),
    }


def carousel_metrics(source, digest):
    corners = []
    for name in ("previous", "next"):
        rule = r"^  \.cn-carousel-" + name + r" \{\n    @apply rounded-([\w-]+);"
        match = re.search(rule, source, re.M)
        corners.append(match[1] if match else "button")
    if corners[0] != corners[1]:
        raise ValueError("carousel previous and next have different corners")
    button = button_metrics(source, digest)["sizes"]["icon-sm"]
    return {
        "sourceSHA256": digest,
        "corner": corners[0],
        "radiusScale": radius.get(corners[0], 0),
        "size": button["height"],
        "icon": button["icon"],
    }


def resizable_metrics(source, digest):
    rule = r"^  \.cn-resizable-handle-icon \{\n    @apply ([^;]+);"
    grip = re.search(rule, source, re.M)[1]

    def spacing(axis):
        return float(re.search(r"\b" + axis + r"-([\d.]+)\b", grip)[1]) * 4

    corner = re.search(r"\brounded-([\w-]+)\b", grip)[1]
    return {
        "sourceSHA256": digest,
        "width": spacing("w"),
        "height": spacing("h"),
        "radiusScale": radius[corner],
    }


def sidebar_metrics(source, digest):
    def classes(part):
        rule = r"^  \.cn-sidebar-" + part + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        for word in words:
            if word.startswith(prefix):
                value = word[len(prefix):]
                return 1 if value == "px" else 4 * float(value)

    button, sub, label = (classes(part) for part in ("menu-button", "menu-sub-button", "group-label"))
    sizes = [classes("menu-button-size-" + size) for size in ("default", "sm", "lg")]
    menu_radius = next(word.removeprefix("rounded-") for word in button if word.startswith("rounded-"))
    radius_offset = 0
    if match := re.fullmatch(r"\[calc\(var\(--radius-([\w]+)\)\+([\d.]+)px\)\]", menu_radius):
        menu_radius, radius_offset = match[1], float(match[2])
    content = classes("content")
    scope_radius = 0 if "[--radius:0]" in content else radius["xl"] if "[--radius:var(--radius-xl)]" in content else 1
    inset = spacing(button, "px-") or spacing(button, "p-")
    return {
        "sourceSHA256": digest,
        "heights": [spacing(words, "h-") for words in sizes],
        "font": 12 if "text-xs" in sizes[0] else 14,
        "inset": inset,
        "iconInset": spacing(button, "has-[>svg:first-child]:pl-") or inset,
        "menuGap": spacing(classes("menu"), "gap-"),
        "groupGap": spacing(content, "gap-"),
        "groupY": spacing(classes("group"), "py-") or spacing(classes("group"), "p-"),
        "labelInset": spacing(label, "px-"),
        "labelUppercase": "uppercase" in label,
        "menuRadius": radius[menu_radius],
        "menuRadiusOffset": radius_offset,
        "scopeRadius": scope_radius,
        "subIcon": spacing(sub, "[&>svg]:size-"),
        "subInset": spacing(sub, "px-"),
        "ring": int(next(word.rsplit("-", 1)[1] for word in sub if word.startswith("focus-visible:ring-"))),
    }


def toast_metrics(source, digest):
    rule = r"^  \.cn-toast \{\n    @apply rounded-([\w-]+)!?;"
    corner = re.search(rule, source, re.M)[1]
    sizes = button_metrics(source, digest)["sizes"]
    return {
        "sourceSHA256": digest,
        "radiusScale": radius[corner],
        "actionHeight": sizes["sm"]["height"],
        "closeSize": sizes["icon-sm"]["height"],
        "closeIcon": sizes["icon-sm"]["icon"],
    }


def menu_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + re.escape(name) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        for word in words:
            if word.startswith(prefix):
                value = word.removeprefix(prefix)
                if value.endswith("px]"):
                    return float(value[1:-3])
                return 4 * float(value)
        return 0

    def font(words):
        if "text-xs/relaxed" in words:
            return 12, 1.625
        if "text-xs" in words:
            return 12, 4 / 3
        return 14, 20 / 14

    def corner(words):
        return radius[next(word.removeprefix("rounded-") for word in words if word.startswith("rounded-"))]

    panels = {}
    for name in ("dropdown-menu", "context-menu", "menubar"):
        panel, sub, row, caption, line = (
            classes(name + "-" + part) for part in ("content", "sub-content", "item", "label", "separator")
        )
        size, leading = font(row)
        panels[name] = {
            "panelPadding": spacing(panel, "p-"),
            "panelRadius": corner(panel),
            "ring": float(next(word.split("/")[1] for word in panel if word.startswith("ring-foreground/"))) / 100,
            "rootMin": spacing(panel, "min-w-"),
            "submenuMin": spacing(sub, "min-w-"),
            "rowFont": size,
            "rowLine": leading,
            "rowX": spacing(row, "px-"),
            "rowY": spacing(row, "py-"),
            "rowGap": spacing(row, "gap-"),
            "rowRadius": corner(row),
            "inset": spacing(row, "data-inset:pl-"),
            "captionFont": font(caption)[0],
            "captionX": spacing(caption, "px-"),
            "captionY": spacing(caption, "py-"),
            "separatorY": 4 if name == "menubar" else spacing(line, "my-"),
            "uppercaseRow": "uppercase" in row,
            "uppercaseCaption": "uppercase" in caption,
        }
    return {"sourceSHA256": digest, "panels": panels}


def navigation_menu_metrics(source, digest):
    def classes(part):
        rule = r"^  \.cn-navigation-menu-" + re.escape(part) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def value(words, prefix, default=None):
        return next((word.removeprefix(prefix) for word in words if word.startswith(prefix)), default)

    def spacing(words, prefix):
        return 4 * float(value(words, prefix))

    trigger, link, content, panel, indicator = (classes(part) for part in ("trigger", "link", "content", "popup", "indicator-arrow"))
    font, line = {"text-xs": (12, 4 / 3), "text-xs/relaxed": (12, 1.625), "text-sm": (14, 20 / 14)}[
        next(word for word in trigger if word in ("text-xs", "text-xs/relaxed", "text-sm"))
    ]
    ring_alpha = float(value(panel, "ring-foreground/")) / 100
    return {
        "sourceSHA256": digest,
        "font": font,
        "line": line,
        "triggerX": spacing(trigger, "px-"),
        "triggerY": spacing(trigger, "py-"),
        "triggerRadius": radius[value(trigger, "rounded-")],
        "ring": int(re.search(r"focus-visible:ring-\[?(\d+)", " ".join(trigger))[1]),
        "ringAlpha": float(value(trigger, "focus-visible:ring-ring/")) / 100,
        "linkPad": 4 * float(value(link, "in-data-[slot=navigation-menu-content]:p-", value(link, "p-"))),
        "linkRadius": radius[value(link, "in-data-[slot=navigation-menu-content]:rounded-")],
        "icon": spacing(link, "[&_svg:not([class*='size-'])]:size-"),
        "gap": spacing(link, "gap-"),
        "contentPad": spacing(content, "p-"),
        "contentEnd": 4 * float(value(content, "pr-", value(content, "p-"))),
        "indicatorRadius": radius[value(indicator, "rounded-tl-", "none")],
        "panelRadius": radius[value(panel, "rounded-")],
        "panelRing": ring_alpha,
        "darkPanelRing": float(value(panel, "dark:ring-foreground/", 100 * ring_alpha)) / 100,
        "panelShadow": 2 if "shadow-lg" in panel else 1 if "shadow-md" in panel else 0,
    }


def calendar_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-calendar" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        return 4 * float(next(word.removeprefix(prefix) for word in words if word.startswith(prefix)))

    root, dropdown, caption = (classes(suffix) for suffix in ("", "-dropdown-root", "-caption-label"))
    corners = next((re.fullmatch(r"\[--cell-radius:var\(--radius-([\w-]+)\)\]", word) for word in root
                    if word.startswith("[--cell-radius:var(")), None)
    fill = "bg-input/20" in caption
    return {
        "sourceSHA256": digest,
        "padding": spacing(root, "p-"),
        "cell": 4 * int(re.search(r"--cell-size:--spacing\((\d+)\)", " ".join(root))[1]),
        "radius": radius[corners[1]] if corners else 0,
        "captionHeight": spacing(caption, "h-"),
        "captionStart": spacing(caption, "pl-"),
        "captionEnd": spacing(caption, "pr-"),
        "captionRing": int(re.search(r"has-focus:ring-\[?(\d+)", " ".join(dropdown))[1]),
        "captionRingAlpha": int(re.search(r"has-focus:ring-ring/(\d+)", " ".join(dropdown))[1]) / 100,
        "captionShadow": "shadow-xs" in dropdown,
        "captionFill": fill,
        "captionBorderless": "border-transparent" in dropdown,
        "captionUppercase": "uppercase" in caption,
    }


def bubble_metrics(source, digest):
    def classes(part):
        rule = r"^  \.cn-bubble-" + part + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def value(words, prefix):
        return next(word.removeprefix(prefix) for word in words if word.startswith(prefix))

    face, reactions = classes("content"), classes("reactions")
    reaction_font, reaction_line = (12, 4 / 3) if "text-xs" in reactions else (14, 20 / 14)
    focus = " ".join(face)
    return {
        "sourceSHA256": digest,
        "x": 4 * float(value(face, "px-")),
        "y": 4 * float(value(face, "py-")),
        "font": 12 if any(word in ("text-xs", "text-xs/relaxed") for word in face) else 14,
        "radius": radius[value(face, "rounded-")],
        "focusRing": int(re.search(r"focus-visible:ring-\[?(\d+)", focus)[1]),
        "focusAlpha": int(re.search(r"focus-visible:ring-ring/(\d+)", focus)[1]) / 100,
        "reactionX": 4 * float(value(reactions, "px-")),
        "reactionFont": reaction_font,
        "reactionLine": reaction_line,
        "reactionRing": int(re.search(r" ring-(\d+) ", " ".join(reactions))[1]),
        "squareReaction": "rounded-none" in reactions,
    }


def message_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def spacing(words, prefix):
        value = next(word.removeprefix(prefix) for word in words if word.startswith(prefix))
        return 4 * float(value)

    body, content, header, footer, group, scroller = (
        classes("message" + suffix) for suffix in ("", "-content", "-header", "-footer", "-group", "-scroller-content")
    )
    if header != footer:
        raise ValueError("message header and footer style different metadata")
    font, line = {"text-sm": (14, 20 / 14), "text-xs": (12, 4 / 3), "text-xs/relaxed": (12, 1.625)}[
        next(word for word in body if word.startswith("text-"))
    ]
    metadata_font, metadata_line = (12, 4 / 3) if "text-xs" in header else (
        16 * float(re.search(r"text-\[([\d.]+)rem\]", " ".join(header))[1]), line
    )
    return {
        "sourceSHA256": digest,
        "font": font,
        "line": line,
        "rowGap": spacing(body, "gap-"),
        "contentGap": spacing(content, "gap-"),
        "groupGap": spacing(group, "gap-"),
        "scrollGap": spacing(scroller, "gap-"),
        "metadataFont": metadata_font,
        "metadataLine": metadata_line,
        "metadataX": spacing(header, "px-"),
        "tracking": 0.025 if "tracking-wide" in header else 0,
        "uppercase": "uppercase" in header,
    }


def attachment_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-attachment" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def value(words, prefix, default=None):
        return next((word.removeprefix(prefix) for word in words if word.startswith(prefix)), default)

    def spacing(words, prefix):
        return 4 * float(value(words, prefix))

    root, media = classes(""), classes("-media")
    focus_alpha = int(value(root, "focus-within:ring-ring/")) / 100
    sizes = {}
    for size in ("default", "sm", "xs"):
        rules = classes("-size-" + size)
        font, line = (12, 4 / 3) if "text-xs" in rules else (14, 20 / 14)
        media_width = "w-" if size == "default" else f"group-data-[size={size}]/attachment:w-"
        media_corner = value(media, "rounded-")
        if size == "xs":
            media_corner = value(media, "group-data-[size=xs]/attachment:rounded-")
        sizes[size] = {
            "media": spacing(media, media_width),
            "gap": spacing(rules, "gap-"),
            "font": font,
            "line": line,
            "contentX": spacing(rules, "has-data-[slot=attachment-content]:px-"),
            "contentY": spacing(rules, "has-data-[slot=attachment-content]:py-"),
            "mediaPad": spacing(rules, "has-data-[slot=attachment-media]:p-"),
            "cardRadius": radius[value(rules, "rounded-", value(root, "rounded-"))],
            "mediaRadius": radius[media_corner],
            "focusAlpha": focus_alpha,
        }
    return {"sourceSHA256": digest, "sizes": sizes}


def trace_marker_metrics(source, digest):
    def classes(name):
        rule = r"^  \.cn-" + name + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1]

    def token(rule, prefix):
        return next(word.removeprefix(prefix) for word in rule.split() if word.startswith(prefix))

    def spacing(rule, prefix):
        return 4 * float(token(rule, prefix))

    def typography(rule):
        return {"sm": (14, 20 / 14), "xs": (12, 4 / 3), "xs/relaxed": (12, 1.625)}[token(rule, "text-")]

    marker, marker_icon, trace, line, trace_icon, trigger, panel = map(classes, (
        "marker", "marker-icon", "trace", "trace-line", "trace-icon", "trace-collapsible-trigger", "trace-collapsible-content-inner"
    ))
    marker_font, marker_line = typography(marker)
    trace_font, trace_line = typography(line)
    return {
        "sourceSHA256": digest,
        "marker": {
            "font": marker_font,
            "line": marker_line,
            "icon": spacing(marker_icon, "size-"),
            "tracking": .025 if "uppercase tracking-wide" in marker else 0,
        },
        "trace": {
            "font": trace_font,
            "line": trace_line,
            "icon": spacing(trace_icon, "size-"),
            "gap": spacing(trace, "gap-"),
            "radius": radius[token(trigger, "rounded-")],
            "focusRing": int(re.search(r"focus-visible:ring-\[?(\d+)", trigger)[1]),
            "focusAlpha": int(token(trigger, "focus-visible:ring-ring/")) / 100,
            "panelTop": spacing(panel, "mt-"),
            "panelLeft": 4 * float(re.search(r"ml-\[calc\(--spacing\(([\d.]+)\)-1px\)\]", panel)[1]) - 1,
            "panelPadding": spacing(panel, "pl-"),
            "panelLine": 1.625 if "leading-relaxed" in panel else 0,
        },
    }


def questionnaire_metrics(source, digest):
    def classes(suffix):
        rule = r"^  \.cn-questionnaire" + re.escape(suffix) + r" \{\n    @apply ([^;]+);"
        return re.search(rule, source, re.M)[1].split()

    def value(words, prefix, default=None):
        return next((word.removeprefix(prefix) for word in words if word.startswith(prefix)), default)

    def spacing(words, prefix, default=None):
        return 4 * float(value(words, prefix, default))

    def font(words):
        sizes = {
            "base": (16, 1.5), "sm": (14, 20 / 14), "xs": (12, 4 / 3),
            "xs/relaxed": (12, 1.625), "[0.625rem]": (10, 1.5), "[0.5625rem]": (9, 1.5),
        }
        size, line = next(sizes[word[5:]] for word in words if word.startswith("text-") and word[5:] in sizes)
        return size, 1.375 if "leading-snug" in words else line

    root, item, title, description, progress, error, actions, choices, choice, content, badge, shortcut, editor = (
        classes(suffix) for suffix in ("", "-item", "-title", "-description", "-progress", "-error", "-actions",
                                        "-choices", "-choice", "-choice-content", "-choice-indicator", "-shortcut", "-input")
    )
    indicator = value(badge, "rounded-", "none")
    return {
        "sourceSHA256": digest,
        "rootGap": spacing(root, "gap-"),
        "itemGap": spacing(item, "gap-"),
        "choicesGap": spacing(choices, "gap-"),
        "labelGap": spacing(content, "gap-"),
        "title": [*font(title), 600 if "font-semibold" in title else 500],
        "description": font(description),
        "progress": font(progress),
        "errorFont": font(error),
        "errorTop": spacing(error, "mt-", 0),
        "uppercase": "uppercase tracking-wide" in " ".join(title),
        "actionsGap": spacing(actions, "gap-"),
        "actionsHeight": spacing(actions, "sm:min-h-"),
        "choiceX": spacing(choice, "px-"),
        "choiceY": spacing(choice, "py-"),
        "choiceGap": spacing(choice, "gap-"),
        "choiceRadius": radius[value(choice, "rounded-")],
        "choiceFont": font(choice),
        "choiceRing": int(re.search(r"focus-visible\]:ring-\[?(\d+)", " ".join(choice))[1]),
        "choiceRingAlpha": int(re.search(r"focus-visible\]:ring-ring/(\d+)", " ".join(choice))[1]) / 100,
        "indicatorSize": spacing(badge, "size-"),
        "indicatorRadius": 0 if indicator == "none" else float(indicator[1:-3]),
        "shortcutSize": spacing(shortcut, "size-"),
        "shortcutFont": font(shortcut)[0],
        "shortcutRadius": radius.get(value(shortcut, "rounded-"), 0),
        "inputHeight": spacing(editor, "h-"),
    }


def code_block_metrics(source, digest):
    def classes(suffix):
        return re.search(r"^  \.cn-code-block" + suffix + r" \{\n    @apply ([^;]+);", source, re.M)[1]

    root, variant, header, content, title, actions = (
        classes(suffix) for suffix in ("", "-variant-default", "-header", "-content", "-title", "-actions")
    )

    def dimensions(small):
        scope = r"group-data-\[size=sm\]/code-block:" if small else ""
        attribute = r"data-\[size=sm\]:" if small else ""

        def value(rule, prefix, pattern, small_scope):
            match = re.search(r"(?:^| )" + small_scope + prefix + pattern, rule)
            return match[1] if match else re.search(r"(?:^| )" + prefix + pattern, rule)[1]

        padding = lambda rule: float(value(rule, "px-", r"([\d.]+)", scope)) * 4
        assert padding(header) == padding(content)
        return {
            "padding": padding(content),
            "actionOffset": float(value(actions, r"\[\[data-slot=code-block\]>&\]:top-", r"([\d.]+)", scope)) * 4,
            "radius": radius[value(root, "rounded-", r"([0-9a-z]+)", attribute)],
            "titleSize": {"sm": 14, "xs": 12}[value(title, "text-", r"(sm|xs)\b", scope)],
        }

    return {
        "sourceSHA256": digest,
        "regular": dimensions(False),
        "small": dimensions(True),
        "focusWidth": int(re.search(r"focus-visible\]:ring-\[?(\d+)", root)[1]),
        "focusAlpha": int(re.search(r"focus-visible\]:ring-ring/(\d+)", root)[1]) / 100,
        "mutedSurface": "bg-muted" in variant.split(),
    }


def chart_tooltip_metrics(source, digest):
    chart = repo / "pkg/display/testdata/shadcn-chart"
    tailwind = json.loads((chart / "manifest.json").read_text())["tailwind"]
    css = read_verified(chart / tailwind["themeArchive"], tailwind["themeSHA256"])
    rule = re.search(r"^  \.cn-chart-tooltip \{\n    @apply ([^;]+);", source, re.M)[1].split()

    def suffix(prefix, default=None):
        return next((word[len(prefix):] for word in rule if word.startswith(prefix)), default)

    shadow = re.search(r"--shadow-" + suffix("shadow-") + r": ([^;]+);", css)[1]
    layers = re.findall(r"(\d+) (-?\d+)px (-?\d+)px (-?\d+)(?:px)? rgb\(0 0 0 / ([.\d]+)\)", shadow)
    assert len(layers) == 2
    return {
        "sourceSHA256": digest,
        "paddingX": float(suffix("px-")) * 4,
        "paddingY": float(suffix("py-")) * 4,
        "gap": float(suffix("gap-")) * 4,
        "radius": radius[suffix("rounded-", "none")],
        "leading": float(re.search(r"--leading-relaxed: ([.\d]+);", css)[1]) if "text-xs/relaxed" in rule else 4 / 3,
        "popover": "bg-popover" in rule and "text-popover-foreground" in rule,
        "borderAlpha": int(suffix("border-border/", "0")) / 100,
        "lightRingAlpha": int(suffix("ring-foreground/", "0")) / 100,
        "darkRingAlpha": int(suffix("dark:ring-foreground/", suffix("ring-foreground/", "0"))) / 100,
        "shadows": [[float(value) for value in layer] for layer in layers],
    }


extractors = {
    "input": input_metrics, "otp": otp_metrics, "choice": choice_metrics, "field": field_metrics,
    "toggle": toggle_metrics, "select": select_metrics, "combobox": combobox_metrics,
    "command": command_metrics, "slider": slider_metrics, "loading": loading_metrics, "badge": badge_metrics,
    "card": card_metrics, "tabs": tabs_metrics, "accordion": accordion_metrics, "status": status_metrics,
    "modal": modal_metrics, "drawer": drawer_metrics, "popup": popup_metrics, "tooltip": tooltip_metrics,
    "item": item_metrics, "avatar": avatar_metrics, "routes": routes_metrics, "table": table_metrics,
    "button-group": button_group_metrics, "carousel": carousel_metrics, "resizable": resizable_metrics,
    "sidebar": sidebar_metrics, "toast": toast_metrics, "menu": menu_metrics, "navigation-menu": navigation_menu_metrics,
    "calendar": calendar_metrics, "bubble": bubble_metrics, "message": message_metrics, "attachment": attachment_metrics,
    "trace-marker": trace_marker_metrics, "questionnaire": questionnaire_metrics, "code-block": code_block_metrics,
    "chart-tooltip": chart_tooltip_metrics,
}
extract = extractors[sys.argv[2]] if len(sys.argv) > 2 else button_metrics
result = {}
for name, digest in sorted(sources.items()):
    path = css_dir / name
    if name == "style-vega.css" and not path.exists():
        path = repo / "pkg/control/testdata/shadcn-select/shadcn/styles" / name
    source = read_verified(path, digest)
    result[path.stem.removeprefix("style-")] = extract(source, digest)

print(json.dumps(result, indent=2, sort_keys=True))
