"""Adapt an assembled *static* Pages artifact, never the self-hosted landing tree."""
import argparse
import html
import re
from pathlib import Path
from urllib.parse import urlsplit


def prepare(site: Path, url: str) -> None:
    base = html.escape(urlsplit(url).path.rstrip("/") + "/", quote=True)
    for name in ("index.html", "downloads.html", "404.html"):
        file = site / name
        source = file.read_text()
        # A GitHub Pages 404 is served at the *unmatched* URL, possibly deep
        # inside a project. Always resolve all bundled assets against the site.
        if name == "404.html":
            source = source.replace("<head>", f'<head>\n  <base href="{base}">', 1)
        for prefix in ("assets/", "js/", "css/"):
            source = source.replace(f'="/{prefix}', f'="{base}{prefix}')
        source = source.replace('content="/app/icons/Icon-512.png"', f'content="{base}assets/favicon.png"')
        source = source.replace('href="/"', f'href="{base}"')
        source = source.replace('href="/api/docs"', f'href="{base}api/"')
        # Status is per install, and a Pages origin has no accounts or API.
        source = re.sub(r'<a\b[^>]*href="/status"[^>]*>[^<]*</a>', '', source)
        source = re.sub(r'<a\b[^>]*class="[^"]*\bsignin\b[^"]*"[^>]*>[^<]*</a>', '', source)
        source = source.replace('href="/app"', f'href="{base}downloads.html"')
        source = source.replace('>Open NeoRouter</a>', '>Download NeoRouter</a>').replace('>Open app</a>', '>Downloads</a>')
        file.write_text(source)
    # Do not publish a live monitor which would repeatedly poll a nonexistent
    # service. Provide an informative deep-link destination without JavaScript.
    (site / "status.html").write_text(
        '<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">'
        f'<title>Instance status · NeoRouter</title><link rel="stylesheet" href="{base}css/styles.css">'
        '<main class="wrap section"><h1>Instance status</h1><p>This is the static NeoRouter project site. '
        'Open <code>/status</code> on your own NeoRouter server for live checks and history.</p>'
        f'<p><a href="{base}">Back to NeoRouter</a></p></main></html>\n'
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("site", type=Path)
    parser.add_argument("pages_url")
    args = parser.parse_args()
    prepare(args.site, args.pages_url)
