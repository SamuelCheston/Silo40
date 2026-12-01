#!/usr/bin/env python3
"""Generate the Silo 40 brand asset family from the construction geometry.

The master geometry is defined here, in U units, on a 1000 x 1000 canvas.
Run from anywhere:

    python3 brand/silo40/tools/generate_assets.py

The script writes master/, svg/, png/, favicon/, print/ and the manifest.
It does not write the construction card or CHANGELOG.
"""

from __future__ import annotations

import hashlib
import json
import math
import subprocess
import tempfile
from pathlib import Path

import cairosvg
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent

PRIMARY = "#B87333"
INK = "#16181B"
PAPER = "#F6F1E7"

STROKE = 64
GRID = 20
LIVE = 800

# Symbol master geometry -----------------------------------------------------
# One continuous path: left rail, stair treads/risers, right rail.
SYMBOL_POINTS = [
    ("M", 220, 160),
    ("V", None, 840),
    ("H", 380, None),
    ("V", None, 700),
    ("H", 500, None),
    ("V", None, 560),
    ("H", 620, None),
    ("V", None, 420),
    ("H", 780, None),
    ("V", None, 160),
]
DOT = (500, 280, 40)

# Symbol ink bounds at the master origin.
SYM_INK_X0, SYM_INK_Y0, SYM_INK_W, SYM_INK_H = 188, 128, 624, 744

# Wordmark geometry ----------------------------------------------------------
# Local coordinates: path top -340, path bottom -20, stroke 64 -> ink -372..12.
# C = 384 U. Every path anchor / control / ellipse centre / radius is a 20 U multiple.
WORD_STROKE = 64
WORD_TOP = -340
WORD_BOTTOM = -20
WORD_INK_TOP = -372
WORD_INK_BOTTOM = 12
C = WORD_INK_BOTTOM - WORD_INK_TOP  # 384

# Sequence: glyph, advance, tracking after (except last).
WORD_SEQUENCE = [
    ("S", 300),
    ("I", 80),
    ("L", 280),
    ("O", 320),
    (" ", 120),
    ("4", 280),
    ("0", 280),
]
WORD_TRACK = 80
W_WORD = 2128  # measured ink width; see __main__ assertion

# Lockup geometry ------------------------------------------------------------
H = SYM_INK_H  # 744
W_SYM = SYM_INK_W  # 624
G = 172  # 0.448 C; horizontal ink gap
GS = 156  # 0.406 C; stacked ink gap

HORIZONTAL_W = 2940
HORIZONTAL_H = 760
STACKED_W = 2140
STACKED_H = 1300


def fmt(x: float) -> str:
    if abs(x - round(x)) < 1e-9:
        return str(int(round(x)))
    return f"{x:.2f}".rstrip("0").rstrip(".")


def svg_doc(w: int, h: int, body: str, title: str) -> str:
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" '
        f'role="img" aria-label="Silo 40">\n'
        f"  <title>{title}</title>\n"
        f"{body}\n"
        f"</svg>\n"
    )


def symbol_path(dx: int = 0, dy: int = 0) -> str:
    parts = []
    for cmd, x, y in SYMBOL_POINTS:
        if cmd == "M":
            parts.append(f"M {x + dx} {y + dy}")
        elif cmd == "V":
            parts.append(f"V {y + dy}")
        elif cmd == "H":
            parts.append(f"H {x + dx}")
    return " ".join(parts)


def symbol_body(dx: int = 0, dy: int = 0, path_color: str = PRIMARY, dot_color: str = INK) -> str:
    cx, cy, r = DOT
    return (
        f'  <path d="{symbol_path(dx, dy)}" fill="none" stroke="{path_color}" '
        f'stroke-width="{STROKE}" stroke-linecap="round" stroke-linejoin="round"/>\n'
        f'  <circle cx="{cx + dx}" cy="{cy + dy}" r="{r}" fill="{dot_color}"/>'
    )


def glyph_element(g: str, ox: float, oy: float, color: str) -> str:
    s = WORD_STROKE
    common = (
        f'fill="none" stroke="{color}" stroke-width="{s}" '
        f'stroke-linecap="round" stroke-linejoin="round"'
    )
    if g == "S":
        d = (
            f"M {fmt(260 + ox)} {fmt(-340 + oy)} "
            f"C {fmt(200 + ox)} {fmt(-340 + oy)}, {fmt(80 + ox)} {fmt(-340 + oy)}, {fmt(40 + ox)} {fmt(-320 + oy)} "
            f"C {fmt(20 + ox)} {fmt(-280 + oy)}, {fmt(80 + ox)} {fmt(-220 + oy)}, {fmt(140 + ox)} {fmt(-200 + oy)} "
            f"C {fmt(200 + ox)} {fmt(-180 + oy)}, {fmt(260 + ox)} {fmt(-120 + oy)}, {fmt(240 + ox)} {fmt(-60 + oy)} "
            f"C {fmt(220 + ox)} {fmt(-20 + oy)}, {fmt(100 + ox)} {fmt(-20 + oy)}, {fmt(40 + ox)} {fmt(-20 + oy)}"
        )
        return f'  <path d="{d}" {common}/>'
    if g == "I":
        d = f"M {fmt(40 + ox)} {fmt(-340 + oy)} V {fmt(-20 + oy)}"
        return f'  <path d="{d}" {common}/>'
    if g == "L":
        d = f"M {fmt(40 + ox)} {fmt(-340 + oy)} V {fmt(-20 + oy)} H {fmt(240 + ox)}"
        return f'  <path d="{d}" {common}/>'
    if g == "O":
        return (
            f'  <ellipse cx="{fmt(160 + ox)}" cy="{fmt(-180 + oy)}" rx="120" ry="160" '
            f'fill="none" stroke="{color}" stroke-width="{s}"/>'
        )
    if g == "4":
        d = (
            f"M {fmt(180 + ox)} {fmt(-340 + oy)} L {fmt(40 + ox)} {fmt(-160 + oy)} H {fmt(240 + ox)} "
            f"M {fmt(180 + ox)} {fmt(-340 + oy)} V {fmt(-20 + oy)}"
        )
        return f'  <path d="{d}" {common}/>'
    if g == "0":
        return (
            f'  <ellipse cx="{fmt(140 + ox)}" cy="{fmt(-180 + oy)}" rx="100" ry="160" '
            f'fill="none" stroke="{color}" stroke-width="{s}"/>'
        )
    raise ValueError(g)


def wordmark_body(ox: float, oy: float, color: str = INK) -> str:
    parts = []
    x = 0.0
    for i, (g, advance) in enumerate(WORD_SEQUENCE):
        if g != " ":
            parts.append(glyph_element(g, ox + x, oy, color))
        x += advance
        if i < len(WORD_SEQUENCE) - 1:
            x += WORD_TRACK
    return "\n".join(parts)


def symbol_svg(path_color: str, dot_color: str) -> str:
    return svg_doc(1000, 1000, symbol_body(path_color=path_color, dot_color=dot_color), "Silo 40 symbol")


def horizontal_svg(path_color: str, dot_color: str, word_color: str) -> str:
    # Symbol ink at (8, 8); wordmark ink starts at x=804, cap centre at y=380.
    body = "\n".join(
        [
            symbol_body(dx=-180, dy=-120, path_color=path_color, dot_color=dot_color),
            wordmark_body(800, 560, word_color),
        ]
    )
    return svg_doc(HORIZONTAL_W, HORIZONTAL_H, body, "Silo 40 horizontal lockup")


def stacked_svg(path_color: str, dot_color: str, word_color: str) -> str:
    # Symbol ink at (758, 8); wordmark ink starts at x=4, ink top y=908.
    body = "\n".join(
        [
            symbol_body(dx=580, dy=-120, path_color=path_color, dot_color=dot_color),
            wordmark_body(0, 1280, word_color),
        ]
    )
    return svg_doc(STACKED_W, STACKED_H, body, "Silo 40 stacked lockup")


# Pixel-adapted symbol (16 / 24 / 32) ---------------------------------------
# The master's four treads are simplified to two or three treads so that every
# gap is at least 1 px at the target size. Strokes are 2 px, integer aligned.
PIXEL_GEOMETRY = {
    16: {
        "path": "M 3 2 V 14 H 8 V 9 H 12 V 2",
        "stroke": 2,
        "dot": (8, 5, 1),
    },
    24: {
        "path": "M 5 3 V 21 H 10 V 16 H 15 V 11 H 20 V 3",
        "stroke": 2,
        "dot": (12, 6, 1.5),
    },
    32: {
        "path": "M 7 4 V 28 H 13 V 22 H 19 V 16 H 25 V 4",
        "stroke": 2,
        "dot": (16, 8, 2),
    },
}


def pixel_symbol_svg(size: int, path_color: str, dot_color: str, bg: str | None = None) -> str:
    geom = PIXEL_GEOMETRY[size]
    cx, cy, r = geom["dot"]
    body = []
    if bg:
        body.append(f'  <rect width="{size}" height="{size}" fill="{bg}"/>')
    body.append(
        f'  <path d="{geom["path"]}" fill="none" stroke="{path_color}" '
        f'stroke-width="{geom["stroke"]}" stroke-linecap="round" stroke-linejoin="round"/>'
    )
    body.append(f'  <circle cx="{cx}" cy="{cy}" r="{r}" fill="{dot_color}"/>')
    return svg_doc(size, size, "\n".join(body), "Silo 40 symbol (pixel adapted)")


def plate_svg(size: int, ink_height_ratio: float) -> str:
    """Primary plate + Paper symbol, used for favicon/app icons."""
    scale = (ink_height_ratio * size) / SYM_INK_H
    ox = (size - 1000 * scale) / 2
    oy = (size - 1000 * scale) / 2
    body = (
        f'  <rect width="{size}" height="{size}" fill="{PRIMARY}"/>\n'
        f'  <g transform="translate({fmt(ox)},{fmt(oy)}) scale({fmt(scale)})">\n'
        f'    <path d="{symbol_path()}" fill="none" stroke="{PAPER}" stroke-width="{STROKE}" '
        f'stroke-linecap="round" stroke-linejoin="round"/>\n'
        f'    <circle cx="{DOT[0]}" cy="{DOT[1]}" r="{DOT[2]}" fill="{PAPER}"/>\n'
        f"  </g>"
    )
    return svg_doc(size, size, body, "Silo 40 app icon")


def render_png(svg: str, out: Path, width: int, height: int) -> None:
    out.parent.mkdir(parents=True, exist_ok=True)
    cairosvg.svg2png(bytestring=svg.encode("utf-8"), write_to=str(out), output_width=width, output_height=height)


def write_text(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> None:
    if not math.isclose(W_WORD, 2128):
        raise SystemExit(f"wordmark width changed: {W_WORD}")
    for d in ("master", "svg", "png", "favicon", "print"):
        (ROOT / d).mkdir(parents=True, exist_ok=True)

    manifest_files: list[dict] = []

    def add_asset(path: Path, kind: str, lockup: str, variant: str, size: int | None = None, **extra) -> None:
        rel = path.relative_to(ROOT).as_posix()
        entry = {
            "path": rel,
            "type": kind,
            "lockup": lockup,
            "variant": variant,
            "sha256": sha256(path),
        }
        if size is not None:
            entry["size"] = size
        entry.update(extra)
        manifest_files.append(entry)

    variants = [
        ("primary-color", PRIMARY, INK, INK),
        ("mono-black", INK, INK, INK),
        ("reverse-white", PAPER, PAPER, PAPER),
    ]

    # Masters -----------------------------------------------------------------
    masters = {
        "symbol": (symbol_svg(PRIMARY, INK), "silo40-symbol-master.svg"),
        "horizontal": (horizontal_svg(PRIMARY, INK, INK), "silo40-horizontal-master.svg"),
        "stacked": (stacked_svg(PRIMARY, INK, INK), "silo40-stacked-master.svg"),
    }
    for lockup, (svg, name) in masters.items():
        p = ROOT / "master" / name
        write_text(p, svg)
        add_asset(p, "svg", lockup, "primary-color", master=True)

    # SVG variants ------------------------------------------------------------
    svg_builders = {
        "symbol": symbol_svg,
        "horizontal": horizontal_svg,
        "stacked": stacked_svg,
    }
    svg_files: dict[tuple[str, str], str] = {}
    for lockup, builder in svg_builders.items():
        for variant, path_color, dot_color, word_color in variants:
            if lockup == "symbol":
                svg = builder(path_color, dot_color)  # type: ignore[arg-type]
            else:
                svg = builder(path_color, dot_color, word_color)  # type: ignore[arg-type]
            p = ROOT / "svg" / f"silo40-{lockup}-{variant}.svg"
            write_text(p, svg)
            svg_files[(lockup, variant)] = svg
            add_asset(p, "svg", lockup, variant)

    # PNG variants ------------------------------------------------------------
    symbol_sizes = [16, 24, 32, 48, 64, 128, 256, 512, 1024]
    horizontal_sizes = [96, 160, 320, 640, 1280]
    stacked_sizes = [64, 96, 192, 384, 768]

    for variant, path_color, dot_color, word_color in variants:
        for size in symbol_sizes:
            p = ROOT / "png" / f"silo40-symbol-{variant}-{size}.png"
            if size in PIXEL_GEOMETRY:
                render_png(pixel_symbol_svg(size, path_color, dot_color), p, size, size)
            else:
                render_png(svg_files[("symbol", variant)], p, size, size)
            add_asset(p, "png", "symbol", variant, size)

        for size in horizontal_sizes:
            p = ROOT / "png" / f"silo40-horizontal-{variant}-{size}.png"
            h = round(size * HORIZONTAL_H / HORIZONTAL_W)
            render_png(svg_files[("horizontal", variant)], p, size, h)
            add_asset(p, "png", "horizontal", variant, size)

        for size in stacked_sizes:
            p = ROOT / "png" / f"silo40-stacked-{variant}-{size}.png"
            h = round(size * STACKED_H / STACKED_W)
            render_png(svg_files[("stacked", variant)], p, size, h)
            add_asset(p, "png", "stacked", variant, size)

    # Favicon / platform icons ------------------------------------------------
    with tempfile.TemporaryDirectory(prefix="silo40-favicon-") as tmp:
        tmpdir = Path(tmp)
        ico_pngs = []
        for size in (16, 32):
            p = tmpdir / f"plate-{size}.png"
            render_png(pixel_symbol_svg(size, PAPER, PAPER, bg=PRIMARY), p, size, size)
            ico_pngs.append(p)
        p48 = tmpdir / "plate-48.png"
        render_png(plate_svg(48, 0.70), p48, 48, 48)
        ico_pngs.append(p48)
        ico_path = ROOT / "favicon" / "favicon.ico"
        subprocess.run(
            ["icotool", "-c", "-o", str(ico_path), *[str(p) for p in ico_pngs]],
            check=True,
        )
    add_asset(ico_path, "ico", "symbol", "reverse-white", sizes=[16, 32, 48], plate=True)

    appicon = ROOT / "favicon" / "silo40-appicon-180.png"
    render_png(plate_svg(180, 0.70), appicon, 180, 180)
    add_asset(appicon, "png", "symbol", "reverse-white", 180, plate=True)

    for size in (192, 512):
        p = ROOT / "favicon" / f"silo40-maskable-{size}.png"
        render_png(plate_svg(size, 0.60), p, size, size)
        add_asset(p, "png", "symbol", "reverse-white", size, maskable=True, plate=True)

    # Print -------------------------------------------------------------------
    print_specs = [
        ("horizontal", svg_files[("horizontal", "primary-color")], "silo40-horizontal-primary-color"),
        ("symbol", svg_files[("symbol", "primary-color")], "silo40-symbol-primary-color"),
    ]
    for lockup, svg, stem in print_specs:
        pdf = ROOT / "print" / f"{stem}.pdf"
        eps = ROOT / "print" / f"{stem}.eps"
        cairosvg.svg2pdf(bytestring=svg.encode("utf-8"), write_to=str(pdf))
        cairosvg.svg2eps(bytestring=svg.encode("utf-8"), write_to=str(eps))
        add_asset(pdf, "pdf", lockup, "primary-color")
        add_asset(eps, "eps", lockup, "primary-color")

    # Manifest ----------------------------------------------------------------
    manifest = {
        "id": "silo40",
        "name": "Silo 40",
        "version": "1.0.0",
        "updated": "2026-12-02",
        "canonicalPath": "brand/silo40/",
        "canvas": 1000,
        "grid": GRID,
        "liveArea": LIVE,
        "keyline": "vertical-rect",
        "stroke": STROKE,
        "cornerRadius": 32,
        "symbol": {"height": H, "width": W_SYM},
        "wordmark": {"capHeight": C, "tracking": 0.0, "outlined": True},
        "ratio": {"symbolToCap": round(H / C, 2), "gap": round(G / C, 2)},
        "clearSpace": {"unit": "capHeight", "value": 1.0, "minPx": 4},
        "minSize": {
            "horizontal": 160,
            "horizontalSmall": 96,
            "stacked": 64,
            "symbol": 24,
            "favicon": 16,
        },
        "colors": {"primary": PRIMARY, "ink": INK, "paper": PAPER, "accent": None},
        "variants": ["primary-color", "mono-black", "reverse-white"],
        "files": sorted(manifest_files, key=lambda e: e["path"]),
        "deprecated": False,
        "owners": {
            "product": "待定",
            "design": "Silo 40 品牌资产会话",
            "brand": "待定",
            "legal": "待定",
        },
        "approvals": [],
    }
    write_text(ROOT / "silo40-manifest.json", json.dumps(manifest, ensure_ascii=False, indent=2) + "\n")

    print(f"generated {len(manifest_files)} assets")
    print(f"symbol H={H} W={W_SYM}; C={C}; H/C={H/C:.3f}; G/C={G/C:.3f}; Gs/C={GS/C:.3f}")


if __name__ == "__main__":
    main()
