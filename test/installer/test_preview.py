import unittest
import importlib.util
import xml.etree.ElementTree as ET

from pathlib import Path

spec = importlib.util.spec_from_file_location(
    "preview", Path(__file__).resolve().parents[2] / "tools/installer/preview.py")
preview = importlib.util.module_from_spec(spec)
spec.loader.exec_module(preview)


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

    @unittest.skipUnless(importlib.util.find_spec("PIL"), "Pillow not installed")
    def test_background_preview_interpolates_pixels(self):
        scene = [
            {"shape": "rect", "x": 0, "y": 0, "width": 4, "height": 2, "color": 0},
            {"shape": "rect", "x": 0, "y": 0, "width": 2, "height": 2, "color": 255, "pixel": True},
        ]
        image = preview.render_png(scene, 4, 2)
        self.assertEqual(image.getpixel((0, 0)), (255, 0, 0))
        self.assertGreater(image.getpixel((1, 0))[0], image.getpixel((2, 0))[0])
        self.assertGreater(image.getpixel((2, 0))[0], 0)
        self.assertEqual(image.getpixel((3, 0)), (0, 0, 0))

    def test_unknown_shape_fails(self):
        with self.assertRaises(ValueError):
            preview.render_svg([{"shape": "mystery", "color": 0}], 10, 10)


if __name__ == "__main__":
    unittest.main()
