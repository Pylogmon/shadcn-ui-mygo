"""Print button fixture metrics from a directory of verified shadcn CSS."""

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


result = {}
for name, digest in sorted(sources.items()):
    path = css_dir / name
    if name == "style-vega.css" and not path.exists():
        path = repo / "pkg/control/testdata/shadcn-select/shadcn/styles" / name
    source = read_verified(path, digest)
    result[path.stem.removeprefix("style-")] = button_metrics(source, digest)

print(json.dumps(result, indent=2, sort_keys=True))
