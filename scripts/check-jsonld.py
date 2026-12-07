#!/usr/bin/env python3
"""JSON-LD structured data checker for the built cmdguard website.

Run after `pnpm --dir website build`, from the website directory or the repo
root:

    python3 scripts/check-jsonld.py [--dist PATH]

It extracts every <script type="application/ld+json"> block from the built
HTML, parses each block as JSON, and validates every SoftwareApplication node
against the schema.org shape the landing page is supposed to emit. Nodes of
other types are listed but not judged.

Exit codes: 0 = at least one SoftwareApplication validated with no violations,
1 = violations or no SoftwareApplication found at all (a regression),
2 = the built site is missing, so nothing could be checked.
"""

from __future__ import annotations

import argparse
import glob
import html
import json
import os
import re
import sys
from decimal import Decimal, InvalidOperation
from typing import Any

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DEFAULT_DIST = os.path.join(ROOT, "website", "dist")

CONTEXT = "https://schema.org"
APPLICATION_TYPE = "SoftwareApplication"
AUTHOR_TYPES = ("Person", "Organization")
OFFER_TYPE = "Offer"
REQUIRED_STRINGS = (
    "name",
    "description",
    "url",
    "applicationCategory",
    "operatingSystem",
)
CURRENCY = re.compile(r"[A-Z]{3}")
MAX_SHOWN = 60
SCRIPT = re.compile(
    r"""<script\b[^>]*\btype=["']application/ld\+json["'][^>]*>"""
    r"""(.*?)</script>""",
    re.IGNORECASE | re.DOTALL,
)


def shown(value: Any) -> str:
    """Short JSON rendering of a value for failure messages."""
    text = json.dumps(value)
    return text if len(text) <= MAX_SHOWN else text[: MAX_SHOWN - 3] + "..."


def nodes_in(data: Any) -> list[tuple[str, dict[str, Any]]]:
    """Return (label, node) pairs for every JSON object in a parsed block."""
    candidates: list[Any] = []
    if isinstance(data, dict):
        candidates.append(data)
        graph = data.get("@graph")
        if isinstance(graph, list):
            candidates.extend(graph)
    elif isinstance(data, list):
        candidates.extend(data)
    return [
        (f"node {index}", item)
        for index, item in enumerate(candidates)
        if isinstance(item, dict)
    ]


def price_problem(offers: dict[str, Any]) -> str:
    """Describe why offers.price is not a decimal >= 0, or "" when valid."""
    price = offers.get("price")
    if isinstance(price, bool) or price is None:
        return f'"price" must be a string or number >= 0; found {shown(price)}'
    try:
        amount = Decimal(str(price))
    except InvalidOperation:
        return f'"price" must parse as a decimal; found {shown(price)}'
    if not amount.is_finite() or amount < 0:
        return f'"price" must be a decimal >= 0; found {shown(price)}'
    return ""


def offers_problem(node: dict[str, Any]) -> str:
    """Describe the first offers shape violation, or "" when valid."""
    offers = node.get("offers")
    if not isinstance(offers, dict):
        return f'"offers" must be an object with @type "{OFFER_TYPE}"'
    if offers.get("@type") != OFFER_TYPE:
        found = shown(offers.get("@type"))
        return f'"offers.@type" must be "{OFFER_TYPE}"; found {found}'
    price = price_problem(offers)
    if price:
        return price
    currency = offers.get("priceCurrency")
    if not isinstance(currency, str) or not CURRENCY.fullmatch(currency):
        return '"priceCurrency" must be a 3-letter uppercase ISO 4217 code, e.g. "USD"'
    return ""


def author_problem(node: dict[str, Any]) -> str:
    """Describe the first author shape violation, or "" when valid."""
    author = node.get("author")
    if not isinstance(author, dict):
        return f'"author" must be an object with @type {" or ".join(AUTHOR_TYPES)}'
    if author.get("@type") not in AUTHOR_TYPES:
        expected = " or ".join(AUTHOR_TYPES)
        found = shown(author.get("@type"))
        return f'"author.@type" must be {expected}; found {found}'
    name = author.get("name")
    if not isinstance(name, str) or not name.strip():
        return f'"author.name" must be a non-empty string; found {shown(name)}'
    return ""


def application_problems(node: dict[str, Any]) -> list[str]:
    """Return one message per shape violation of a SoftwareApplication node."""
    problems: list[str] = []
    if node.get("@context") != CONTEXT:
        found = shown(node.get("@context"))
        problems.append(f'"@context" must be exactly "{CONTEXT}"; found {found}')
    for field in REQUIRED_STRINGS:
        value = node.get(field)
        if not isinstance(value, str) or not value.strip():
            found = shown(value)
            problems.append(f'"{field}" must be a non-empty string; found {found}')
    author = author_problem(node)
    if author:
        problems.append(author)
    offers = offers_problem(node)
    if offers:
        problems.append(offers)
    return problems


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Validate schema.org JSON-LD in the built website",
    )
    parser.add_argument(
        "--dist",
        default=DEFAULT_DIST,
        help="built site directory (default: %(default)s)",
    )
    return parser.parse_args()


def main() -> int:
    dist = parse_args().dist
    if not os.path.isdir(dist) or not os.path.isfile(os.path.join(dist, "index.html")):
        print(f"no built site at {dist} (dist/ with dist/index.html expected)")
        print("run: pnpm --dir website build")
        return 2

    pages = sorted(glob.glob(os.path.join(dist, "**", "*.html"), recursive=True))
    if not pages:
        print(f"no built HTML files under {dist}")
        print("run: pnpm --dir website build")
        return 2

    violations: list[str] = []
    applications = 0
    for page in pages:
        with open(page, encoding="utf-8") as handle:
            text = handle.read()
        rel = os.path.relpath(page, dist)
        for index, raw in enumerate(SCRIPT.findall(text)):
            label = f"block {index}"
            try:
                data = json.loads(html.unescape(raw))
            except json.JSONDecodeError as error:
                violations.append(f"{rel}: {label}: invalid JSON-LD ({error.msg})")
                continue
            nodes = nodes_in(data)
            if not nodes:
                print(f"note: {rel}: {label}: no JSON-LD objects found")
            for name, node in nodes:
                if node.get("@type") != APPLICATION_TYPE:
                    note = shown(node.get("@type"))
                    print(f"note: {rel}: {label} {name}: {note} (not judged)")
                    continue
                applications += 1
                problems = application_problems(node)
                if problems:
                    violations.extend(f"{rel}: {label} {name}: {p}" for p in problems)
                else:
                    print(f"ok: {rel}: {label} {name}: {node.get('name')!r}")

    if violations:
        print(f"JSONLD FAILED ({len(violations)} violation(s))")
        for violation in violations[:60]:
            print(f"  {violation}")
        return 1
    if applications == 0:
        print("JSONLD FAILED (0 violation(s)): no SoftwareApplication JSON-LD found")
        print("the landing page JSON-LD block is missing; restore LandingLayout.astro")
        return 1
    print("JSONLD PASSED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
