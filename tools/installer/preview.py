#!/usr/bin/env python3
"""Export the real Oak installer scene as SVG, with a small shader ablation.

This renders scene geometry, not native font metrics or a native screenshot.
"""
import argparse
import html
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]


def rgb(value):
    return f"#{value & 255:02x}{(value >> 8) & 255:02x}{(value >> 16) & 255:02x}"


def render_svg(scene, width, height):
    out = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}">']
    for op in scene:
        color = rgb(op["color"])
        if op["shape"] == "rect":
            out.append(f'<rect x="{op["x"]}" y="{op["y"]}" width="{op["width"]}" height="{op["height"]}" fill="{color}"/>')
        elif op["shape"] == "roundedRect":
            out.append(f'<rect x="{op["x"]}" y="{op["y"]}" width="{op["width"]}" height="{op["height"]}" rx="{op["radius"]}" fill="{color}"/>')
        elif op["shape"] == "line":
            out.append(f'<line x1="{op["x1"]}" y1="{op["y1"]}" x2="{op["x2"]}" y2="{op["y2"]}" stroke="{color}"/>')
        elif op["shape"] == "polyline":
            points = " ".join(f'{p["x"]},{p["y"]}' for p in op["points"])
            out.append(f'<polyline points="{points}" fill="none" stroke="{color}"/>')
        elif op["shape"] == "polygon":
            points = " ".join(f'{p["x"]},{p["y"]}' for p in op["points"])
            out.append(f'<polygon points="{points}" fill="{color}"/>')
        elif op["shape"] == "ellipse":
            out.append(f'<ellipse cx="{op["cx"]}" cy="{op["cy"]}" rx="{op["rx"]}" ry="{op["ry"]}" fill="{color}"/>')
        elif op["shape"] == "text":
            out.append(f'<text x="{op["x"]}" y="{op["y"] + op["size"]}" fill="{color}" font-family="DejaVu Sans, sans-serif" font-size="{op["size"]}" font-weight="{op.get("weight", 400)}">{html.escape(op["text"])}</text>')
        else:
            raise ValueError(f'unsupported shape {op["shape"]!r}')
    return "\n".join(out + ["</svg>", ""])


def render_png(scene, width, height, path=None):
    # Optional, for offline previews; actual native font rendering varies.
    from PIL import Image, ImageDraw, ImageFont
    image = Image.new("RGB", (width, height))
    draw = ImageDraw.Draw(image)
    fonts = {}
    # The Windows backend scales one low-resolution DIB in GDI's HALFTONE
    # mode. Bilinear resizing is an offline approximation, not a screenshot.
    pixels = [op for op in scene if op.get("pixel")]
    background = None
    pasted = False
    if pixels:
        scale = pixels[0]["height"]
        base = rgb(scene[0]["color"])
        background = Image.new("RGB", (width // scale, height // scale), base)
        bgdraw = ImageDraw.Draw(background)
        for op in pixels:
            x, y, w, h = (op[k] // scale for k in ("x", "y", "width", "height"))
            bgdraw.rectangle((x, y, x + w - 1, y + h - 1), fill=rgb(op["color"]))
        background = background.resize((width, height), Image.Resampling.BILINEAR)
    for op in scene:
        if op.get("pixel"):
            if not pasted:
                image.paste(background)
                pasted = True
            continue
        color = rgb(op["color"])
        if op["shape"] == "rect":
            x, y, w, h = (op[k] for k in ("x", "y", "width", "height"))
            draw.rectangle((x, y, x + w - 1, y + h - 1), fill=color)
        elif op["shape"] == "roundedRect":
            x, y, w, h = (op[k] for k in ("x", "y", "width", "height"))
            draw.rounded_rectangle((x, y, x+w-1, y+h-1), radius=op["radius"], fill=color)
        elif op["shape"] == "line":
            draw.line((op["x1"], op["y1"], op["x2"], op["y2"]), fill=color)
        elif op["shape"] == "polyline":
            draw.line([(p["x"], p["y"]) for p in op["points"]], fill=color, width=1)
        elif op["shape"] == "polygon":
            draw.polygon([(p["x"], p["y"]) for p in op["points"]], fill=color)
        elif op["shape"] == "ellipse":
            x, y, rx, ry = (op[k] for k in ("cx", "cy", "rx", "ry"))
            draw.ellipse((x-rx, y-ry, x+rx, y+ry), fill=color)
        elif op["shape"] == "text":
            size = op["size"]
            weight = op.get("weight", 400)
            key = size, weight
            if key not in fonts:
                font = "DejaVuSans-Bold.ttf" if weight >= 600 else "DejaVuSans.ttf"
                fonts[key] = ImageFont.truetype(font, size)
            draw.text((op["x"], op["y"]), op["text"], fill=color, font=fonts[key])
        else:
            raise ValueError(f'unsupported shape {op["shape"]!r}')
    if path is not None:
        image.save(path)
    return image


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True, help="new output directory")
    parser.add_argument("--png", action="store_true", help="also write PNGs (requires Pillow and DejaVu Sans)")
    parser.add_argument("--gif", action="store_true", help="also write a looping animation (requires Pillow)")
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=False)
    with tempfile.TemporaryDirectory() as td:
        exe = Path(td) / ("magnolia.exe" if os.name == "nt" else "magnolia")
        subprocess.run(["go", "build", "-o", str(exe), "."], cwd=ROOT, check=True)
        raw = subprocess.check_output([str(exe), "--no-hints", "-b", "tools/installer/preview.oak"], cwd=ROOT, text=True)
    result = json.loads(raw)
    frames = result.pop("frames")
    for name in ("flat", "shader"):
        (args.output / f"{name}.svg").write_text(render_svg(result[name]["scene"], result["width"], result["height"]))
        if args.png:
            render_png(result[name]["scene"], result["width"], result["height"], args.output / f"{name}.png")
        result[name]["operations"] = len(result[name].pop("scene"))
    if args.png:
        for index in (7, 15, 23, 31):
            render_png(frames[index], result["width"], result["height"], args.output / f"phase-{index:02d}.png")
    if args.gif:
        images = [render_png(frame, result["width"], result["height"]) for frame in frames]
        images[0].save(args.output / "animation.gif", save_all=True, append_images=images[1:], duration=200, loop=0, optimize=False)
    (args.output / "ablation.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))
    print("Timing includes simulation, software rendering and scene construction for shaded frames; it excludes native drawing and installer startup.")


if __name__ == "__main__":
    main()
