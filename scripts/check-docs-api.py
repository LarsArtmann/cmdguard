#!/usr/bin/env python3
"""Truth gate for the cmdguard website docs.

Checks, in order:
  1. No doc page still teaches an obsolete major (``v4.`` / ``cmdguard/v4``),
     except the changelog and the v4-to-v5 migration page where v4 is the subject.
  2. Every ``v5.X`` / ``cli.X`` / ``core.X`` / sub-module ``X.Y`` symbol mentioned in the docs
     exists in the source tree.
  3. Every Go snippet embedded in the docs type-checks against the local v5 API:
     complete programs are built, every other fence is wrapped into a
     compile-only package by check-docs-fragments.py.
  4. Every guide carries a "Where to go next" section.
  5. Every ``$ taskctl describe`` excerpt matches the real binary's bytes
     (elided at the guide's own ``/* ... */`` cut marks, verbatim elsewhere).

Exit code 0 means the docs match the code. Run from anywhere; paths resolve
relative to this file.
"""

from __future__ import annotations

import glob
import importlib.util
import os
import re
import shutil
import subprocess  # nosec B404
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DOCS = os.path.join(ROOT, "website", "src", "content", "docs")
SITE_SRC = os.path.join(ROOT, "website", "src")

# The engine lives in its own module since the core split (ADR-002); the v5
# package re-exports every core symbol through generated aliases, so a `v5.X`
# or `cli.X` in the docs is resolved against both directories.
V5_DIR = os.path.join(ROOT, "pkg", "cmdguard", "v5")
CORE_DIR = os.path.join(ROOT, "core")

STALE_MAJOR = re.compile(r"\bv4\.[A-Za-z_]|cmdguard/v4\b")
ALLOWED_V4 = {
    "website/src/content/docs/changelog.mdx",
    "website/src/content/docs/guides/migrating-v4-to-v5.mdx",
}

# APIs that existed in v4 and were removed or reshaped in v5. They may be named
# only in the migration/changelog pages, where they are the subject.
REMOVED_V4_API = {"SetConfig", "SetVersion", "HealthCheckWithContext"}

SUBMODULES = {
    "schema": os.path.join(ROOT, "schema"),
    "glamour": os.path.join(ROOT, "glamour"),
    "prompts": os.path.join(ROOT, "prompts"),
    "spinner": os.path.join(ROOT, "spinner"),
    "telemetry": os.path.join(ROOT, "telemetry"),
    "flightrecorder": os.path.join(ROOT, "flightrecorder"),
}

failures: list[str] = []


def fail(message: str) -> None:
    failures.append(message)
    print(f"DRIFT: {message}")


def site_files() -> list[str]:
    patterns = ("*.mdx", "*.astro", "*.ts", "*.mjs")
    files: list[str] = []
    for dirpath, _, filenames in os.walk(SITE_SRC):
        for name in filenames:
            if name.endswith(patterns):
                files.append(os.path.join(dirpath, name))

    return files


def rel(path: str) -> str:
    return os.path.relpath(path, ROOT)


def read_text(path: str) -> str:
    with open(path, encoding="utf-8") as handle:
        return handle.read()


def check_stale_major() -> None:
    for path in site_files():
        text = read_text(path)
        if rel(path) in ALLOWED_V4:
            continue
        for match in STALE_MAJOR.finditer(text):
            line = text.count("\n", 0, match.start()) + 1
            fail(f"{rel(path)}:{line} teaches an obsolete major: {match.group(0)!r}")


def check_hero_single_source() -> None:
    hero = os.path.join(SITE_SRC, "components", "HeroSection.astro")
    data = os.path.join(SITE_SRC, "data", "hero-code.ts")

    hero_text = read_text(hero)
    data_text = read_text(data)

    if "highlightGo(heroCode)" not in hero_text:
        fail(
            "HeroSection.astro does not render heroCode (snippet must have one source)"
        )

    if "v5.NewCLI" not in data_text:
        fail("hero-code.ts does not teach v5.NewCLI")

    if "cmdguard/v4" in hero_text or "cmdguard/v4" in data_text:
        fail("hero still points at cmdguard/v4")


def check_quick_start() -> None:
    quick_start = os.path.join(DOCS, "getting-started", "quick-start.mdx")
    installation = os.path.join(DOCS, "getting-started", "installation.mdx")

    for path, needle, label in [
        (quick_start, "cmdguard/v5", "quick-start.mdx does not import cmdguard/v5"),
        (quick_start, "NewBuilder", "quick-start.mdx does not teach the v5 Builder"),
        (
            quick_start,
            "ON by default",
            "quick-start.mdx does not mention the batteries default",
        ),
        (
            installation,
            "go get github.com/larsartmann/cmdguard/v5",
            "installation.mdx does not install cmdguard/v5",
        ),
    ]:
        if needle not in read_text(path):
            fail(label)


def go_sources(directory: str, export: bool) -> set[str]:
    names: set[str] = set()
    for path in glob.glob(os.path.join(directory, "*.go")):
        if path.endswith("_test.go"):
            continue
        text = read_text(path)
        if export:
            names |= set(re.findall(r"^func ([A-Z]\w*)", text, re.MULTILINE))
            names |= set(re.findall(r"^type ([A-Z]\w*)", text, re.MULTILINE))
            names |= set(re.findall(r"^var ([A-Z]\w*)", text, re.MULTILINE))
            names |= set(re.findall(r"^const ([A-Z]\w*)", text, re.MULTILINE))
            names |= set(
                re.findall(
                    r"^\t([A-Z]\w*)\s+[A-Za-z_][\w.\[\]*]*\s*=", text, re.MULTILINE
                )
            )
            names |= set(re.findall(r"^\t([A-Z]\w*)\s*=", text, re.MULTILINE))
        else:
            names |= set(re.findall(r"^func \([^)]*\) ([A-Z]\w*)", text, re.MULTILINE))
    return names


def check_symbols() -> None:
    v5_exports = go_sources(V5_DIR, export=True) | go_sources(CORE_DIR, export=True)
    cli_methods = go_sources(V5_DIR, export=False) | go_sources(CORE_DIR, export=False)
    module_exports = {
        name: go_sources(path, export=True) for name, path in SUBMODULES.items()
    }

    known: dict[str, set[str]] = {
        "v5": v5_exports,
        "cli": cli_methods,
        "core": go_sources(CORE_DIR, export=True) | go_sources(CORE_DIR, export=False),
        **module_exports,
    }

    for path in glob.glob(os.path.join(DOCS, "**", "*.mdx"), recursive=True):
        with open(path, encoding="utf-8") as handle:
            for line_number, line in enumerate(handle, start=1):
                for qualifier, symbol in re.findall(
                    r"\b(v5|cli|core|schema|glamour|prompts|spinner|telemetry|flightrecorder)"
                    r"\.([A-Z]\w*)",
                    line,
                ):
                    if qualifier == "cli" and symbol == "X":
                        continue
                    if rel(path) in ALLOWED_V4 and symbol in REMOVED_V4_API:
                        continue
                    if symbol not in known[qualifier]:
                        fail(
                            f"{rel(path)}:{line_number} references unknown symbol "
                            f"{qualifier}.{symbol}"
                        )


def go_blocks() -> list[tuple[str, int, str]]:
    """Every ```go fence in the docs as (path, fence line, code)."""
    blocks: list[tuple[str, int, str]] = []
    for path in glob.glob(os.path.join(DOCS, "**", "*.mdx"), recursive=True):
        text = read_text(path)
        for match in re.finditer(r"```go\n(.*?)```", text, re.DOTALL):
            line = text.count("\n", 0, match.start()) + 1
            blocks.append((path, line, match.group(1)))
    return blocks


def is_program(code: str) -> bool:
    return code.lstrip().startswith("package main")


def doc_module(work: str) -> dict[str, str] | None:
    """Create the throwaway module that resolves doc snippets against this repo.

    Returns the environment to run go commands in, or None after reporting a
    failure. The module's replace directives point at the local tree, so a
    snippet importing ``github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5``
    sees the working copy, not a released tag.
    """
    go_bin = shutil.which("go")
    if go_bin is None:
        print("SKIP: go not on PATH, cannot compile doc snippets")
        return None

    requires = [
        "github.com/larsartmann/cmdguard/v5 v5.0.0",
        "github.com/larsartmann/cmdguard/core v0.1.0",
        *[f"github.com/larsartmann/cmdguard/{name} v0.0.0" for name in SUBMODULES],
        "github.com/samber/do/v2 v2.1.0",
        "github.com/larsartmann/go-output v0.38.7",
        "github.com/larsartmann/samber-do-auditlog v0.12.1",
        # Pinned so -mod=mod needs no proxy lookups for snippet-only imports.
        "github.com/spf13/cobra v1.10.2",
        "github.com/spf13/pflag v1.1.0",
        "go.opentelemetry.io/otel/trace v1.48.0",
    ]
    replaces = [
        "github.com/larsartmann/cmdguard/v5 => " + ROOT,
        "github.com/larsartmann/cmdguard/core => " + CORE_DIR,
    ] + [
        f"github.com/larsartmann/cmdguard/{name} => {path}"
        for name, path in SUBMODULES.items()
    ]

    with open(os.path.join(work, "go.mod"), "w", encoding="utf-8") as handle:
        handle.write("module docscheck\n\ngo 1.27\n\nrequire (\n")
        handle.writelines(f"\t{requirement}\n" for requirement in requires)
        handle.write(")\n\nreplace (\n")
        handle.writelines(f"\t{replacement}\n" for replacement in replaces)
        handle.write(")\n")

    env = os.environ | {
        "GOWORK": "off",
        "GOEXPERIMENT": "jsonv2",
        "GOFLAGS": "-mod=mod",
    }
    tidy = subprocess.run(  # nosec B603
        [go_bin, "mod", "tidy"],
        cwd=work,
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    if tidy.returncode != 0:
        fail(f"go mod tidy for doc samples failed:\n{tidy.stderr.strip()[:2000]}")
        return None
    return env


def compile_samples(
    blocks: list[tuple[str, int, str]], work: str, env: dict[str, str]
) -> int:
    """Build every complete program in the docs; returns how many were built."""
    go_bin = shutil.which("go")
    if go_bin is None or not blocks:
        return 0

    for index, (path, line, code) in enumerate(blocks):
        sample_dir = os.path.join(work, f"sample{index}")
        os.makedirs(sample_dir, exist_ok=True)
        with open(os.path.join(sample_dir, "main.go"), "w", encoding="utf-8") as handle:
            handle.write(code)

        build = subprocess.run(  # nosec B603
            [go_bin, "build", "-o", os.devnull, "./sample" + str(index)],
            cwd=work,
            env=env,
            capture_output=True,
            text=True,
            check=False,
        )
        if build.returncode != 0:
            fail(
                f"{rel(path)}:{line} Go sample does not compile:\n"
                f"{build.stderr.strip()[:2000]}"
            )
    return len(blocks)


def fragment_harness():
    """Load the sibling script (its name has a hyphen, so not importable by name)."""
    path = os.path.join(
        os.path.dirname(os.path.abspath(__file__)), "check-docs-fragments.py"
    )
    spec = importlib.util.spec_from_file_location("check_docs_fragments", path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module  # dataclasses look their module up here
    spec.loader.exec_module(module)
    return module


def check_fragments(
    blocks: list[tuple[str, int, str]], work: str, env: dict[str, str]
) -> int:
    """Type-check every non-program fence; returns how many were checked."""
    go_bin = shutil.which("go")
    if go_bin is None:
        return 0
    counts = fragment_harness().check_fragments(
        blocks, work=work, go_bin=go_bin, env=env, fail=fail, rel=rel
    )
    shapes = ", ".join(f"{shape}={counts[shape]}" for shape in sorted(counts))
    print(f"doc fragments type-checked: {sum(counts.values())} ({shapes})")
    return sum(count for shape, count in counts.items() if shape != "unclassified")


def check_snippets() -> str:
    """Compile the doc programs and type-check the fragments; returns a summary."""
    blocks = go_blocks()
    programs = [block for block in blocks if is_program(block[2])]
    fragments = [block for block in blocks if not is_program(block[2])]
    work = tempfile.mkdtemp(prefix="cmdguard-docs-")
    try:
        env = doc_module(work)
        if env is None:
            return "doc samples"
        built = compile_samples(programs, work, env)
        checked = check_fragments(fragments, work, env)
    finally:
        shutil.rmtree(work, ignore_errors=True)
    return f"{built} doc programs and {checked} doc fragments"


def check_guide_next_sections() -> None:
    guides_dir = os.path.join(SITE_SRC, "content", "docs", "guides")
    for name in sorted(os.listdir(guides_dir)):
        if not name.endswith(".mdx"):
            continue
        path = os.path.join(guides_dir, name)
        text = read_text(path)
        if "## Where to go next" not in text:
            fail(f"{rel(path)}: guide is missing a '## Where to go next' section")


def describe_excerpt_blocks() -> list[tuple[str, int, list[str]]]:
    """Extract every ```bash block that claims to show `taskctl describe` bytes.

    Returns (path, fence line, excerpt lines) triples, excerpt lines being the
    block content minus the `$ taskctl describe` prompt line.
    """
    blocks: list[tuple[str, int, list[str]]] = []
    for path in glob.glob(os.path.join(DOCS, "**", "*.mdx"), recursive=True):
        text = read_text(path)
        for match in re.finditer(
            r"```bash\n\$ taskctl describe\n(.*?)```", text, re.DOTALL
        ):
            line = text.count("\n", 0, match.start()) + 1
            blocks.append((path, line, match.group(1).splitlines()))
    return blocks


def excerpt_segments(lines: list[str]) -> list[list[str]]:
    """Split an excerpt into contiguous non-elided segments.

    `/* ... */` comments mark where real bytes were cut; everything between
    them must match the real output verbatim, in order.
    """
    segments: list[list[str]] = []
    current: list[str] = []
    in_comment = False
    for line in lines:
        stripped = line.strip()
        if in_comment:
            if "*/" in stripped:
                in_comment = False
            continue
        if stripped.startswith("/*"):
            if "*/" not in stripped:
                in_comment = True
            if current:
                segments.append(current)
                current = []
            continue
        current.append(line.rstrip())
    if current:
        segments.append(current)
    return segments


def check_describe_excerpt() -> None:
    blocks = describe_excerpt_blocks()
    if not blocks:
        fail("no `$ taskctl describe` excerpt found in the docs to pin")
        return

    go_bin = shutil.which("go")
    if go_bin is None:
        print("SKIP: go not on PATH, cannot run taskctl describe")
        return

    env = os.environ | {"GOWORK": "off", "GOEXPERIMENT": "jsonv2"}
    run = subprocess.run(  # nosec B603
        [go_bin, "run", "./examples/taskctl", "describe"],
        cwd=ROOT,
        env=env,
        capture_output=True,
        text=True,
        check=False,
        timeout=300,
    )
    if run.returncode != 0:
        fail(f"taskctl describe failed to run:\n{run.stderr.strip()[:2000]}")
        return

    real = [line.rstrip() for line in run.stdout.splitlines()]
    search_from = 0
    for path, fence, lines in blocks:
        for segment in excerpt_segments(lines):
            joined = "\n".join(segment)
            window = "\n".join(real[search_from : search_from + len(segment)])
            if window == joined:
                search_from += len(segment)
                continue
            hit = -1
            for start in range(search_from, len(real) - len(segment) + 1):
                if "\n".join(real[start : start + len(segment)]) == joined:
                    hit = start
                    break
            if hit < 0:
                fail(
                    f"{rel(path)}:{fence} excerpt segment diverges from real "
                    f"taskctl describe output (first line: {segment[0]!r})"
                )
                return
            search_from = hit + len(segment)


def main() -> int:
    check_stale_major()
    check_hero_single_source()
    check_quick_start()
    check_symbols()
    snippets = check_snippets()
    check_guide_next_sections()
    check_describe_excerpt()

    if failures:
        print()
        print(f"check-guide-sync FAILED with {len(failures)} finding(s).")
        return 1

    print(f"check-guide-sync OK: docs, API symbols, and {snippets} match the code")
    return 0


if __name__ == "__main__":
    sys.exit(main())
