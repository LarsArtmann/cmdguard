#!/usr/bin/env python3
"""Internal link and asset checker for the built cmdguard website.

Run after `pnpm build`, from the website directory or the repo root:

    python3 scripts/check-website-links.py

It verifies that every root-relative or relative href/src in dist/**.html
resolves to a file in dist, that same-page fragment links resolve to an
existing id, that every built page carries a title and a description (what a
search result and a link preview show), that every docs page declares them
in its frontmatter, and that every built page points at exactly one existing
1200x630 Open Graph PNG under dist/og with a summary_large_image Twitter card
(the link preview image; website/scripts/gen-og.sh writes them). External URLs
are not fetched.
"""

from __future__ import annotations

import glob
import html
import os
import re
import struct
import sys
from urllib.parse import urlparse

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DIST = os.path.join(ROOT, "website", "dist")
DOCS_SRC = os.path.join(ROOT, "website", "src", "content", "docs")

LINK = re.compile(r'(?:href|src)="([^"]+)"')
ID = re.compile(r'\bid="([^"]+)"')
EXTERNAL = ("http://", "https://", "//", "mailto:", "tel:", "data:", "javascript:")
TITLE = re.compile(r"<title>([^<]*)</title>", re.IGNORECASE)
DESCRIPTION = re.compile(
    r'<meta\s+(?:name="description"\s+content="([^"]*)"|content="([^"]*)"\s+name="description")',
    re.IGNORECASE,
)
FRONTMATTER_KEYS = ("title", "description")
OG_IMAGE = re.compile(
    r'<meta\s+(?:property="og:image"\s+content="([^"]*)"|content="([^"]*)"\s+property="og:image")',
    re.IGNORECASE,
)
TWITTER_CARD = re.compile(
    r'<meta\s+(?:name="twitter:card"\s+content="([^"]*)"|content="([^"]*)"\s+name="twitter:card")',
    re.IGNORECASE,
)
OG_DIMENSIONS = (1200, 630)
CODE_BLOCK = re.compile(r"<pre\b")
DOCS_COPY_BUTTON = re.compile(r'<button title="Copy to clipboard"')
LANDING_COPY_BUTTON = re.compile(r'aria-label="Copy code to clipboard"')
LANDING_COPY_SCRIPT = os.path.join("js", "copy-code.js")

failures: list[str] = []


def target_for(base: str, url: str) -> str | None:
    path = url.split("#", 1)[0].split("?", 1)[0]
    if not path:
        return None
    if path.startswith("/"):
        candidate = os.path.join(DIST, path.lstrip("/"))
    else:
        candidate = os.path.normpath(os.path.join(os.path.dirname(base), path))

    if candidate.endswith("/"):
        candidate = os.path.join(candidate, "index.html")
    if os.path.isdir(candidate):
        candidate = os.path.join(candidate, "index.html")
    if not os.path.splitext(candidate)[1]:
        for extension in ("/index.html", ".html"):
            if os.path.isfile(candidate + extension):
                return candidate + extension

    return candidate


def ids_of(path: str) -> set[str]:
    return set(ID.findall(open(path, encoding="utf-8").read()))


def meta_contents(pattern: re.Pattern[str], text: str) -> list[str]:
    """Content of every meta tag matching pattern, in document order."""
    return [next(g for g in match.groups() if g) for match in pattern.finditer(text)]


def png_dimensions(path: str) -> tuple[int, int] | None:
    """Width and height from a PNG's IHDR chunk, without an image library."""
    with open(path, "rb") as handle:
        header = handle.read(24)
    if header[:8] != b"\x89PNG\r\n\x1a\n" or header[12:16] != b"IHDR":
        return None
    return struct.unpack(">II", header[16:24])


def check_page_metadata(page: str, text: str) -> None:
    """A page a link can land on must say what it is and what it covers."""
    relative = os.path.relpath(page, DIST)
    title = TITLE.search(text)
    description = DESCRIPTION.search(text)

    if not title or not title.group(1).strip():
        failures.append(f"{relative}: empty <title>")

    described = (
        next((group for group in description.groups() if group), "")
        if description
        else ""
    )
    if not described.strip():
        failures.append(f"{relative}: empty description meta tag")


def check_social_image(page: str, text: str) -> bool:
    """A link preview needs one existing 1200x630 PNG and a large-image card."""
    relative = os.path.relpath(page, DIST)
    images = meta_contents(OG_IMAGE, text)
    if len(images) != 1:
        failures.append(
            f"{relative}: expected exactly one og:image meta, found {len(images)}"
        )
        return False

    url = html.unescape(images[0])
    parsed = urlparse(url)
    if parsed.scheme != "https" or not parsed.netloc:
        failures.append(f"{relative}: og:image {url!r} is not an absolute https URL")
        return False
    if not parsed.path.startswith("/og/"):
        failures.append(f"{relative}: og:image {url!r} is not under /og/")
        return False

    target = target_for(page, parsed.path)
    if target is None or not os.path.isfile(target):
        failures.append(
            f"{relative}: og:image -> missing {url} "
            "(bash website/scripts/gen-og.sh writes it)"
        )
        return False

    size = png_dimensions(target)
    if size != OG_DIMENSIONS:
        found = f"{size[0]}x{size[1]}" if size else "not a PNG"
        failures.append(
            f"{relative}: og:image {os.path.relpath(target, DIST)} is {found}, "
            f"expected {OG_DIMENSIONS[0]}x{OG_DIMENSIONS[1]}"
        )
        return False

    cards = meta_contents(TWITTER_CARD, text)
    if cards != ["summary_large_image"]:
        failures.append(
            f"{relative}: twitter:card is {cards or 'missing'}, "
            "expected exactly one summary_large_image"
        )
        return False

    return True


def check_copy_controls(page: str, text: str) -> int:
    """Every code block ships a copy control: Expressive Code's button on docs
    pages, the landing page's own button plus its script. Presence is all a
    static check can see; the click itself needs a browser."""
    relative = os.path.relpath(page, DIST)
    blocks = len(CODE_BLOCK.findall(text))

    if relative == "index.html":
        controls = len(LANDING_COPY_BUTTON.findall(text))
        expected = f"{LANDING_COPY_SCRIPT} referenced and shipped"
    else:
        controls = len(DOCS_COPY_BUTTON.findall(text))
        expected = "a copy button"

    if blocks != controls:
        failures.append(
            f"{relative}: {blocks} code block(s) but {controls} copy control(s); "
            f"every block needs {expected}"
        )
    if relative == "index.html" and not (
        f'src="/{LANDING_COPY_SCRIPT}"' in text
        and os.path.isfile(os.path.join(DIST, LANDING_COPY_SCRIPT))
    ):
        failures.append(
            f"{relative}: {LANDING_COPY_SCRIPT} is not referenced and shipped"
        )

    return blocks


def check_frontmatter() -> int:
    """Every docs page declares title and description in its frontmatter."""
    checked = 0

    for path in sorted(
        glob.glob(os.path.join(DOCS_SRC, "**", "*.mdx"), recursive=True)
    ):
        checked += 1
        with open(path, encoding="utf-8") as handle:
            text = handle.read()

        relative = os.path.relpath(path, ROOT)
        if not text.startswith("---\n"):
            failures.append(f"{relative}: no frontmatter")
            continue

        frontmatter = text.split("\n---\n", 1)[0]
        keys = set(re.findall(r"^([A-Za-z_]+):", frontmatter, re.MULTILINE))
        missing = [key for key in FRONTMATTER_KEYS if key not in keys]
        if missing:
            failures.append(f"{relative}: frontmatter lacks {', '.join(missing)}")

    return checked


def main() -> int:
    pages = glob.glob(os.path.join(DIST, "**", "*.html"), recursive=True)
    if not pages:
        print(f"no built HTML under {DIST}; run pnpm build first")
        return 1

    social_images = 0
    code_blocks = 0
    for page in pages:
        with open(page, encoding="utf-8") as handle:
            text = handle.read()

        check_page_metadata(page, text)
        if check_social_image(page, text):
            social_images += 1
        code_blocks += check_copy_controls(page, text)

        for raw in LINK.findall(text):
            url = html.unescape(raw)
            if url.startswith(EXTERNAL) or url == "#":
                continue

            target = target_for(page, url)
            if target is None:
                continue

            if not os.path.isfile(target):
                failures.append(f"{os.path.relpath(page, DIST)} -> missing {url}")
                continue

            fragment = url.split("#", 1)[1] if "#" in url else ""
            if (
                fragment
                and target is not page
                and target.endswith(".html")
                and fragment not in ids_of(target)
            ):
                failures.append(
                    f"{os.path.relpath(page, DIST)} -> missing anchor #{fragment} in {url}"
                )

    docs_pages = check_frontmatter()

    if failures:
        print(f"check-website-links FAILED with {len(failures)} finding(s):")
        for failure in failures[:60]:
            print(f"  {failure}")
        return 1

    print(
        f"check-website-links OK: {len(pages)} pages, {docs_pages} docs pages, "
        f"{social_images} social images (one 1200x630 og:image PNG per page), "
        f"{code_blocks} code blocks with a copy control, "
        "no broken internal targets, every page titled and described"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
