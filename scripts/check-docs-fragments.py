#!/usr/bin/env python3
"""Fragment-level type-check for the Go snippets in the website docs.

``check-docs-api.py`` compiles the ``go`` fences that are complete programs.
Most fences are not programs: they show a statement sequence, a handler
literal, an option list or a type declaration on its own, and those were
skipped silently, so a renamed option or a changed signature could ship
unnoticed. This harness closes the gap: every non-program ``go`` fence under
``website/src/content/docs/**/*.mdx`` is type-checked.

How
---
1. A fence is split into top-level items (import / declaration / statement)
   and classified into a shape:
     ``stmt``     statements only -> body of ``func frag() any { ...; return nil }``
     ``mixed``    declarations hoisted to package level, statements as in ``stmt``
     ``decl``     type / func / var declarations (methods included) compile as-is
     ``import``   import block only -> blank imports, so the path must resolve
     ``options``  bare option calls -> trailing arguments of a real
                  ``v5.NewCLI[AppConfig](...)`` call, or of a
                  ``v5.NewCommand[AppConfig](...)`` call with ``v5.NoFlags{}``
     ``expr``     anything else -> ``var _ = <expr>``
2. Each fragment becomes one tiny ``package frag`` in the doc-sample module
   that ``compile_samples`` prepares (replace directives point at this repo).
   Fragments never share a package: ``AppConfig`` and ``func main`` recur
   across pages and would collide.
3. All fragments of one shape go through ONE ``go vet`` run (``gofmt -e``
   gates the generated files first); ``vet:`` lines are mapped back to the
   doc file and the line inside the fence.
4. Nothing is skipped silently: a fence that cannot be parsed inside its
   wrapper is reported as ``unclassified``. The only opt-out is a
   ``// skip-validate`` comment inside the fence.

Prelude
-------
Snippets borrow bindings from the prose around them ("given a cli built from
your AppConfig"). The harness declares them at package level, but only those a
fragment references, and never when the fragment declares the name itself
(see PRELUDE). Two name families are inferred per fragment: ``xHandler``
becomes ``func(context.Context, *AppConfig, F) error`` with ``F`` the flags
struct passed next to it, and ``xCmd`` a ``v5.Command[AppConfig, v5.NoFlags]``.
Statements that declare variables the snippet never reads again (the docs
show the result, not the use) get a ``_, _ = a, b`` line after them.
"""

from __future__ import annotations

import dataclasses
import os
import re
import shutil
import subprocess  # nosec B404

UNCLASSIFIED = "unclassified"

SKIP_MARKER = re.compile(r"^\s*//\s*skip-validate\b", re.MULTILINE)

# Package identifier -> import path. A fragment that uses ``v5.X`` without
# showing the import gets it from this table; imports the fragment shows are
# kept verbatim.
IMPORTS: dict[str, str] = {
    "v5": "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5",
    "core": "github.com/larsartmann/cmdguard/core",
    "schema": "github.com/larsartmann/cmdguard/schema",
    "glamour": "github.com/larsartmann/cmdguard/glamour",
    "prompts": "github.com/larsartmann/cmdguard/prompts",
    "spinner": "github.com/larsartmann/cmdguard/spinner",
    "telemetry": "github.com/larsartmann/cmdguard/telemetry",
    "flightrecorder": "github.com/larsartmann/cmdguard/flightrecorder",
    "auditlog": "github.com/larsartmann/samber-do-auditlog",
    "output": "github.com/larsartmann/go-output",
    "cobra": "github.com/spf13/cobra",
    "pflag": "github.com/spf13/pflag",
    "do": "github.com/samber/do/v2",
    "trace": "go.opentelemetry.io/otel/trace",
    "bufio": "bufio",
    "bytes": "bytes",
    "context": "context",
    "errors": "errors",
    "fmt": "fmt",
    "io": "io",
    "json": "encoding/json",
    "log": "log",
    "maps": "maps",
    "math": "math",
    "os": "os",
    "reflect": "reflect",
    "regexp": "regexp",
    "slices": "slices",
    "slog": "log/slog",
    "sort": "sort",
    "sql": "database/sql",
    "strconv": "strconv",
    "strings": "strings",
    "sync": "sync",
    "testing": "testing",
    "time": "time",
}
PACKAGE_REF = re.compile(r"\b(" + "|".join(IMPORTS) + r")\.([A-Z]\w*)")

# Helpers the page's own code owns: the harness checks the cmdguard calls
# around them, so they take anything and return an error.
HELPER_FUNCS = (
    "ensureFreeSpace",
    "pingExternalAPI",
    "process",
    "run",
    "runMigrations",
)

# Bindings snippets legitimately borrow from their page. Keyed by the name a
# fragment references; emitted only when referenced and not declared by the
# fragment itself. Keep this small: a new entry needs two pages using it.
PRELUDE: dict[str, str] = {
    "AppConfig": "type AppConfig struct {\n\tVerbose bool\n\tDatabase struct{ Port int }\n}",
    "Config": "type Config struct{ Verbose bool }",
    "Env": "type Env string",
    "Database": "type Database struct{ dsn string }",
    "WorkerPool": "type WorkerPool struct{}",
    "ReportStore": "type ReportStore struct{}",
    "DatabasePlugin": (
        "type DatabasePlugin struct{}\n\n"
        'func (DatabasePlugin) Name() string { return "database" }\n\n'
        "func (DatabasePlugin) Register(v5.PluginRegistrar) error { return nil }"
    ),
    "cli": 'var cli, _ = v5.NewCLI[AppConfig]("app", "My app", AppConfig{})',
    "ctx": "var ctx = context.Background()",
    "err": "var err error",
    "cfg": "var cfg = &AppConfig{}",
    "tracer": "var tracer trace.Tracer",
    "plugin": "var plugin *auditlog.Plugin",
    "logger": "var logger = slog.Default()",
    "codec": "var codec v5.TypeCodec",
    "report": "var report any",
    "work": "var work = make(chan string)",
    "db": "var db = &dbStub{}",
    "version": 'var version = struct{ Version string }{Version: "1.0.0"}',
    "greetCmd": 'var greetCmd = &cobra.Command{Use: "greet"}',
    "completePaths": "var completePaths v5.CompletionFunc",
    "build": "var build = func() (*v5.CLI[AppConfig], error) { return nil, nil }",
    "NewWorkerPool": "func NewWorkerPool() *WorkerPool { return nil }",
    "NewReportStore": "func NewReportStore(do.Injector) *ReportStore { return nil }",
    **{name: f"func {name}(...any) error {{ return nil }}" for name in HELPER_FUNCS},
}
# Declarations a prelude entry needs besides its own.
DEPENDS: dict[str, tuple[str, ...]] = {
    "cli": ("AppConfig",),
    "cfg": ("AppConfig",),
    "db": ("dbStub",),
}
DEPENDS_DECLS: dict[str, str] = {
    "dbStub": "type dbStub struct{}\n\n"
    "func (*dbStub) Ping(context.Context) error { return nil }",
}

HANDLER_NAME = re.compile(r"\b([a-z]\w*Handler)\b")
COMMAND_NAME = re.compile(r"\b([a-z]\w*Cmd)\b")
OPTION_HEAD = re.compile(r"^(?:[A-Za-z_]\w*\.)*(?:With|Without)[A-Z]\w*(?:\[[^\]]*\])?\s*\(")
IMPORT_SPEC = re.compile(r'^\s*(?:(\w+|[._])\s+)?"([^"]+)"\s*$')
IMPORT_LINE = re.compile(r'^import\s+(.*)$')
DECL_HEAD = re.compile(r"^(type|var|const|func)\b\s*(\(?)\s*(\w*)")
# Left-hand side of a short declaration whose first token is a plain name.
SHORT_DECL = re.compile(r"^\s*((?:[A-Za-z_]\w*\s*,\s*)*[A-Za-z_]\w*)\s*:?=")
VAR_DECL = re.compile(r"^\s*var\s+(\w+)")
FIRST_WORD = re.compile(r"^\s*(\w+)")
CONTINUATION = re.compile(r"(?:[+\-*/%&|^,.=]|&&|\|\||<-)\s*$")
KEYWORDS = frozenset(
    "break case chan const continue default defer else fallthrough for func "
    "go goto if import interface map package range return select struct "
    "switch type var".split()
)
DIAGNOSTIC = re.compile(r"^frag/(\d{4})(?:-([a-z]+))?/main\.go:(\d+):\d+: (.*)$")
NOT_USED = re.compile(r"\bis not used$")


@dataclasses.dataclass
class Item:
    """One top-level item of a fence: an import block, a declaration or a statement."""

    kind: str  # import | decl | stmt | other
    start: int  # first line (0-based, into the fence)
    end: int  # last line
    first: int  # first line that carries code
    names: tuple[str, ...] = ()  # variables a statement declares at the top scope


@dataclasses.dataclass
class Variant:
    """One way to compile a fragment: the generated file and its line map."""

    lines: list[tuple[str, int | None]]  # (generated line, doc line or None)


@dataclasses.dataclass
class Fragment:
    path: str
    line: int  # doc line of the opening ```go fence
    code: str
    blank: str
    items: list[Item]
    shape: str
    index: int = 0
    prelude: list[str] = dataclasses.field(default_factory=list)
    imports: list[str] = dataclasses.field(default_factory=list)
    variants: dict[str, Variant] = dataclasses.field(default_factory=dict)


def blank_literals(code: str) -> str:
    """Blank out comments and string literals, keeping every newline.

    Depth tracking and identifier scans must not see a ``(`` inside a struct
    tag or a ``//`` inside a string.
    """
    out: list[str] = []
    i = 0
    n = len(code)
    while i < n:
        char = code[i]
        nxt = code[i + 1] if i + 1 < n else ""
        if char == "/" and nxt == "/":
            while i < n and code[i] != "\n":
                out.append(" ")
                i += 1
        elif char == "/" and nxt == "*":
            while i < n and not (code.startswith("*/", i)):
                out.append("\n" if code[i] == "\n" else " ")
                i += 1
            out.append("  ")
            i += 2
        elif char in ('"', "'", "`"):
            quote = char
            out.append(" ")
            i += 1
            while i < n and code[i] != quote:
                out.append("\n" if code[i] == "\n" else " ")
                i += 2 if quote != "`" and code[i] == "\\" else 1
            out.append(" ")
            i += 1
        else:
            out.append(char)
            i += 1
    return "".join(out)


def split_items(lines: list[str], blank: str) -> list[Item]:
    """Split a fence into top-level items at bracket depth zero."""
    items: list[Item] = []
    depth = 0
    start: int | None = None
    pending: int | None = None
    first = 0
    blank_lines = blank.split("\n")
    for index, text in enumerate(blank_lines):
        stripped = text.strip()
        if start is None:
            if not stripped:
                if lines[index].strip().startswith("//") and pending is None:
                    pending = index
                continue
            start = pending if pending is not None else index
            first = index
            pending = None
        for char in stripped:
            if char in "([{":
                depth += 1
            elif char in ")]}":
                depth -= 1
        if depth <= 0 and not CONTINUATION.search(stripped):
            last = index
            while last > first and not blank_lines[last].strip():
                last -= 1
            items.append(classify(lines, blank_lines, start, last, first))
            start = None
            depth = 0
    if start is not None:
        items.append(classify(lines, blank_lines, start, len(lines) - 1, first))
    return items


def classify(lines: list[str], blank: list[str], start: int, end: int, first: int) -> Item:
    head = blank[first].strip()
    kind = "stmt"
    if head.startswith("import") and (head[6:7] in ("", "(", "\t", " ") or not head[6:7].isalnum()):
        kind = "import"
    elif DECL_HEAD.match(head) and not _is_func_literal(blank, first):
        kind = "decl"
    elif head.startswith("package"):
        kind = "other"

    names: tuple[str, ...] = ()
    if kind == "stmt":
        word = FIRST_WORD.match(lines[first])
        if word and word.group(1) not in KEYWORDS:
            match = SHORT_DECL.match(lines[first]) or VAR_DECL.match(lines[first])
            if match:
                names = tuple(
                    name
                    for name in re.findall(r"[A-Za-z_]\w*", match.group(1))
                    if name != "_"
                )
    return Item(kind=kind, start=start, end=end, first=first, names=names)


def _is_func_literal(blank: list[str], first: int) -> bool:
    """Tell ``func (x T) M()`` (method) from ``func (x T) error {`` (literal)."""
    head = blank[first].strip()
    if not head.startswith("func"):
        return False
    after = head[4:].lstrip()
    if not after.startswith("("):
        return False
    depth = 0
    for offset, char in enumerate(after):
        if char == "(":
            depth += 1
        elif char == ")":
            depth -= 1
            if depth == 0:
                rest = after[offset + 1 :].lstrip()
                return not re.match(r"\w+\s*[(\[]", rest)
    return False


def _top_level_names(items: list[Item], lines: list[str]) -> set[str]:
    names: set[str] = set()
    for item in items:
        if item.kind != "decl":
            continue
        head = lines[item.first].strip()
        match = DECL_HEAD.match(head)
        if not match:
            continue
        if match.group(3):
            names.add(match.group(3))
        elif match.group(2):
            for line in lines[item.first + 1 : item.end]:
                word = re.match(r"^\s*(\w+)\b", line)
                if word:
                    names.add(word.group(1))
    return names


def _import_specs(item: Item, lines: list[str]) -> list[tuple[str | None, str]]:
    specs: list[tuple[str | None, str]] = []
    for raw in lines[item.start : item.end + 1]:
        text = raw.strip()
        single = IMPORT_LINE.match(text)
        if single:
            text = single.group(1)
        elif text in ("import", "import (", ")", "("):
            continue
        match = IMPORT_SPEC.match(text)
        if match:
            specs.append((match.group(1), match.group(2)))
    return specs


def _option_like(item: Item, lines: list[str], blank: list[str]) -> bool:
    if OPTION_HEAD.match(blank[item.first].strip()) is None:
        return False
    last = lines[item.end].strip()
    return last.endswith(")") or last.endswith("),")


def plan_fragment(path: str, line: int, code: str, index: int) -> Fragment:
    """Classify a fence and render every variant of its wrapper."""
    blank = blank_literals(code)
    lines = code.rstrip("\n").split("\n")
    items = split_items(lines, blank)
    kinds = {item.kind for item in items}
    body = [item for item in items if item.kind != "import"]

    if not items or "other" in kinds:
        shape = UNCLASSIFIED
    elif not body:
        shape = "import"
    elif all(_option_like(item, lines, blank.split("\n")) for item in body):
        shape = "options"
    elif kinds <= {"import", "decl"}:
        shape = "decl"
    elif kinds <= {"import", "stmt"}:
        shape = "stmt"
    else:
        shape = "mixed"

    fragment = Fragment(
        path=path, line=line, code=code, blank=blank, items=items, shape=shape, index=index
    )
    if shape != UNCLASSIFIED:
        _render(fragment, lines)
    return fragment


def _referenced(fragment: Fragment, name: str) -> bool:
    return re.search(r"\b" + re.escape(name) + r"\b", fragment.blank) is not None


def _prelude(fragment: Fragment, lines: list[str]) -> None:
    """Collect the harness declarations and imports a fragment needs."""
    declared = _top_level_names(fragment.items, lines)
    picked: list[str] = []

    def take(name: str) -> None:
        if name in declared or name in picked:
            return
        picked.append(name)
        for dep in DEPENDS.get(name, ()):
            take(dep)

    for name in PRELUDE:
        if _referenced(fragment, name):
            take(name)
    for dep_name, decl in DEPENDS_DECLS.items():
        if dep_name in picked:
            fragment.prelude.append(decl)

    flags: set[str] = set()
    for name in _free_names(fragment, HANDLER_NAME, declared):
        match = re.search(r"([\w.]+)\{\s*\},\s*" + re.escape(name) + r"\b", fragment.blank)
        flag = match.group(1).split(".")[-1] if match else "NoFlags"
        flags.add(flag)
        fragment.prelude.append(
            f"var {name} = func(context.Context, *AppConfig, {flag}) error {{ return nil }}"
        )
    for name in _free_names(fragment, COMMAND_NAME, declared):
        fragment.plude = None
        fragment.prelude.append(
            f'var {name}, _ = v5.NewCommand[AppConfig]("{name[:-3]}", v5.NoFlags{{}}, nil)'
        )
    for flag in sorted(flags):
        if flag != "NoFlags" and flag not in declared and flag not in PRELUDE:
            fragment.prelude.append(f"type {flag} struct{{}}")

    harness_text = "\n".join(fragment.prelude)
    needed = {alias for alias, _ in PACKAGE_REF.findall(fragment.blank)}
    needed |= {alias for alias, _ in PACKAGE_REF.findall(harness_text)}
    needed |= {"context", "v5"} if fragment.prelude else set()
    shown = _shown_imports(fragment, lines)
    for alias in sorted(needed - shown):
        fragment.imports.append(f'import {alias} "{IMPORTS[alias]}"' if alias != IMPORTS[alias].split("/")[-1] or alias in ("v5",) else f'import "{IMPORTS[alias]}"')


def _free_names(fragment: Fragment, pattern: re.Pattern[str], declared: set[str]) -> list[str]:
    return sorted(
        {
            match.group(1)
            for match in pattern.finditer(fragment.blank)
            if match.group(1) not in declared
        }
    )


def _shown_imports(fragment: Fragment, lines: list[str]) -> set[str]:
    """Aliases the fragment imports itself (verbatim) or gets as blank imports."""
    shown: set[str] = set()
    for item in fragment.items:
        if item.kind != "import":
            continue
        for alias, pkg in _import_specs(item, lines):
            if alias in (None, "", "_", "."):
                shown.add(pkg.rsplit("/", 1)[-1])
            else:
                shown.add(alias)
    return shown


def _render(fragment: Fragment, lines: list[str]) -> None:
    _prelude(fragment, lines)
    fragment.lines = None
    body = [item for item in fragment.items if item.kind != "import"]

    def mapped(item: Item) -> list[tuple[str, int | None]]:
        doc = fragment.line + 1
        return [(text, doc + offset) for offset, text in enumerate(lines[item.start : item.end + 1], start=item.start)]

    imports: list[tuple[str, int | None]] = []
    for item in fragment.items:
        if item.kind != "import":
            continue
        blank_imports = fragment.shape == "import"
        for offset, raw in enumerate(lines[item.start : item.end + 1], start=item.start):
            text = raw
            if blank_imports:
                text = re.sub(r'^(import\s+)?(?:(\w+)\s+)?"', lambda m: (m.group(1) or "") + '_', text)
            imports.append((text, fragment.line + 1 + offset))

    header: list[tuple[str, int | None]] = [("package frag", None), ("", None)]
    header += [(spec, None) for spec in fragment.imports]
    header += [("", None)]
    for decl in fragment.prelude:
        header += [(text, None) for text in decl.split("\n")]
        header += [("", None)]

    def file(tail: list[tuple[str, int | None]]) -> Variant:
        return Variant(lines=header + imports + [("", None)] + tail)

    decls = [item for item in body if item.kind == "decl"]
    stmts = [item for item in body if item.kind == "stmt"]
    hoisted: list[tuple[str, int | None]] = []
    for item in decls:
        hoisted += mapped(item) + [("", None)]

    if fragment.shape in ("decl", "import"):
        fragment.variants[fragment.shape] = file(hoisted)
        return
    if fragment.shape == "options":
        for variant, call in (
            ("cli", 'var _, _ = v5.NewCLI[AppConfig]("app", "My app", AppConfig{},'),
            ("cmd", 'var _, _ = v5.NewCommand[AppConfig]("x", v5.NoFlags{}, nil,'),
        ):
            tail = [(call, None)]
            for item in body:
                tail += [("\t" + text, doc) for text, doc in mapped(item)]
            fragment.variants[variant] = file(tail + [(")", None)])
        return

    tail: list[tuple[str, int | None]] = [("func frag() any {", None)]
    for item in body:
        if item.kind == "decl":
            continue
        tail += [("\t" + text, doc) for text, doc in mapped(item)]
        if item.names:
            tail += [(f"\t{', '.join('_' * len(item.names))} = {', '.join(item.names)}", None)]
    fragment.variants["stmt"] = file(tail + [("\treturn nil", None), ("}", None)])


def add_expr_variant(fragment: Fragment) -> bool:
    """Re-render a single-item statement fragment as ``var _ = <expr>``."""
    body = [item for item in fragment.items if item.kind != "import"]
    if fragment.shape != "stmt" or len(body) != 1:
        return False
    item = body[0]
    lines = fragment.code.rstrip("\n").split("\n")
    expr: list[tuple[str, int | None]] = [("var _ = (", None)]
    for offset, text in enumerate(lines[item.start : item.end + 1], start=item.start):
        expr.append((text, fragment.line + 1 + offset))
    base = fragment.variants["stmt"].lines
    cut = len(base) - len([line for line in base if line[0].startswith("func frag")])  # noqa: E501
    fragment.variants["expr"] = Variant(lines=base[: cut - 1] + expr + [(")", None)])
    return True


def _write(fragment: Fragment, work: str) -> dict[str, str]:
    dirs: dict[str, str] = {}
    for variant, rendered in fragment.variants.items():
        suffix = "" if len(fragment.variants) == 1 else "-" + variant
        name = f"frag/{fragment.index:04d}{suffix}"
        os.makedirs(os.path.join(work, name), exist_ok=True)
        with open(os.path.join(work, name, "main.go"), "w", encoding="utf-8") as handle:
            handle.write("\n".join(text for text, _ in rendered.lines) + "\n")
        dirs[name] = variant
    return dirs


def _diagnostics(output: str) -> tuple[dict[str, list[tuple[int, str]]], list[str]]:
    """Map ``<dir>/main.go:line:col: msg`` lines to their package directory."""
    errors: dict[str, list[tuple[int, str]]] = {}
    rest: list[str] = []
    last: str | None = None
    for raw in output.splitlines():
        line = raw[5:] if raw.startswith("vet: ") else raw
        match = DIAGNOSTIC.match(line)
        if match:
            index, variant, number, message = match.groups()
            name = f"frag/{index}" + (f"-{variant}" if variant else "")
            errors.setdefault(name, []).append((int(number), message))
            last = name
            continue
        if raw.startswith("# ") or not raw.strip():
            continue
        if last and raw.startswith("\t"):
            errors[last][-1] = (errors[last][-1][0], errors[last][-1][1] + " " + raw.strip())
            continue
        rest.append(raw)
    return errors, rest


def _run(args: list[str], cwd: str, env: dict[str, str]) -> tuple[int, str]:
    run = subprocess.run(  # nosec B603
        args,
        cwd=cwd,
        env=env,
        capture_output=True,
        text=True,
        check=False,
        timeout=900,
    )
    return run.returncode, run.stdout + run.stderr


def _doc_line(rendered: Variant, number: int) -> int | None:
    for text, doc in reversed(rendered.lines[: max(number, 1)]):
        if doc is not None:
            return doc
    return None


def check_fragments(
    blocks: list[tuple[str, int, str]],
    *,
    work: str,
    go_bin: str,
    env: dict[str, str],
    fail,
    rel,
) -> dict[str, int]:
    """Type-check every non-program ``go`` fence; returns the shape counts."""
    counts: dict[str, int] = {}
    planned: list[Fragment] = []
    gofmt = shutil.which("gofmt") or os.path.join(os.path.dirname(go_bin), "gofmt")
    for index, (path, line, code) in enumerate(blocks):
        if SKIP_MARKER.search(code):
            counts["skip-validate"] = counts.get("skip-validate", 0) + 1
            print(f"skip-validate: {rel(path)}:{line} (fragment not type-checked)")
            continue
        fragment = plan_fragment(path, line, code, index)
        counts[fragment.shape] = counts.get(fragment.shape, 0) + 1
        if fragment.shape == UNCLASSIFIED:
            fail(
                f"{rel(path)}:{line} Go fragment is unclassified: not an import "
                "block, declaration, statement sequence, option list or "
                "expression; add // skip-validate inside the fence if that is intended"
            )
            continue
        planned.append(fragment)

    failed: dict[int, str] = {}
    for shape in sorted({fragment.shape for fragment in planned}):
        group = [fragment for fragment in planned if fragment.shape == shape]
        errors = _check_group(group, work, go_bin, gofmt, env)
        for fragment in group:
            found = {variant: errors.get(name, []) for name, variant in _write(fragment, work).items()}
            ...
    return counts
