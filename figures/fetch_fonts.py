#!/usr/bin/env python3
"""Fetch display fonts for figures/ (gitignored, never committed).

Downloads static TTFs (Space Grotesk 400, JetBrains Mono 400) from the
Fontsource CDN into figures/fonts/. The figure scripts work without them
(fallback stack), but PNG/PDF exports embed real glyphs only when the
fonts are present. SVG exports reference the family names as text, which
resolve from the site's own webfonts in the browser.

The URL is pinned to a package version and the download is checked against a
recorded SHA-256. The weekly figures workflow runs unattended and commits what
this produces, so "the CDN served something else today" must fail the job
rather than change the published figure.

Usage:
    python3 figures/fetch_fonts.py
"""
import hashlib
import sys
import urllib.request
from pathlib import Path

FONTS = {
    "SpaceGrotesk-Regular.ttf": (
        "https://cdn.jsdelivr.net/npm/@fontsource/space-grotesk@5.3.0/files/space-grotesk-latin-400-normal.woff2",
        "65fd17fcbd2e2f522940b5f67ead3d23329e02891aa5495e74d11a499c0b0673",
    ),
    "JetBrainsMono-Regular.ttf": (
        "https://cdn.jsdelivr.net/npm/@fontsource/jetbrains-mono@5.3.0/files/jetbrains-mono-latin-400-normal.woff2",
        "14425ba9c695763c1547f48a206b7aa60350a33ae23de09f0407877f3fcd89eb",
    ),
}

# NOTE: the CDN serves woff2; matplotlib needs TTF/OTF, so convert with
# fontTools (pip install fonttools brotli). The Space Grotesk file ships
# with family name "Space Grotesk Light"; the style adapter matches on
# that name transparently, so no name-table patching (and no OFL
# Reserved-Font-Name issue) is needed.


def main() -> int:
    try:
        from fontTools.ttLib import TTFont
    except ImportError:
        print("need fonttools + brotli: pip install fonttools brotli", file=sys.stderr)
        return 1

    out_dir = Path(__file__).resolve().parent / "fonts"
    out_dir.mkdir(parents=True, exist_ok=True)
    for filename, (url, expected) in FONTS.items():
        woff_path = out_dir / (filename + ".woff2")
        ttf_path = out_dir / filename
        if ttf_path.exists():
            print(f"exists: {ttf_path}")
            continue
        print(f"fetch: {url}")
        urllib.request.urlretrieve(url, woff_path)
        digest = hashlib.sha256(woff_path.read_bytes()).hexdigest()
        if digest != expected:
            woff_path.unlink()
            print(f"checksum mismatch for {filename}: {digest}", file=sys.stderr)
            return 1
        font = TTFont(str(woff_path))
        font.flavor = None
        font.save(str(ttf_path))
        woff_path.unlink()
        fam = font["name"].getDebugName(16) or font["name"].getDebugName(1)
        print(f"saved: {ttf_path} (family {fam!r})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
