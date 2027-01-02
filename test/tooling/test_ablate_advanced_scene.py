import runpy
import unittest
from pathlib import Path


MODULE = runpy.run_path(str((Path(__file__).resolve().parents[2] / 'tools/ablate-advanced-scene.py')))


class AdvancedSceneAblationTests(unittest.TestCase):
    def test_unique_replacement_refuses_missing_or_duplicate_markers(self):
        replace_once = MODULE['replace_once']
        self.assertEqual(replace_once('abc', 'b', 'X'), 'aXc')
        with self.assertRaises(ValueError):
            replace_once('abc', 'z', 'X')
        with self.assertRaises(ValueError):
            replace_once('abbc', 'b', 'X')

    def test_bridge_variants_are_bounded_and_leave_source_unchanged(self):
        source = MODULE['BRIDGE'].read_text(encoding='utf-8')
        baseline = MODULE['bridge_variant'](source, 'baseline')
        clear = MODULE['bridge_variant'](source, 'clear')
        no_shader = MODULE['bridge_variant'](source, 'no-shader')
        self.assertIn('scene.frameOverlay()', baseline)
        self.assertIn('scene.frame()', clear)
        self.assertIn('gui.shaderDrawRaster', baseline)
        self.assertNotIn('gui.shaderDrawRaster', no_shader)
        self.assertIn('scene.frameOverlay()', source)
        with self.assertRaises(ValueError):
            MODULE['bridge_variant'](source, 'typo')


if __name__ == '__main__':
    unittest.main()
