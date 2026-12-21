import importlib.util
from pathlib import Path
import shutil
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
SPEC = importlib.util.spec_from_file_location(
    "build_pages_landing", ROOT / "scripts" / "build-pages-landing.py"
)
MODULE = importlib.util.module_from_spec(SPEC)
assert SPEC.loader is not None
SPEC.loader.exec_module(MODULE)


class BuildPagesLandingTests(unittest.TestCase):
    def test_adapt_strips_server_links_preserves_start_and_drops_status(self):
        with tempfile.TemporaryDirectory() as tmp:
            site = Path(tmp) / "_site"
            shutil.copytree(ROOT / "landing", site)
            MODULE.adapt(site, "/NeoRouter")

            self.assertFalse((site / "status.html").exists())
            index = (site / "index.html").read_text(encoding="utf-8")
            self.assertIn('data-static-pages="true"', index)
            self.assertIn(MODULE.INSTALL_URL, index)
            self.assertNotIn('href="/status"', index)
            self.assertNotIn('href="/app"', index)

            not_found = (site / "404.html").read_text(encoding="utf-8")
            self.assertIn('href="/NeoRouter/css/site.css"', not_found)
            self.assertIn('src="/NeoRouter/js/cookie-notice.js"', not_found)
            self.assertNotIn('href="/NeoRouter/status"', not_found)
            self.assertNotIn('href="/NeoRouter/app"', not_found)

    def test_adapt_root_base_path(self):
        with tempfile.TemporaryDirectory() as tmp:
            site = Path(tmp) / "_site"
            shutil.copytree(ROOT / "landing", site)
            MODULE.adapt(site, "")

            downloads = (site / "downloads.html").read_text(encoding="utf-8")
            self.assertIn('data-static-pages="true"', downloads)
            self.assertNotIn('href="/status"', downloads)
            self.assertNotIn('href="/app"', downloads)

    def test_rejects_invalid_base_paths(self):
        for bad in ("NeoRouter", "//evil.example", "/a/../b", "/a?b=1"):
            with self.assertRaises(ValueError):
                MODULE.pages_prefix(bad)


if __name__ == "__main__":
    unittest.main()
