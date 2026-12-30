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
     ``expr``     a lone expression that is no statement -> ``var _ = <expr>``
2. Each fragment becomes one tiny ``package frag`` in the doc-sample module
   that ``check-docs-api.py`` prepares for the doc programs (its replace
   directives point at this repo). Fragments never share a package:
   ``AppConfig`` and ``func main`` recur across pages and would collide.
3. All fragments of one shape go through ONE ``go vet -unreachable=false``
   run (``gofmt -e`` gates the generated files first; the wrapper appends
   ``return nil`` after the snippet, which the unreachable analyzer would
   flag). Diagnostics are mapped back to the doc file and its line.
4. Nothing is skipped silently: a fence that cannot be parsed inside its
   wrapper is reported as ``unclassified``. The only opt-out is a
   ``// skip-validate`` comment inside the fence.

Prelude
-------
Snippets borrow bindings from the prose around them ("given a cli built from
your AppConfig"). The harness declares them at package level, but only those a
fragment references, and never when the fragment declares the name itself
(see PRELUDE). Four name families are inferred per fragment: ``xHandler``
becomes ``func(context.Context, *T, F) error`` with ``T`` the config type the
page builds its CLI from and ``F`` the flags struct passed next to it, ``xCmd``
a ``v5.Command[T, v5.NoFlags]``, ``XFlags`` an empty struct and ``xErr`` an
error. Statements that declare variables the snippet never reads again (the
docs show the result, not the use) get a ``_, _ = a, b`` line after them.
"""

from __future__ import annotations

import dataclasses
import os
import re
import shutil
import subprocess  # nosec B404

UNCLASSIFIED = "unclassified"
Line = tuple[str, int | None]  # (generated Go line, doc line or None)
Diagnostic = tuple[int, str]  # (generated line, compiler message)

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
# fragment references; emitted only when referenced (directly or through
# DEPENDS) and never when the fragment declares the name itself. Keep this
# small: a new entry wants a second page using the name.
PRELUDE: dict[str, str] = {
    "AppConfig": "type AppConfig struct {\n\tVerbose bool\n\tDatabase struct{ Port int }\n}",
    "Config": "type Config struct{ Verbose bool }",
    "Env": "type Env string",
    "Database": "type Database struct{ dsn string }",
    "WorkerPool": "type WorkerPool struct{}",
    "ReportStore": "type ReportStore struct{}",
    "dbStub": "type dbStub struct{}\n\nfunc (*dbStub) Ping(context.Context) error { return nil }",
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
# Other prelude entries an entry needs before it compiles.
DEPENDS: dict[str, tuple[str, ...]] = {
    "cli": ("AppConfig",),
    "cfg": ("AppConfig",),
    "db": ("dbStub",),
}

HANDLER_NAME = re.compile(r"\b([a-z]\w*Handler)\b")
COMMAND_NAME = re.compile(r"\b([a-z]\w*Cmd)\b")
FLAGS_TYPE = re.compile(r"\b([A-Z]\w*Flags)\b")
ERROR_NAME = re.compile(r"\b([a-z]\w*Err)\b")
CONFIG_TYPE = re.compile(r"\b(?:v5|core)\.New(?:CLI|App|ParentCommand)\[(\w+)\]")
OPTION_HEAD = re.compile(
    r"^(?:[A-Za-z_]\w*\.)*(?:With|Without)[A-Z]\w*(?:\[[^\]]*\])?\s*\("
)
IMPORT_KEYWORD = re.compile(r"^import\b")
DECL_HEAD = re.compile(r"^(type|var|const|func)\b\s*(.*)$")
# Left-hand side of a short declaration whose first token is a plain name.
SHORT_DECL = re.compile(r"^\s*((?:[A-Za-z_]\w*\s*,\s*)*[A-Za-z_]\w*)\s*:?=")
VAR_DECL = re.compile(r"^\s*var\s+(\w+)")
FIRST_WORD = re.compile(r"^\s*(\w+)")
CONTINUATION = re.compile(r"(?:[+\-*/%&|^,.=]|&&|\|\||<-)$")
IMPORT_SPEC = re.compile(r'^\s*(?:(\w+|[._])\s+)?"([^"]+)"\s*$')
IMPORT_LINE = re.compile(r"^import\s+(.*)$")
BLANK_IMPORT = re.compile(r'^(\s*(?:import\s+)?)(?:(?:\w+|[._])\s+)?(")')
KEYWORDS = frozenset(
    {
        "break",
        "case",
        "chan",
        "const",
        "continue",
        "default",
        "defer",
        "else",
        "fallthrough",
        "for",
        "func",
        "go",
        "goto",
        "if",
        "import",
        "interface",
        "map",
        "package",
        "range",
        "return",
        "select",
        "struct",
        "switch",
        "type",
        "var",
    }
)
DIAGNOSTIC = re.compile(r"^frag/(\d{4})(?:-([a-z]+))?/main\.go:(\d+):\d+: (.*)$")
NOT_USED = re.compile(r"\bis not used$")
MAX_MESSAGES = 5  # compiler messages printed per fragment variant


@dataclasses.dataclass
class Item:
    """One top-level item of a fence: an import block, a declaration or a statement."""

    kind: str  # import | decl | stmt | other
    start: int  # first line of the item (0-based, into the fence)
    end: int  # last line
    first: int  # first line that carries code
    names: tuple[str, ...] = ()  # variables a statement declares at the top scope


@dataclasses.dataclass
class Variant:
    """One way to compile a fragment: the generated file and its line map."""

    lines: list[Line]


@dataclasses.dataclass
class Fragment:
    path: str
    line: int  # doc line of the opening ```go fence
    code: str
    blank: str
    items: list[Item]
    shape: str
    index: int
    prelude: list[str] = dataclasses.field(default_factory=list)
    harness_imports: list[str] = dataclasses.field(default_factory=list)
    own_imports: list[Line] = dataclasses.field(default_factory=list)
    variants: dict[str, Variant] = dataclasses.field(default_factory=dict)
    dirs: dict[str, str] = dataclasses.field(
        default_factory=dict
    )  # package dir -> variant
    config: str = "AppConfig"  # config struct the page builds its CLI from

    def body(self) -> list[Item]:
        return [item for item in self.items if item.kind != "import"]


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
            while i < n and not code.startswith("*/", i):
                out.append("\n" if code[i] == "\n" else " ")
                i += 1
            out.append("  ")
            i += 2
        elif char in ('"', "'", "`"):
            out.append(" ")
            i += 1
            while i < n and code[i] != char:
                out.append("\n" if code[i] == "\n" else " ")
                i += 2 if char != "`" and code[i] == "\\" else 1
            out.append(" ")
            i += 1
        else:
            out.append(char)
            i += 1
    return "".join(out)


def split_items(lines: list[str], blank: list[str]) -> list[Item]:
    """Split a fence into top-level items at bracket depth zero."""
    items: list[Item] = []
    depth = 0
    start: int | None = None
    pending: int | None = None  # comment lines that introduce the next item
    for index, text in enumerate(blank):
        stripped = text.strip()
        if start is None:
            if not stripped:
                if lines[index].strip().startswith("//") and pending is None:
                    pending = index
                continue
            start = pending if pending is not None else index
            pending = None
        for char in stripped:
            if char in "([{":
                depth += 1
            elif char in ")]}":
                depth -= 1
        if depth <= 0 and not CONTINUATION.search(stripped):
            last = index
            while last > start and not blank[last].strip():
                last -= 1
            items.append(classify(lines, blank, start, last))
            start = None
            depth = 0
    if start is not None:
        items.append(classify(lines, blank, start, len(lines) - 1))
    return items


def classify(lines: list[str], blank: list[str], start: int, end: int) -> Item:
    first = start
    while first < end and not blank[first].strip():
        first += 1
    head = blank[first].strip()
    kind = "stmt"
    if IMPORT_KEYWORD.match(head):
        kind = "import"
    elif head.startswith("package"):
        kind = "other"
    elif DECL_HEAD.match(head) and not _is_func_literal(head):
        kind = "decl"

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


def _is_func_literal(head: str) -> bool:
    """Tell ``func (x T) M()`` (method) from ``func (x T) error {`` (literal)."""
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
                return not re.match(r"\w+\s*[(\[]", after[offset + 1 :].lstrip())
    return False


def _top_level_names(items: list[Item], lines: list[str]) -> set[str]:
    names: set[str] = set()
    for item in items:
        if item.kind != "decl":
            continue
        match = DECL_HEAD.match(lines[item.first].strip())
        keyword, rest = match.groups()  # type: ignore[union-attr]
        if keyword == "func" and rest.startswith("("):
            continue  # method: declares no package-level name
        name = re.match(r"(\w+)", rest)
        if name:
            names.add(name.group(1))
        elif rest.startswith("("):
            for line in lines[item.first + 1 : item.end + 1]:
                word = re.match(r"\s*(\w+)\b", line)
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
        elif text in ("import", "import (", "(", ")"):
            continue
        match = IMPORT_SPEC.match(text)
        if match:
            specs.append((match.group(1), match.group(2)))
    return specs


def _option_like(item: Item, blank: list[str], lines: list[str]) -> bool:
    if not OPTION_HEAD.match(blank[item.first].strip()):
        return False
    last = lines[item.end].strip()
    return last.endswith((")", "),"))


def plan_fragment(path: str, line: int, code: str, index: int) -> Fragment:
    """Classify a fence into a shape and render its wrapper variants."""
    blank = blank_literals(code)
    lines = code.rstrip("\n").split("\n")
    blank_lines = blank.rstrip("\n").split("\n")
    items = split_items(lines, blank_lines)
    kinds = {item.kind for item in items}
    body = [item for item in items if item.kind != "import"]

    if not items or "other" in kinds:
        shape = UNCLASSIFIED
    elif not body:
        shape = "import"
    elif all(_option_like(item, blank_lines, lines) for item in body):
        shape = "options"
    elif kinds <= {"import", "decl"}:
        shape = "decl"
    elif kinds <= {"import", "stmt"}:
        shape = "stmt"
    else:
        shape = "mixed"

    fragment = Fragment(
        path=path,
        line=line,
        code=code,
        blank=blank,
        items=items,
        shape=shape,
        index=index,
    )
    if shape != UNCLASSIFIED:
        _collect_prelude(fragment, lines)
        _render(fragment, lines)
    return fragment


def _referenced(fragment: Fragment, name: str) -> bool:
    return re.search(r"\b" + re.escape(name) + r"\b", fragment.blank) is not None


def _free_names(
    fragment: Fragment, pattern: re.Pattern[str], declared: set[str]
) -> list[str]:
    return sorted(
        {
            match.group(1)
            for match in pattern.finditer(fragment.blank)
            if match.group(1) not in declared and match.group(1) not in PRELUDE
        }
    )


def _collect_prelude(fragment: Fragment, lines: list[str]) -> None:
    """Derive the harness declarations and imports from what the fence references."""
    declared = _top_level_names(fragment.items, lines)
    names: list[str] = []
    extra: list[str] = []
    flags: set[str] = set()

    def take(name: str) -> None:
        if name in declared or name in names:
            return
        names.append(name)
        for dep in DEPENDS.get(name, ()):
            take(dep)

    for name in PRELUDE:
        if _referenced(fragment, name):
            take(name)

    # The config struct the page builds its CLI from (``NewCLI[Config]``).
    config = "AppConfig"
    built = CONFIG_TYPE.search(fragment.blank)
    if built:
        config = built.group(1)
    fragment.config = config

    # xHandler: the handler signature implied by the flags struct next to it.
    for name in _free_names(fragment, HANDLER_NAME, declared):
        match = re.search(
            r"([\w.]+)\{\s*\},\s*" + re.escape(name) + r"\b", fragment.blank
        )
        flag = match.group(1).split(".")[-1] if match else "NoFlags"
        flags.add(flag)
        take(config)
        flag_type = "v5.NoFlags" if flag == "NoFlags" else flag
        extra.append(
            f"var {name} = func(context.Context, *{config}, {flag_type}) error {{ return nil }}"
        )
    # xCmd: a command of the page's config with no flags of its own.
    for name in _free_names(fragment, COMMAND_NAME, declared):
        take(config)
        extra.append(
            f'var {name}, _ = v5.NewCommand[{config}]("{name[:-3]}", v5.NoFlags{{}}, nil)'
        )
    # XFlags / xErr: a flags struct or an error value the prose owns.
    flags |= set(_free_names(fragment, FLAGS_TYPE, declared))
    for name in _free_names(fragment, ERROR_NAME, declared):
        extra.append(f"var {name} error")
    for flag in sorted(flags):
        if flag != "NoFlags" and flag not in declared and flag not in PRELUDE:
            extra.append(f"type {flag} struct{{}}")
    if fragment.shape == "options":
        take(config)  # the wrapper calls v5.NewCLI[config] / v5.NewCommand[config]
    fragment.prelude = [PRELUDE[name] for name in names] + extra

    harness_text = "\n".join(fragment.prelude)
    needed = {alias for alias, _ in PACKAGE_REF.findall(fragment.blank)}
    needed |= {alias for alias, _ in PACKAGE_REF.findall(harness_text)}
    needed |= {"v5"} if fragment.shape == "options" else set()
    for alias in sorted(needed - _shown_imports(fragment, lines)):
        path = IMPORTS[alias]
        if alias == path or path.rsplit("/", 1)[-1] == alias:
            fragment.harness_imports.append(f'import "{path}"')
        else:
            fragment.harness_imports.append(f'import {alias} "{path}"')


def _shown_imports(fragment: Fragment, lines: list[str]) -> set[str]:
    """Aliases the fragment imports itself; the harness adds only the rest."""
    shown: set[str] = set()
    for item in fragment.items:
        if item.kind == "import":
            for alias, pkg in _import_specs(item, lines):
                shown.add(
                    pkg.rsplit("/", 1)[-1] if alias in (None, "", "_", ".") else alias
                )
    return shown


def _comma(mapping: list[Line]) -> list[Line]:
    """End a wrapped fragment line with ``,``: Go needs one when a call continues on the next line."""
    for index in range(len(mapping) - 1, -1, -1):
        text, doc = mapping[index]
        if text.strip():
            if not text.rstrip().endswith(","):
                mapping[index] = (text.rstrip() + ",", doc)
            break
    return mapping


def _expression(mapping: list[Line]) -> list[Line]:
    """Turn the lines of a lone item into the right-hand side of ``var _ = ...``."""
    first = 0
    while first < len(mapping) and not mapping[first][0].strip():
        first += 1
    while first < len(mapping) and mapping[first][0].strip().startswith("//"):
        first += 1
    last = len(mapping) - 1
    while last > first and not mapping[last][0].strip():
        last -= 1
    head = mapping[first][0].strip().rstrip(",;")
    body = [
        (f"var _ = {head}", mapping[first][1]),
        *mapping[first + 1 : last],
    ]
    if last > first:
        body.append((mapping[last][0].rstrip().rstrip(",;"), mapping[last][1]))
    return mapping[:first] + body + mapping[last + 1 :]


def _render(fragment: Fragment, lines: list[str]) -> None:
    """Collect the fragment's own imports and build every wrapper variant."""
    doc = fragment.line + 1
    for item in fragment.items:
        if item.kind != "import":
            continue
        for offset, text in enumerate(
            lines[item.start : item.end + 1], start=item.start
        ):
            if fragment.shape == "import" and '"' in text:
                text = BLANK_IMPORT.sub(r"\1_ \2", text)
            fragment.own_imports.append((text, doc + offset))

    header: list[Line] = [("package frag", None), ("", None)]
    header += [(spec, None) for spec in fragment.harness_imports]
    header += fragment.own_imports
    if fragment.harness_imports or fragment.own_imports:
        header.append(("", None))
    for decl in fragment.prelude:
        header += [(text, None) for text in decl.split("\n")]
        header.append(("", None))

    def mapped(item: Item, indent: str = "\t") -> list[Line]:
        chunk = lines[item.start : item.end + 1]
        return [
            (indent + text, doc + offset)
            for offset, text in enumerate(chunk, start=item.start)
        ]

    body = fragment.body()
    decls: list[Line] = []
    for item in body:
        if item.kind == "decl":
            decls += mapped(item, "") + [("", None)]

    if fragment.shape in ("decl", "import"):
        fragment.variants[fragment.shape] = Variant(header + decls)
    elif fragment.shape == "options":
        config = fragment.config
        for variant, call in (
            ("cli", f'var _, _ = v5.NewCLI[{config}]("app", "My app", {config}{{}},'),
            ("cmd", f'var _, _ = v5.NewCommand[{config}]("x", v5.NoFlags{{}}, nil,'),
        ):
            tail: list[Line] = [(call, None)]
            for item in body:
                tail += _comma(mapped(item))
            fragment.variants[variant] = Variant(header + tail + [(")", None)])
    else:
        tail = [("func frag() any {", None)]
        for item in body:
            if item.kind == "stmt":
                tail += mapped(item)
                if item.names:
                    blanks = ", ".join("_" * len(item.names))
                    tail.append((f"\t{blanks} = {', '.join(item.names)}", None))
        fragment.variants["stmt"] = Variant(
            header + decls + tail + [("\treturn nil", None), ("}", None)]
        )


def _can_wrap_expr(fragment: Fragment) -> bool:
    return (
        fragment.shape == "stmt"
        and len(fragment.body()) == 1
        and "expr" not in fragment.variants
    )


def _add_expr_variant(fragment: Fragment) -> None:
    """Re-wrap a lone statement as ``var _ = <expr>`` when Go rejects it as a statement."""
    stmt = fragment.variants["stmt"].lines
    head = next(i for i, (text, _) in enumerate(stmt) if text.startswith("func frag()"))
    item = fragment.body()[0]
    chunk = fragment.code.rstrip("\n").split("\n")[item.start : item.end + 1]
    tail = _expression(
        [
            (text, fragment.line + 1 + offset)
            for offset, text in enumerate(chunk, start=item.start)
        ]
    )
    fragment.variants["expr"] = Variant(stmt[:head] + tail)


def _write(fragment: Fragment, work: str) -> dict[str, str]:
    """Write every variant to its own package directory; returns dir -> variant."""
    dirs: dict[str, str] = {}
    for variant, rendered in fragment.variants.items():
        suffix = "" if len(fragment.variants) == 1 else "-" + variant
        name = f"frag/{fragment.index:04d}{suffix}"
        os.makedirs(os.path.join(work, name), exist_ok=True)
        with open(os.path.join(work, name, "main.go"), "w", encoding="utf-8") as handle:
            handle.write("\n".join(text for text, _ in rendered.lines) + "\n")
        dirs[name] = variant
    return dirs


def _run(args: list[str], cwd: str, env: dict[str, str], stdout: bool = True) -> str:
    try:
        run = subprocess.run(  # nosec B603
            args,
            cwd=cwd,
            env=env,
            capture_output=True,
            text=True,
            check=False,
            timeout=900,
        )
    except subprocess.TimeoutExpired:
        return f"{args[0]}: timed out after 900s"
    return (run.stdout if stdout else "") + run.stderr


def _diagnostics(output: str) -> tuple[dict[str, list[Diagnostic]], list[str]]:
    """Map ``<dir>/main.go:line:col: msg`` lines to their package directory."""
    errors: dict[str, list[Diagnostic]] = {}
    rest: list[str] = []
    last: str | None = None
    for raw in output.splitlines():
        text = raw.removeprefix("vet: ")
        match = DIAGNOSTIC.match(text)
        if match:
            index, variant, number, message = match.groups()
            name = f"frag/{index}" + (f"-{variant}" if variant else "")
            errors.setdefault(name, []).append((int(number), message))
            last = name
        elif raw.startswith("# ") or not raw.strip():
            continue
        elif last and raw.startswith("\t"):
            number, message = errors[last][-1]
            errors[last][-1] = (number, f"{message} {raw.strip()}")
        else:
            rest.append(raw)
    # ``-mod=mod`` reports how it resolved a package; only real failures matter.
    noise = re.compile(r"^go: (finding module|found|downloading)\b")
    return errors, [line for line in rest if not noise.match(line)]


def _doc_line(rendered: Variant, number: int) -> int | None:
    """Doc line of a generated line; harness-inserted lines take the line before."""
    for _, doc in reversed(rendered.lines[: max(number, 1)]):
        if doc is not None:
            return doc
    return None


def _report(
    fragment: Fragment,
    errors: dict[str, list[Diagnostic]],
    verdict: str,
    fail,
    rel,
) -> None:
    if verdict == UNCLASSIFIED:
        what = (
            "is unclassified: it does not parse inside its wrapper; "
            "add // skip-validate inside the fence if that is intended"
        )
    else:
        what = "does not type-check"
    lines: list[str] = []
    for variant in sorted(errors, key=lambda name: (len(errors[name]), name)):
        if len(fragment.variants) > 1:
            lines.append(f"    wrapped as {variant}:")
        rendered = fragment.variants.get(variant)
        for number, message in errors[variant][:MAX_MESSAGES]:
            where = (_doc_line(rendered, number) if rendered else None) or fragment.line
            lines.append(f"    {rel(fragment.path)}:{where}: {message}")
        if len(errors[variant]) > MAX_MESSAGES:
            lines.append(f"    ... and {len(errors[variant]) - MAX_MESSAGES} more")
    fail(
        f"{rel(fragment.path)}:{fragment.line} Go fragment ({fragment.shape}) {what}:\n"
        + "\n".join(lines)
    )


def _check_group(
    group: list[Fragment],
    work: str,
    go_bin: str,
    gofmt: str | None,
    env: dict[str, str],
    fail,
    rel,
) -> list[tuple[Fragment, str]]:
    """Type-check all fragments of one shape; returns (fragment, verdict) pairs."""
    verdicts: list[tuple[Fragment, str]] = []
    todo = list(group)
    for _round in range(3):
        if not todo:
            break
        names: list[str] = []
        for fragment in todo:
            fragment.dirs = _write(fragment, work)
            names += list(fragment.dirs)
        names.sort()

        parse_errors: dict[str, list[Diagnostic]] = {}
        if gofmt:
            files = [f"{name}/main.go" for name in names]
            # gofmt echoes formatted source on stdout; only its errors matter.
            parse_errors, rest = _diagnostics(
                _run([gofmt, "-e", *files], work, env, stdout=False)
            )
            if rest:
                fail(
                    "gofmt on the generated fragment files failed:\n" + "\n".join(rest)
                )
                return verdicts + [(fragment, fragment.shape) for fragment in todo]

        parseable = [name for name in names if name not in parse_errors]
        vet_errors: dict[str, list[Diagnostic]] = {}
        if parseable:
            # The wrapper appends ``return nil`` after the snippet, which the
            # unreachable analyzer would flag whenever the snippet ends in a return.
            output = _run(
                [
                    go_bin,
                    "vet",
                    "-unreachable=false",
                    *[f"./{name}" for name in parseable],
                ],
                work,
                env,
            )
            vet_errors, rest = _diagnostics(output)
            if rest:
                fail(
                    f"go vet on {len(parseable)} doc fragments failed:\n"
                    + "\n".join(rest)
                )
                return verdicts + [(fragment, fragment.shape) for fragment in todo]

        retry: list[Fragment] = []
        for fragment in todo:
            found = {
                variant: parse_errors.get(name, []) or vet_errors.get(name, [])
                for name, variant in fragment.dirs.items()
            }
            if any(not errors for errors in found.values()):
                clean = [variant for variant, errors in found.items() if not errors]
                verdict = (
                    "expr"
                    if "expr" in clean and "stmt" not in clean
                    else fragment.shape
                )
                verdicts.append((fragment, verdict))
            elif (
                not any(name in parse_errors for name in fragment.dirs)
                and _can_wrap_expr(fragment)
                and all(
                    NOT_USED.search(message)
                    for errors in found.values()
                    for _, message in errors
                )
            ):
                _add_expr_variant(fragment)
                retry.append(fragment)
            else:
                verdict = (
                    UNCLASSIFIED
                    if all(fragment.dirs)
                    and all(name in parse_errors for name in fragment.dirs)
                    else fragment.shape
                )
                _report(fragment, found, verdict, fail, rel)
                verdicts.append((fragment, verdict))
        todo = retry
    return verdicts


def check_fragments(
    blocks: list[tuple[str, int, str]],
    *,
    work: str,
    go_bin: str,
    env: dict[str, str],
    fail,
    rel,
) -> dict[str, int]:
    """Type-check every non-program ``go`` fence; returns verdict -> count."""
    counts: dict[str, int] = {}
    planned: list[Fragment] = []
    gofmt = shutil.which("gofmt") or os.path.join(os.path.dirname(go_bin), "gofmt")
    if not os.path.exists(gofmt):
        gofmt = None
    for index, (path, line, code) in enumerate(blocks):
        if SKIP_MARKER.search(code):
            counts["skip-validate"] = counts.get("skip-validate", 0) + 1
            print(f"skip-validate: {rel(path)}:{line} (fragment not type-checked)")
            continue
        fragment = plan_fragment(path, line, code, index)
        if fragment.shape == UNCLASSIFIED:
            counts[UNCLASSIFIED] = counts.get(UNCLASSIFIED, 0) + 1
            fail(
                f"{rel(path)}:{line} Go fragment is unclassified: not an import block, "
                "declaration, statement sequence, option list or expression; add "
                "// skip-validate inside the fence if that is intended"
            )
            continue
        planned.append(fragment)

    for shape in sorted({fragment.shape for fragment in planned}):
        group = [fragment for fragment in planned if fragment.shape == shape]
        for _fragment, verdict in _check_group(
            group, work, go_bin, gofmt, env, fail, rel
        ):
            counts[verdict] = counts.get(verdict, 0) + 1
    return counts
