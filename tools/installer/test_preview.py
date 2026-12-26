import unittest
import subprocess
import sys
import tempfile
from pathlib import Path
import xml.etree.ElementTree as ET

import preview


class ScenePreviewTests(unittest.TestCase):
    def test_shapes_and_escaped_text(self):
        scene = [
            {"shape": "rect", "x": 0, "y": 0, "width": 5, "height": 5, "color": 0},
            {"shape": "roundedRect", "x": 1, "y": 1, "width": 3, "height": 3, "radius": 1, "color": 1},
            {"shape": "line", "x1": 0, "y1": 0, "x2": 1, "y2": 1, "color": 2},
            {"shape": "polygon", "points": [{"x": 0, "y": 0}, {"x": 1, "y": 0}, {"x": 1, "y": 1}], "color": 3},
            {"shape": "ellipse", "cx": 2, "cy": 2, "rx": 1, "ry": 1, "color": 4},
            {"shape": "text", "x": 0, "y": 0, "text": "<A & B>", "size": 12, "weight": 700, "color": 5},
        ]
        svg = preview.render_svg(scene, 10, 10)
        root = ET.fromstring(svg)
        self.assertEqual(len(root), 6)
        self.assertEqual(root[-1].text, "<A & B>")
        self.assertEqual(root[-1].get("font-weight"), "700")

    def test_texture_atlas_is_reproducible(self):
        root = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory() as tmp:
            generated = Path(tmp) / 'atlas.oak'
            subprocess.run([sys.executable, str(root / 'tools/installer/flurry_texture.py'), '--output', str(generated)], check=True)
            self.assertEqual(generated.read_bytes(), (root / 'lib/flurry-texture.oak').read_bytes())

    def test_unknown_shape_fails(self):
        with self.assertRaises(ValueError):
            preview.render_svg([{"shape": "mystery", "color": 0}], 10, 10)


if __name__ == "__main__":
    unittest.main()
