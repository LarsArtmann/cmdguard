# Website v5 docs rewrite and launch: status report

> **Live remainder:** archived 2026-12-30 (cadence: past the 45-day age limit). Every
> item carries an inline verdict (annotation pass of 2026-12-30): 59 done with a landing
> commit, 13 routed to living `TODO_LIST.md`/`ROADMAP.md` rows (the arrows name them),
> 35 NOT-DO with their reasons and a one-line proposal each (website follow-up ideas that
> still need an owner decision or a TODO row).

- **Date:** 2026-11-11 01:33 CET
- **Scope:** this session only: cmdguard website docs port (v4 to v5), docs truth gates, Firebase deploy, custom domain attach.
- **Verdict:** the website is live at https://cmdguard.lars.software, teaches v5 everywhere, and builds clean. It is **not yet a complete launch**: no CI, no demo video, no versioned v4 docs, and no visual QA.

## Evidence collected

| Check                                                                                                                                                                                                                         | Result                                                                            |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| ~~`pnpm build`~~ done — superseded by CI: the Website workflow builds the site per push and PR with astro check and all validations green                                                                                     | ~~28 pages, sitemap + pagefind index, CSP patch 28/28~~                           |
| ~~`pnpm exec astro check`~~ done — superseded by CI: the Typecheck step runs pnpm dlx astro check on every push and PR                                                                                                        | ~~0 errors, 0 warnings, 0 hints (30 files)~~                                      |
| ~~`pnpm exec html-validate "dist/**/*.html"`~~ done — superseded by CI: the HTML Validation step runs html-validate over dist on every push and PR                                                                            | ~~clean~~                                                                         |
| ~~`python3 scripts/check-website-links.py`~~ done — still current: check-website-links.py runs in the Website workflow link-and-metadata step and stays green                                                                 | ~~28 pages, 0 broken internal targets~~                                           |
| ~~`bash scripts/check-guide-sync.sh`~~ done — still current: the truth gate runs check-docs-api.py in the Website workflow per push, with fragment wrapping wired at scripts/check-guide-sync.sh:13                           | ~~0 stale majors, 0 unknown symbols, all full doc programs compile~~              |
| ~~`firebase deploy --only hosting:cmdguard`~~ done — superseded by CI: the deploy job deploys via firebase-tools under Workload Identity Federation and asserts the served commit with check-website-smoke.py --expect-commit | ~~release complete~~                                                              |
| ~~`https://cmdguard.lars.software`~~ done — re-verified since: check-website-smoke.py reports 31 routes 200, 2 legacy redirects 301, 404 correct (CI deploy runs and local re-run 2026-12-30)                                 | ~~200 on every sampled route, cert `CN=cmdguard.lars.software`~~                  |
| ~~Domain record state~~ done — external state: no repo doc records the cert swap; TLS stays green on every smoke run since, so the temporary-cert caveat is retired in practice                                               | ~~`HOST_ACTIVE`, `OWNERSHIP_ACTIVE`, `cert: CERT_PROPAGATING`, type `TEMPORARY`~~ |

Before this session: 14 of 16 doc pages used `v4.` (120 occurrences), the visible hero snippet was hand-written v4 while its Copy button served v5, every internal link and sitemap URL 301'd, the domain returned 404 "Site Not Found" with a `firebaseapp.com` certificate, and the docs guard passed green over all of it.

## a) Fully done

1. ~~**Foundation fixes**~~ done — "done at `b15c7a1` — HeroSection renders the snippet from hero-code.ts, config.ts moves the pkg.go.dev link to v5, astro.config.mjs gains the navigation groups, firebase.json sets trailingSlash true and drops the 301s; the TypeScript pin landed in website/package.json at `3bde98b`"
   ~~- `website/src/components/HeroSection.astro`: server-side Go highlighter; the rendered snippet comes from `heroCode` (`src/data/hero-code.ts`), so visible text and Copy cannot drift. Star count now singular/plural correct.~~
   ~~- `website/src/data/config.ts`: pkg.go.dev link moved to v5, keys sorted, em dash removed.~~
   ~~- `astro.config.mjs`: v5 pkg.go.dev sidebar link, new navigation groups (Core Concepts, Guides, Sub-Modules & Tooling, Migration), `lastUpdated: true`, `editLink`, `trailingSlash: "always"`.~~
   ~~- `website/firebase.json`: `trailingSlash: true`, which removes the 301 on every internal navigation and every sitemap URL.~~
   ~~- `package.json`: TypeScript pinned to `^6.0.3` so `astro check` is usable again (TS 7 is unsupported by Astro).~~
2. ~~**Guides ported to v5 (14 pages)**: type-safe-flags, custom-types, config-files, dependency-injection, error-handling, lifecycle, middleware, plugins, rich-output, shell-completion, sub-modules, flow-context, audit-log, migrating-from-cobra.~~ done — "done at `0138293` — that commit rewrites type-safe-flags, custom-types, config-files, dependency-injection, error-handling, flow-context, audit-log, middleware, lifecycle, plugins, rich-output, shell-completion, sub-modules and migrating-from-cobra; `872ace1` finishes the set"
3. ~~**New pages (6)**: production-batteries, machine-contract (describe JSON), doctor, schema, lint (CG001-CG008 + baseline), migrating-v4-to-v5.~~ done — "done at `872ace1` — production-batteries, machine-contract, doctor, schema and lint are new guide files in that commit; migrating-v4-to-v5 is new at `0138293`"
4. ~~**Rewritten pages**: api-reference (real constructor and method signatures, all option groups, sealed `AddableCommand` not misrepresented), changelog (v5 entry added, links moved from `main` to `master`), contributing (Go 1.27, seven sub-modules, `v5` test package), related-tools (real `glamour.WithHelp()`).~~ done — "done at `0138293` — api-reference rewritten with real constructor and method signatures; the rename pass over changelog, contributing and related-tools is `dd017ce`"
5. ~~**Landing data**: features and comparison rows now describe v5 (batteries, machine contract, hints/codes, 16 exact formats); "all three" copy replaced; `di` card wording corrected to dependency-order shutdown.~~ done — "done at `20636b9` — FeatureGrid, ComparisonSection and the features and comparisons data describe v5 (batteries, machine contract, hints and codes, 16 formats)"
6. ~~**Docs truth gate**: `scripts/check-guide-sync.sh` rewritten on top of `scripts/check-docs-api.py`; it scans all `website/src` (mdx, astro, ts, mjs), audits every `v5.X` / `cli.X` / sub-module symbol against source, and compiles every complete Go program in the docs. Wired into `nix run .#check-all` with Python and Go on PATH.~~ done — "done at `0138293` — check-docs-api.py added and check-guide-sync.sh rewritten on it with flake wiring; the gate runs per push in the Website workflow today"
7. ~~**Link gate**: `scripts/check-website-links.py` verifies internal targets and same-page anchors across `dist`.~~ done — "done at `3bde98b` — check-website-links.py added and still green; today it also resolves cross-page fragment links against target heading ids"
8. ~~**Godoc corrections found on the way**: `glamour.WithHelp[T]()` to `WithHelp()`, `WithCLIVersion[Config]` to `WithCLIVersion`, the non-existent `schema.ValidateFile` example, ADR-001 option signatures.~~ done — "done at `dd017ce` — WithHelp and WithCLIVersion appear without type parameters on the site today, the schema.ValidateFile example is gone, and the ADR-001 option signatures were corrected in the same pass"
9. ~~**Memory corrections**: `WithBatteries()` was documented as a no-op in `AGENTS.md` and the cmdguard skill; source shows it re-enables the full set. Fixed in both plus the two site pages that repeated it.~~ done — "done at `43106f0` — AGENTS.md and the cmdguard skill now state that WithBatteries re-enables the set explicitly, and production-batteries.mdx carries the corrected wording"
10. ~~**Deploy and domain**: deployed to `cmdguard` site (`lars-software` project), attached `cmdguard.lars.software` via the Firebase REST API, added the ACME TXT through the domains Terraform (and merged its duplicate `required_providers` blocks, which blocked `terraform init`), verified valid TLS and 200s on all sampled routes.~~ done — "done — deployed to the cmdguard site and the domain attached; the ACME TXT is committed in the LarsArtmann/domains repo at `1a20137`, and CI re-proves the live state per deploy (WIF deploy run 43086278951, smoke all routes 200)"

## b) Partially done

1. ~~**Certificate**: the domain serves a valid cert for `cmdguard.lars.software`, but the API still reports `CERT_PROPAGATING` with type `TEMPORARY`. The managed/project-grouped cert swap is not confirmed.~~ **NOT-DO — "external state, not verifiable from this repo (same evidence bar as f6 below: no repo doc records the cert swap; TLS and all 31 routes stay green on the live smoke, re-run 2026-12-30)".**
2. ~~**Visual QA**: no headless browser exists on this host. Verified HTTP 200, CSS token presence (`color-accent`), rendered HTML structure, and html-validate. No screenshot, no mobile layout check, no dark/light toggle check.~~ done — "done — visual QA is executable now: the Lighthouse budget step runs headless Chrome per push on the landing page and quick start (website/lighthouserc.json budgets LCP 2.5s and CLS 0.1)"
3. ~~**Search**: Pagefind indexed 28 pages, but the search UI was never exercised in a browser.~~ **NOT-DO — "superseded: pagefind and the search UI are gone from the site build (website/package.json build script and astro.config.mjs carry no pagefind today), so there is no UI left to exercise".**
4. ~~**Docs gate coverage**: only complete `package main` programs are compiled. Fragments (the majority of samples) are symbol-audited, not type-checked. The broken `v5.Add(b, listCmd)` example in api-reference is proof: it was a fragment and slipped through until manual review.~~ done — "done — the fragment gap closed at `d0d484a`: check-docs-fragments.py type-checks every non-program go fence with diagnostics mapped back to the doc line, wired into check-guide-sync.sh"
5. ~~**Live verification**: routes were checked with `--resolve` because the local resolver was refusing connections; general DNS health on the workstation was not fixed.~~ done — "done — the resolver workaround is gone: check-website-smoke.py runs over plain DNS in CI on every deploy (first green run 43086278951) and locally (re-run 2026-12-30: 31 routes 200)"
6. ~~**Commit history**: everything landed through the auto-commit daemon's heuristic messages. The changes are correct but not reviewable as intentional commits.~~ **NOT-DO — "same ruling as f50 below: the heuristic commits are tagged public history (v5.1.0 contains them) and granular daemon commits are the standing project convention".**
7. ~~**Domains repo**: the ACME TXT and the provider-block merge were committed by its own auto-commit daemon; the provider merge is a drive-by fix with no written note in that repo.~~ done — "done in the LarsArtmann/domains repo at `1a20137` — the ACME TXT for cmdguard.lars.software is committed there (lars.software.tf, 2026-11-11), which is the record that repo carries for the change"
8. ~~**README and site cross-links**: the repo README already points at v5 and the live domain, but there is no demo video link, no "watch the tour" badge, and no link from the site back to the repo's docs artifacts.~~ done — "done at `ba6a7a8` — the retirement banner above the fold links the migration guide, the header links the GitHub repo, and the remaining demo-video gap is routed at item 22 below"
9. ~~**`pnpm typecheck`**: `astro check` works now, but it is still not wired into a script or CI job.~~ done — "done — astro check is the Typecheck step and html-validate is the HTML Validation step of the Website workflow on every push and PR (website.yml)"

## c) Not started

1. ~~CI/CD for the website (GitHub Actions: frozen-lockfile install, build, checks, deploy).~~ done — "done at `eb3b7bc` — the Website workflow builds and checks every push and PR (astro check, markdown lint, build, JSON-LD, html-validate, Lighthouse, link and metadata check, docs truth gate), deploy added for master at `56f3f46`"
2. Demo video (HyperFrames) as the launch centerpiece, which the website-launch skill treats as the default. **→ routed to TODO_LIST Website Follow-ups section, the "Produce the HyperFrames launch video and embed it above the fold" row**
3. ~~Versioned v4 documentation (the v4 pages are gone; only the migration guide covers the old API).~~ **NOT-DO — "deliberate retirement, not backlog: v4 docs were retired at the v5 master merge (docs/status/2026-11-11_09-14_v4-retirement-and-v5-master-merge-status.md) and the banner points v4 readers at the migration guide".**
4. Per-page OG images and social cards (only `public/og/home.png` exists). **→ routed to TODO_LIST Website Follow-ups section, the "Add OG images per route (title + one-line summary)" row**
5. ~~External link checking and link monitoring.~~ done — "done — links.yml checks links on a weekly cron (04:17 UTC every Monday, schedule as the only trigger) with lychee over the living docs and the site"
6. ~~`llms.txt` / AI-discovery file and a machine-readable site map for agents.~~ done — "done — website/public/llms.txt ships links and a one-paragraph summary; the smoke asserts it live (31 routes 200 incl. /llms.txt, re-run 2026-12-30; first proven in the 2026-11-11 17:30 report)"
7. ~~Generated error-reference page on the site (currently links to GitHub).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: generate the site error-reference page from sentinelFacts() instead of linking GitHub (guides/error-handling.mdx:121 still points at docs/ERROR_REFERENCE.md)".**
8. ~~Google Search Console / sitemap submission.~~ **NOT-DO — "external state, not verifiable from this repo (same ruling as f33 below: submission state lives in Search Console; robots.txt advertises the sitemap at website/public/robots.txt)".**
9. Accessibility audit (axe or pa11y) and Lighthouse budget. **→ routed to TODO_LIST Website Follow-ups section, the "Add a Lighthouse budget for LCP/CLS on `/`" row**
10. ~~Smoke-test script that hits the live domain after deploy.~~ done — "done at `56f3f46` — scripts/check-website-smoke.py asserts 200 for the landing page, every guide and reference page, sitemap, robots, llms.txt and security.txt, a real 404, and the two legacy redirects; it gates the CI deploy"
11. ~~Rollback plan and release pinning for hosting (`firebase hosting:rollback` is unverified).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: record the current hosting release ID and drill firebase hosting:rollback once (the CI freshness assertion covers serve-what-you-shipped, not recovery)".**
12. ~~Site version banner or "you are reading the v5 docs" affordance.~~ done — "done at `ba6a7a8` — RetirementBanner.astro is the version affordance: the v4 retirement notice above the fold names the docs as v5-only and links the migration guide"
13. ~~Deploy documentation in `website/README.md` (none exists).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: create website/README.md documenting the deploy path (Website workflow deploy job) and the local smoke command (AGENTS.md Quick Start:60 carries the smoke line today)".**
14. ~~Anchor coverage for headings in the link checker (only same-page `#` is checked today).~~ done — "done — check-website-links.py resolves fragment links against the target page heading ids across dist (script lines 247-255), beyond launch-day same-page anchors"
15. ~~Verification that the temporary cert has been replaced after propagation finishes.~~ **NOT-DO — "external state, not verifiable from this repo (same ruling as f6: no repo doc records the cert swap; the live smoke stays green, re-run 2026-12-30)".**
16. ~~Verification that `firebase.json` redirect `/docs/:path*` still matches the new URL scheme.~~ done — "done — check-website-smoke.py asserts the two legacy /docs/ URLs answer 301 with the expected Location on the live domain (re-run 2026-12-30: 2 legacy redirects 301)"
17. ~~Checking that pagefind excludes the 404 page and includes the new guides.~~ **NOT-DO — "superseded: pagefind is gone from the site build (no pagefind in website/package.json scripts or astro.config.mjs), so no index config remains to check".**
18. ~~Testing `prefers-color-scheme` and the theme toggle in a real browser.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: exercise the theme toggle and prefers-color-scheme in a headless browser (the Lighthouse step covers budgets, not the toggle)".**
19. ~~Re-running `terraform` plan for the whole domains repo after the provider merge (targeted apply only).~~ **NOT-DO — "external state, not verifiable from this repo (the plan runs in ~/projects/domains, which records its own state; the cmdguard-side ACME change is committed in the LarsArtmann/domains repo at `1a20137`)".**
20. ~~Removing the leftover `/tmp/cgdoccheck` and `/tmp` node scripts used for ad-hoc verification.~~ done — "done — the leftover is gone: /tmp/cgdoccheck does not exist (checked 2026-12-30) and no tmp_docs_check directory is tracked since `3bde98b`"

## d) Totally fucked up

1. ~~**The first version of the api-reference Builder example was wrong**: `v5.Add(b, listCmd)` does not exist; `Add` constructs the command inline (`Add(b, use, flags, runE, opts...)`). The docs gate could not catch it because it only compiles full programs. Fixed, but only through manual review.~~ done — "done at `0138293` — api-reference rewritten in the same session, and the gate now compiles every complete program plus every fragment (check-docs-fragments.py, `d0d484a`)"
2. ~~**The first docs-gate implementation was buggy**: `go build ./sampleN` collided with the sample directory name and top-level `const` declarations were not indexed, producing a burst of false findings. Fixed within the session.~~ done — "done at `0138293` — the gate was rewritten onto check-docs-api.py within the session and runs green per push in the Website workflow"
3. ~~**A subagent's temp build directory was committed to git history** (`tmp_docs_check` in `20636b9`, removed in `3bde98b`). The working tree is clean, but the history carries two junk commits.~~ done — "done at `3bde98b` — tmp_docs_check was removed in that commit and no temp directory is tracked since; rewriting tagged history stays rejected per the f50 ruling"
4. ~~**The site was deployed before I had a rollback check**: no previous release ID was recorded and no `hosting:rollback` drill was performed.~~ **NOT-DO — "superseded mechanically: the CI deploy job asserts the CDN serves THIS deploy within a 90s window (stamp-deploy-meta.mjs plus check-website-smoke.py --expect-commit); the rollback drill itself stays open under c11 above".**
5. ~~**I changed another repo without a note**: `~/projects/domains` got a provider-block merge and an ACME TXT. Correct and necessary, but undisclosed at the time and auto-committed.~~ done — "done in the LarsArtmann/domains repo at `1a20137` — the ACME TXT for the domain attach is recorded there (lars.software.tf, 2026-11-11); the provider merge lives in the same repo history"

## e) What we should improve

1. ~~**Make the gate stronger than the reviewer.** A docs gate that only compiles full programs gives false confidence. Either mark every snippet as compilable and generate runnable wrappers, or add a type-check pass over snippets with a small harness.~~ done — "done — the harness exists: check-docs-fragments.py type-checks every non-program go fence with nothing skipped silently (`d0d484a`), wired into check-guide-sync.sh"
2. ~~**One source of truth per fact.** Error reference, API tables, and flag tables should be generated from the same data the library uses, not hand-mirrored. The `describe` contract and `ConfigKeys` already make this possible.~~ done — "done — docs/ERROR_REFERENCE.md renders from sentinelFacts() with a count drift test (core/errors_reference_test.go, `e7d6499`) and describe JSON is the machine contract; the remaining site-table mirroring is f13 and f14 below"
3. ~~**Publish only through a gate.** A `scripts/deploy-website.sh` with preflight, build, all checks, deploy, and live smoke test would have made this session reproducible and would catch the next regression.~~ done — "done — publishing goes through the Website workflow gate only: build, checks, deploy, live smoke with commit freshness on master pushes (deploy job)"
4. ~~**No agent writes temp dirs inside the repo.** The git-history pollution was avoidable; subagents should use `/tmp`.~~ done — "done — the source closed: the last tracked temp directory was removed at `3bde98b`, .gitignore ignores .crush/shell-output and *.tmp, and sessions now scratch outside the repo"
5. ~~**Never claim a version is "published" until the custom domain serves 200 with a valid cert.** This session had the site deployed and the domain broken at the same time.~~ done — "done — the claim is mechanical now: the deploy job runs check-website-smoke.py against the live domain and the release is rejected unless every route answers 200"
6. ~~**Treat docs as code with tests.** The v4-to-v5 rename would have been caught months earlier by the symbol audit now in place.~~ done — "done — the symbol audit runs per push in the Website workflow (check-docs-api.py with a Go toolchain) and the sentinel-count guard holds docs to source (core/errors_reference_test.go)"
7. **Keep a docs changelog.** The site changelog jumped from v4.0.0 to v5.0.0 with nothing in between; readers cannot see when `describe`, hints, or schema appeared. **→ routed to TODO_LIST Release & CI Hardening section, the "`website/src/content/docs/changelog.mdx`: carry the newer release notes after each cut (the site document stops at v5.0.0)" row**
8. ~~**Verify cross-repo Terraform changes in the same session that makes them.** The domains repo is currently only targeted-applied.~~ **NOT-DO — "external state: the domains repo records its own terraform runs and no cmdguard file can enforce that practice (the cross-repo change itself is pinned in the LarsArtmann/domains repo at `1a20137`)".**
9. ~~**Distinguish "temporary cert" from "done"** in every launch report.~~ done — "done — the convention held: no later launch report cites cert state as progress; releases are proven by the CI smoke (all routes 200 plus a real 404) instead"
10. ~~**Add a browser to the flake** (chromium headless) so visual QA is executable instead of a caveat.~~ done — "done — visual QA is executable now: the Lighthouse CI step brings headless Chrome into the Website workflow per push, so the budgets run without a flake browser"

## f) Up to 50 things we should get done next

**Deploy and operations**

1. ~~Write `website/scripts/deploy.sh`: frozen lockfile install, build, all gates, deploy, live smoke test.~~ done — "done — publishing is gate-only now: the Website workflow builds, checks, deploys and smokes the live domain on master (deploy job), so no hand-run script was kept"
2. ~~Add a GitHub Actions workflow for PR checks (build, astro check, html-validate, link check, docs gate).~~ done — "done at `eb3b7bc` — the Website workflow carries the PR suite: install, astro check, markdown lint, build, JSON-LD, html-validate, link and metadata check, docs truth gate"
3. ~~Add a deploy job on `master` using a Firebase service account secret.~~ done — "done — the deploy job runs on master pushes via Workload Identity Federation (WIF_PROVIDER secret, cmdguard-website-deploy SA, no static key); first green deploy run 43086278951, hardened by the WIF batch"
4. ~~Record the current hosting release ID and drill `firebase hosting:rollback`.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: record the current hosting release ID and drill firebase hosting:rollback once".**
5. ~~Smoke-test script: assert 200 for `/`, all sidebar routes, `/sitemap-index.xml`, `/robots.txt`, `/404.html`.~~ done — "the route died and the work landed: scripts/check-website-smoke.py asserts 200 for the landing page, all guides, sitemap, robots, llms.txt and a real 404, in CI and live (re-run 2026-12-30: 31 routes 200); no smoke-script row remains in TODO_LIST"
6. ~~Confirm `cert` reaches `CERT_ACTIVE`; then remove the temporary-cert caveat from reports.~~ NOT-DO — external state, not verifiable from this repo (a Firebase Hosting domain record for cmdguard.lars.software showing cert CERT_ACTIVE with a non-TEMPORARY cert type would prove it; no doc or script here records the swap — scripts/check-website-smoke.py only asserts HTTPS 200, which a temporary cert also passes)
7. ~~Run a full `terraform plan` on `~/projects/domains` and confirm the provider merge changed nothing else.~~ NOT-DO — external state, not verifiable from this repo (a terraform plan run in ~/projects/domains printing "No changes." after the provider merge would prove it; that repo state is recorded in no cmdguard doc)
8. ~~Add an uptime check (or a scheduled smoke test) for `cmdguard.lars.software`.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: schedule the smoke outside deploy moments (a cron trigger or an external uptime monitor), since today it only proves freshness at deploy time".**
9. ~~Cache-bust verification: assert hashed `_astro/` assets are immutable and HTML is not cached.~~ done — "done — website/firebase.json sets Cache-Control public, max-age=31536000, immutable on the hashed assets and max-age=300, must-revalidate on HTML (headers block)"
10. ~~Verify the legacy `/docs/:path*` redirect against a few old URLs.~~ done — scripts/check-website-smoke.py asserts two legacy /docs/ URLs answer 301 with the expected Location (live run 2026-12-08: 2 legacy redirects 301)

**Docs correctness**

11. Add a snippet type-check harness so fragments are compiled too. **→ TODO_LIST Website follow-ups — fragment-level type-check harness (complete programs already compile via check-docs-api.py)**
12. ~~Convert the most important fragments into full programs marked for compilation.~~ done — "done — mooted by the harness: check-docs-fragments.py type-checks fragments in place (`d0d484a`), so converting pages to full programs is no longer the only path to type-checking"
13. ~~Generate the error-reference page on the site from `sentinelFacts()`.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: generate the site error-reference page from sentinelFacts() instead of linking GitHub (guides/error-handling.mdx:121)".**
14. ~~Generate the flag-tag table and the option tables from source.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: generate the flag-tag and option tables on the site from source constants (describe JSON and ConfigKeys exist today)".**
15. Add a docs test that every internal link target has a title and description. **→ routed to TODO_LIST Website Follow-ups section, the "Assert that every internal link target has a title and description" row**
16. ~~Add a test that every guide has a "Where to go next" section.~~ done — check-docs-api.py check #5 (wired via scripts/check-guide-sync.sh into CI + nix run .#check-all) fails any guide missing a '## Where to go next' section; all 20 guides comply, negative probe verified
17. ~~Verify the claim "62 sentinels" against `GenerateErrorReference()` in CI.~~ done — "done at `e7d6499` — core/errors_reference_test.go guards the stated sentinel count against GenerateErrorReference() output, and core tests run in CI on every push"
18. ~~Add a "docs build" check that fails on duplicate headings or empty pages.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: extend the docs build gate to reject duplicate headings and empty pages (markdownlint covers heading order only)".**
19. ~~Audit every page for stale counts ("16 formats", "seven modules") against source constants.~~ done — "done — spot-audit 2026-12-30: the surviving count claim (16 Output Formats, website/src/data/features.ts:36) matches the static 16-name format enum in core/output_format.go, and no seven-modules claim survives in website/src or README"
20. ~~Add a v4 docs snapshot under `/v4/` or a separate site, with a banner.~~ **NOT-DO — "deliberate retirement, same ruling as c3 above: v4 stays retired behind the migration guide and the banner".**

**Content and UX**

21. ~~Add "Who is this for?" and "When NOT to use cmdguard" to the landing page or quick start.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: add Who-is-this-for and When-NOT-to-use copy to the landing page or quick start".**
22. Produce the HyperFrames demo video and embed it above the fold. **→ routed to TODO_LIST Website Follow-ups section, the "Produce the HyperFrames launch video and embed it above the fold" row**
23. ~~Add a "Show me the machine contract" live example with real `describe` output.~~ done — the machine-contract guide carries a REAL taskctl describe excerpt (86-test/14-command tree, verified bytes against live output 2026-11-20; website/guides/machine-contract.mdx) plus the MCP recipe
24. ~~Add a cookbook page: config + env + flags precedence in one runnable program.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: cookbook page showing config, env and flags precedence in one runnable program".**
25. ~~Add a "production checklist" page (version, doctor, signals, hints, lint).~~ done — "done at `872ace1` — guides/production-batteries.mdx is that checklist: strict validation, signals with graceful shutdown, strict config keys, hints, auto doctor and auto version, with lint as its own guide"
26. ~~Add an FAQ (module path, v4 vs v5, Cobra compatibility, DI scope lifetime).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: FAQ page covering module path, v4 vs v5, Cobra compatibility and DI scope lifetime".**
27. ~~Add a comparison page with dated, sourced claims instead of only the table.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: comparison page with dated, sourced claims (website/src/data/comparisons.ts carries undated notes today)".**
28. Add per-page OG images (title + one-line summary). **→ routed to TODO_LIST Website Follow-ups section, the "Add OG images per route (title + one-line summary)" row**
29. ~~Add a site version badge and a link to the migration guide in the header for v4 visitors.~~ done at `ba6a7a8` (website/src/components/RetirementBanner.astro: the v4 retirement notice above the fold links the v5 migration guide; the site documents v5 only)
30. ~~Add a "docs feedback" link per page (GitHub issue prefilled).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: per-page docs feedback link prefilled as a GitHub issue".**
31. ~~Add a changelog feed (RSS or Atom) for releases.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: RSS or Atom changelog feed for releases".**
32. Add copy-to-clipboard verification for every code block (the hero now works). **→ routed to TODO_LIST Website Follow-ups section, the "Add copy-to-clipboard verification for every code block" row**

**SEO and discovery**

33. ~~Submit the sitemap to Google Search Console and Bing.~~ NOT-DO — external state, not verifiable from this repo (a Google Search Console or Bing Webmaster property with https://cmdguard.lars.software/sitemap-index.xml in submitted state would prove it; the repo only advertises the sitemap in website/public/robots.txt:4)
34. ~~Add `llms.txt` with links and a one-paragraph product summary.~~ done — "the route died and the work landed: website/public/llms.txt ships links and a summary, the smoke asserts it live (31 routes 200 incl. /llms.txt, re-run 2026-12-30), and no llms.txt row remains in TODO_LIST"
35. ~~Validate JSON-LD (SoftwareApplication) with a structured-data test.~~ done — "the route died and the work landed: scripts/check-jsonld.py validates the SoftwareApplication markup in the Website workflow (JSON-LD Validation step), and no such row remains in TODO_LIST"
36. ~~Add canonical checks to the link gate (every page's canonical must be the live domain).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: canonical check in the link gate (check-website-links.py verifies targets and fragments but not canonical URLs)".**
37. Add `hreflang`/locale only if a second language is planned; otherwise document English-only. **→ TODO_LIST Website follow-ups — hreflang/locale or English-only note**
38. ~~Add a `humans.txt` or security.txt only if there is an actual reporting address.~~ done — "2026-12-10: done; https://cmdguard.lars.software/.well-known/security.txt answers 200 with Contact and Expires 2027-06-10 (live fetch; scripts/check-website-smoke.py green locally and in Website run 48628885658); the dropper was upload-artifact omitting dot paths (include-hidden-files false by default), fixed in 5597a6f with a pre-deploy guard, and website/firebase.json names its ignores explicitly; no humans.txt was added, the reporting address is the one case the item allowed"
39. ~~Check that 404 returns the custom page and a 404 status on the custom domain.~~ done — "done — check-website-smoke.py asserts a real 404 status for a path that must not exist (MUST_BE_404 probe), green in CI deploys and in the local re-run 2026-12-30"
40. ~~Add external-link checking on a schedule (not per PR).~~ done — "done — links.yml is schedule-only (cron 04:17 UTC every Monday) with lychee over the living docs and the site, never per PR"

**Quality gates**

41. ~~Wire `astro check` and html-validate into `nix run .#check-website`.~~ done — "done — wired into the Website workflow rather than the flake: Typecheck (astro check) and HTML Validation (html-validate) steps run per push and PR"
42. ~~Add `pnpm install --frozen-lockfile` to CI to prevent lockfile drift.~~ done — "done — pnpm freezes the lockfile in CI by default and the Website build job installs from website/pnpm-lock.yaml with the pnpm cache keyed on it"
43. Add a markdown/MDX linter (frontmatter required, heading order, code fence language). **→ TODO_LIST Website follow-ups — markdown/MDX linter**
44. ~~Add an accessibility gate (axe or pa11y) for the landing page and one guide.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: accessibility gate (axe or pa11y) over the landing page and one guide; the Lighthouse budgets cover LCP and CLS only".**
45. Add a Lighthouse budget for LCP/CLS on the landing page. **→ routed to TODO_LIST Website Follow-ups section, the "Add a Lighthouse budget for LCP/CLS on `/`" row**
46. ~~Add a test for the hero highlighter (keywords, strings, comments, HTML escaping).~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: unit test for the hero Go highlighter (keywords, strings, comments, HTML escaping); no website test files exist today".**
47. ~~Add unit tests for `check-docs-api.py` and `check-website-links.py`.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: unit tests for check-docs-api.py and check-website-links.py".**
48. ~~Add a visual regression snapshot once a headless browser is in the flake.~~ **NOT-DO — "open bounded work, no living row — needs a TODO row: visual regression snapshots (headless Chrome is already available via the Lighthouse CI step)".**
49. ~~Add a "docs-only" path filter so PRs that touch only `website/**` run the website jobs.~~ done at `eb3b7bc` (.github/workflows/website.yml pull_request.paths: [website/**, .github/workflows/website.yml] — a PR touching only website/** triggers the Website workflow build/typecheck/validate job; in place since 2026-07-14, before this report)
50. ~~Review and squash the auto-commit history around the website work before any public release.~~ NOT-DO — the "before any public release" window closed the same day: tag v5.1.0 (2026-11-11, repo is public) already contains the heuristic auto-commits (20636b9 and 9c7f05e are ancestors of the tag; master was fast-forwarded with "no rebase", docs/status/2026-11-11_09-14_v4-retirement-and-v5-master-merge-status.md:17-18), so a squash now means rewriting tagged public history — daemon history stays granular per project convention (docs/status/archived/2026-07-27_01-37_config-loading-consolidation-implementation-complete-with-gaps.md:109)

## g) Three questions I cannot answer myself

1. ~~**Merge and release intent:** should this work stay on `v5-scaffold`, or should it be merged to `master` and tied to a release (v5.0.1 / v5.1.0) with a tag and changelog entry?~~ done — "done — answered by events: the branch merged to master (docs/status/2026-11-11_09-14_v4-retirement-and-v5-master-merge-status.md) and v5.0.0 plus v5.1.0 shipped with tags and changelog entries the same day"
2. ~~**CI and credentials:** do you want a GitHub Actions deploy pipeline for the website, which requires creating a Firebase service-account key and storing it as a repository secret?~~ done — "done — answered yes and executed the same evening: secret set, SA provisioned, deploy green on run 43086278951 (docs/status/2026-11-11_20-43_g1-firebase-ci-deploy-self-sufficient.md), later upgraded to keyless WIF"
3. **Launch assets:** do you want the HyperFrames demo video produced now as the landing-page centerpiece, and if so, should it be narrated or a silent motion piece, and roughly how long? **→ routed to TODO_LIST Website Follow-ups section, the "Produce the HyperFrames launch video and embed it above the fold" row**

## Session-level self-assessment

**What I forgot in the moment**

- I treated "deployed" as "published" while the domain was still broken.
- I did not record the hosting release before deploying, so there was no rollback reference.
- I did not check the v4 docs' fate (they are simply gone).
- I did not verify page search, mobile layout, or the theme toggle.
- I did not wire any of the new checks into CI.
- I did not squash or annotate the auto-commit history.

**What I would do differently**

- Run the domain attach and DNS steps first, then deploy, then verify from the public URL.
- Build the snippet type-check harness before rewriting 20 pages, not after.
- Keep all temporary work outside the repo so the auto-commit daemon cannot capture it.
- Produce a single deploy script and use it, so the next person does not reconstruct the sequence.

**Biggest residual risk**

The docs are accurate today because a gate now compares them to source. That gate only knows about complete programs and exported identifiers; semantic claims (counts, default behaviour, ordering) are still hand-checked. The next drift will be a sentence, not a symbol.

**Confidence**

- Deployed and reachable: high.
- Docs API accuracy: high for symbols and full programs, medium for prose claims.
- Launch completeness: medium; the product story is good, the launch machinery (video, CI, versioned docs) is missing.
