TITLE: (comment on #59, not a new issue) module-inventory: a stale go.work is ignored on master, no test pins it

> [!NOTE]
> Filing decision, 2026-12-30 — this block is for the repo owner, not GitHub text.
> The TODO row R11 text ("module-inventory flags go.work `use` paths outside the repo root") held at `4ce7f37`, the binary in use, and is already gone on master: MI1 (`e898b7e96`, `101855ffd`, `bc813efb5`, committed 2026-12-29 22:14) made every `go.mod` the inventory and module-inventory stopped reading `go.work`. A new bug issue would report a fixed defect, so the text below is a comment on #59, the module-inventory issue, with #100 (the same class in gomod drift, fixed 2026-11-11) as the precedent. The only open delta is the missing regression test; tracking that as its own issue is the owner's call.
> Consumer follow-up after the next BuildFlow binary bump: cmdguard's 13 infos drop to 0 (its layout replayed on an `abdaa3270` build: 0 findings), R11's first half closes as fixed upstream, and the AGENTS.md "Lint Strategy" sentence that still lists `module-inventory` under "NOT accepted, still visible" goes stale.

## Comment for #59 (paste as-is)

Same class as #100 in module-inventory, from a consumer at `4ce7f37`: every out-of-root `go.work` `use` entry became a `dependabot-module-uncovered` info — `goWorkModuleInventory` took every `use` path (`tools/providers/module_inventory_parse.go:27-50` at that commit). cmdguard's untracked `go.work` has 13 absolute `/home/lars/projects/go-output/*` entries: 13 infos per run, all at `go.work:1`.

`a/go.mod` + `b/go.mod` + a `go.work` with `use ./a`, `use ./b`, `use ../outside-mod`:

```text
$ buildflow -s module-inventory --format finding     # 4ce7f37
info  go.work:1:1                    go.work module "/../outside-mod" has no dependabot gomod entry; its go.mod updates are not automated (add an entry if coverage is intended)
info  .github/workflows/ci.yml:7:1   go.work module ./../outside-mod/... is missing from .github/workflows/ci.yml's PACKAGES; the workflow does not build it
$ # same tree on an abdaa3270 build: "findings": []
```

MI1 covers it on master; the `4ce7f37` binary still shows it. Nothing pins it: `module_inventory_test.go` at `abdaa3270` writes no `go.work`, and `goWorkModuleInventory` is still there for apidiff, so a re-wire brings the 13 back silently. One fixture with a stale `go.work` (one in-root, one out-of-root `use`) and a 0-findings assertion closes that.

## Evidence (verified 2026-12-30, not posted)

Versions

- Binary in use: `buildflow version 4ce7f37` = `4ce7f37bbf28837201053f275b885185b1660ea3` (2026-12-28 12:02:59 +0100). Its store path `3yc73lpf…-buildflow-4ce7f37` was registered 2026-12-28 13:51:55 +0100 (`nix path-info --json`, `registrationTime`), four minutes before cmdguard's 2026-12-28T12:55Z `module-inventory` row — that row is the `4ce7f37` verdict.
- Master at read time: `abdaa327046ee422886c47f7fd13ae6963584c94` (2026-12-30 07:59:58 +0100), 308 commits after the binary's commit. HEAD moves with the auto-commit daemon; line numbers below are pinned to these two hashes.
- Master build for the replay: `git archive abdaa3270…` into scratch, `GOFLAGS=-mod=readonly go build ./cmd/buildflow` (the `../branching-flow` replace resolved by a scratch symlink to the sibling checkout; the BuildFlow checkout was not written).

Source at `4ce7f37`

- `tools/providers/module_inventory.go:23` — "Surfaces checked (go.work `use` is the truth)"; `:107` `inventory, err := goWorkModuleInventory(workDir)`.
- `tools/providers/module_inventory_parse.go:27-50` — `goWorkModuleInventory` reads `<workDir>/go.work` through `modfile.ParseWork` and stores `normalizeModuleDir(use.Path)` for every `use` (`:46`); no stat, no root check. `trimDirValue` (`:185`) strips one `./` and a trailing `/` only, so `../x` and absolute paths pass through unchanged.
- `tools/providers/module_inventory.go:183-203` — every inventory dir without a dependabot entry is a `dependabot-module-uncovered` info at `go.work:1`; `:234-252` — the same dir is a `workflow-module-uncovered` info per `PACKAGES:` declaration.

Source at `abdaa3270`

- `tools/providers/module_inventory.go:22-24` — "The inventory is every tracked go.mod: the repository deleted go.work on 2026-11-27, so the module walkers enumerate modules from the git index and a stale go.work in a consumer repository is never read."; `:122` `inventory := goModuleInventory(workDir)`.
- `tools/providers/module_inventory_parse.go:54-69` — `goModuleInventory` walks `**/go.mod`, `go.mod` through the FileIndex; `:57` "go.work is never read"; `goWorkModuleInventory` (`:29`) stays only because apidiff calls it (`:4-5`).
- `TODO_LIST.md:216` — `~~MI1~~ PARTIAL 2026-12-30`, "Shipped 2026-12-30: the trigger follows `go.mod` (every tracked go.mod is the inventory)"; `CHANGELOG.md:13` — "`module-inventory` runs again: its trigger follows the modules, not the deleted go.work (TODO MI1)."
- Tests: `tools/providers/module_inventory_test.go` at `abdaa3270` asserts twice that a message does not contain "go.work" (`:95`, `:170`) and `TestModuleInventory_TriggerMatchesGoModOnlyTree` (`:312`) pins the trigger; no test writes a `go.work`. `tools/providers/module_inventory_normalize_test.go:10-23` — `TestNormalizeModuleDir` cases: `.`, `./`, `./client`, `client`, `./a/b`, `./a/b/`, and `./tools` wrapped in spaces; no `../` and no absolute path.

Runs

- Fixture `gowork-outside` (files above plus `../outside-mod/go.mod`, `.github/workflows/ci.yml` with `PACKAGES: ./a/... ./b/...`), `buildflow -s module-inventory --format finding`, exit 0 both times: `4ce7f37` → 2 findings, both `info`, both `confidence 0.75`; `abdaa3270` build → `"findings": []`, `"total": 0`.
- cmdguard layout copied to scratch (`go.work`, the nine `go.mod` files, `.github/dependabot.yml`, the seven workflow files): `4ce7f37` → 13 findings, all `dependabot-module-uncovered` info; `abdaa3270` build → 0 findings.
- Consumer record, BuildFlow state DB `~/.local/state/buildflow/buildflow.db`, table `step_outputs`, read with `sqlite3 -readonly`: cmdguard `module-inventory` rows `{"finding_count":13,"severity_counts":{"info":13}}` at 2026-12-28T12:55:08Z (git head `f53ac97`), 2026-12-19T17:56:32Z (`96b530a`), 2026-12-16T14:43:00Z (`016f6bc`).
- cmdguard itself, single step only (`buildflow -s module-inventory --format finding --result-cache=false`, 2026-12-30 17:00 and 17:02 +0100, no full run, repo untouched): `4ce7f37` → 13 findings, every one `dependabot-module-uncovered` info at `go.work:1`, messages `go.work module "//home/lars/projects/go-output/<sub>" has no dependabot gomod entry; its go.mod updates are not automated (add an entry if coverage is intended)`; `abdaa3270` build → `"total": 0`. BuildFlow's own preflight on the first run: `[env/binary-freshness] binary was built at 4ce7f37 but HEAD is abdaa32 in the BuildFlow repo ... results may not reflect current code`.

Why 13

- `go.work` in cmdguard: 9 in-root `use` lines (`.`, `core`, `flightrecorder`, `glamour`, `lint`, `prompts`, `schema`, `spinner`, `telemetry`), 13 out-of-root lines (absolute `/home/lars/projects/go-output` plus 12 of its sub-modules); `go.work` is untracked (`.gitignore:99`). `.github/dependabot.yml` has 9 `gomod` entries, no workflow declares `PACKAGES:`, so 22 inventory dirs minus 9 covered = 13 infos, one per out-of-root `use`. The 2026-12-07 status report says "fourteen" `use` lines; the file has 13.

GitHub

- `gh issue list -R LarsArtmann/BuildFlow --state all --search "module-inventory go.work"` → #59 (CLOSED 2026-10-16). `--search "go.work outside"` → #100 (CLOSED 2026-11-11: `DetectGoWorkDrift` now stats `<root>/<use.Path>/go.mod`; "Out-of-root `use` entries (sibling checkouts living outside the repo root) are no longer flagged"), #89, #74. No PR matches `module-inventory go.work` or `module inventory go.mod`.

UNVERIFIED

- cmdguard's own next FULL run on a post-MI1 binary (only the single `module-inventory` step was run there, see above; a full run was out of scope for this task).
- Other `go.work` readers on an untracked file with out-of-root entries (`go-work-sync`, `go-work-vendor`, apidiff) were not exercised; only module-inventory was in scope.
