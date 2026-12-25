#!/usr/bin/env python3
"""Export the real Oak installer scene as SVG, with a small shader ablation.

This renders scene geometry, not native font metrics or a native screenshot.
"""
import argparse
import html
import json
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
        elif op["shape"] == "ellipse":
            out.append(f'<ellipse cx="{op["cx"]}" cy="{op["cy"]}" rx="{op["rx"]}" ry="{op["ry"]}" fill="{color}"/>')
        elif op["shape"] == "text":
            out.append(f'<text x="{op["x"]}" y="{op["y"] + op["size"]}" fill="{color}" font-family="DejaVu Sans, sans-serif" font-size="{op["size"]}">{html.escape(op["text"])}</text>')
        else:
            raise ValueError(f'unsupported shape {op["shape"]!r}')
    return "\n".join(out + ["</svg>", ""])


def render_png(scene, width, height, path):
    # Optional, for offline previews; actual native font rendering varies.
    from PIL import Image, ImageDraw, ImageFont
    image = Image.new("RGB", (width, height))
    draw = ImageDraw.Draw(image)
    fonts = {}
    for op in scene:
        color = rgb(op["color"])
        if op["shape"] == "rect":
            x, y, w, h = (op[k] for k in ("x", "y", "width", "height"))
            draw.rectangle((x, y, x + w - 1, y + h - 1), fill=color)
        elif op["shape"] == "ellipse":
            x, y, rx, ry = (op[k] for k in ("cx", "cy", "rx", "ry"))
            draw.ellipse((x-rx, y-ry, x+rx, y+ry), fill=color)
        elif op["shape"] == "text":
            size = op["size"]
            if size not in fonts:
                fonts[size] = ImageFont.truetype("DejaVuSans.ttf", size)
            draw.text((op["x"], op["y"]), op["text"], fill=color, font=fonts[size])
    image.save(path)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True, help="new output directory")
    parser.add_argument("--png", action="store_true", help="also write PNGs (requires Pillow and DejaVu Sans)")
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=False)
    with tempfile.TemporaryDirectory() as td:
        exe = Path(td) / "magnolia"
        subprocess.run(["go", "build", "-o", str(exe), "."], cwd=ROOT, check=True)
        raw = subprocess.check_output([str(exe), "--no-hints", "-b", "tools/installer/preview.oak"], cwd=ROOT, text=True)
    result = json.loads(raw)
    for name in ("flat", "shader"):
        (args.output / f"{name}.svg").write_text(render_svg(result[name]["scene"], result["width"], result["height"]))
        if args.png:
            render_png(result[name]["scene"], result["width"], result["height"], args.output / f"{name}.png")
        result[name]["operations"] = len(result[name].pop("scene"))
    (args.output / "ablation.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))
    print("Timing includes scene construction only, not native drawing or installer startup.")


if __name__ == "__main__":
    main()
