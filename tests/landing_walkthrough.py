"""Smoke-test the static landing page: pip install playwright; playwright install chromium; python tests/landing_walkthrough.py"""
import functools
import os
import threading
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import sync_playwright


class QuietHandler(SimpleHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass


def check_page(browser, url, width, motion, javascript):
    page = browser.new_page(viewport={"width": width, "height": 845}, reduced_motion=motion,
                            java_script_enabled=javascript)
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    try:
        page.goto(url, wait_until="networkidle")
        assert page.locator("h1").is_visible()
        assert page.get_by_role("link", name="Download NeoRouter").get_attribute("href") == "downloads.html"
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        if javascript:
            for label, outcome in [
                ("Provider busy", "Another eligible model answers"),
                ("Budget reached", "Request stops before a paid call"),
                ("Free first", "An available free model answers"),
            ]:
                page.get_by_role("radio", name=label).check()
                assert page.locator("[data-route-result]").inner_text() == outcome
            page.get_by_role("radio", name="Free first").press("ArrowRight")
            assert page.locator("[data-route-result]").inner_text() == "Another eligible model answers"
            if width < 500:
                page.get_by_role("button", name="Open menu").click()
                assert page.get_by_role("button", name="Close menu").get_attribute("aria-expanded") == "true"
            if motion == "reduce":
                assert page.locator("h1").evaluate("e => getComputedStyle(e).transitionDuration") == "0s"
                assert page.locator(".route-path li").evaluate_all("nodes => nodes.every(node => !node.getAnimations().length)")
        else:
            assert page.locator("h1").evaluate("e => Number(getComputedStyle(e).opacity)") == 1
            assert not page.locator("[data-route-controls]").is_visible()
        assert not errors, errors
        ms = page.evaluate("Math.round(performance.getEntriesByType('navigation')[0].loadEventEnd)")
        print(f"{width}px, motion={motion}, javascript={javascript}: pass (local load {ms}ms)")
    finally:
        page.close()


if __name__ == "__main__":
    root = Path(__file__).resolve().parents[1]
    with ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(QuietHandler, directory=root / "landing")) as server:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        try:
            with sync_playwright() as playwright:
                browser = playwright.chromium.launch(executable_path=os.getenv("CHROMIUM_PATH"))
                for variant in [(320, "reduce", True), (360, "reduce", True), (390, "no-preference", True),
                                (1440, "no-preference", True), (360, "no-preference", False)]:
                    check_page(browser, f"http://127.0.0.1:{server.server_port}/", *variant)
                browser.close()
        finally:
            server.shutdown()
