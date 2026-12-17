"""python -m unittest discover -s test/landing -p 'test_pages_export.py'"""
import importlib.util
import shutil
import tempfile
import unittest
from html.parser import HTMLParser
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location("prepare_pages", ROOT / "scripts/prepare-pages.py")
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.values = []

    def handle_starttag(self, tag, attrs):
        self.values.extend(v for k, v in attrs if k in {"href", "src", "content"} and v)


class PagesExportTest(unittest.TestCase):
    def test_project_prefix_and_custom_domain(self):
        for base in ("/NeoRouter/", "/"):
            with self.subTest(base=base), tempfile.TemporaryDirectory() as temp:
                site = Path(temp)
                shutil.copytree(ROOT / "landing", site, dirs_exist_ok=True)
                module.prepare(site, "https://example.test" + base)
                for name in ("index", "downloads", "404", "status"):
                    source = (site / (name + ".html")).read_text()
                    links = Links()
                    links.feed(source)
                    for url in links.values:
                        if url.startswith("/"):
                            self.assertTrue(url.startswith(base), (name, url, base))
                            self.assertNotIn(url[len(base):], ("app", "status"))
                    if name in ("index", "downloads"):
                        self.assertIn(base + "api/", links.values)
                    if name == "status":
                        self.assertNotIn("status.js", source)
                    if name == "404":
                        self.assertIn('<base href="' + base + '">', source)
        self.assertIn('href="/status"', (ROOT / 'landing/index.html').read_text())
