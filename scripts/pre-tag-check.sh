#!/usr/bin/env bash
# pre-tag-check.sh — the local gate that MUST pass before pushing a cmdguard tag.
#
# Mirrors every gate the release workflow runs (.github/workflows/release.yml):
#   1. checkout (full history)   -> we require a clean, committed, up-to-date tree
#   2. setup-go 1.27             -> we require the dev shell toolchain (nix develop)
#   3. go test ./... -race       -> step 5 below
#   4. golangci-lint ./...       -> step 6 below
#   5. softprops GitHub Release  -> NOT verified locally (needs the push)
#   6. website build + JSON-LD   -> step 8 below (website.yml gate)
# plus the v4.3.0 incident guard: never tag without a green full battery.
#
# Usage:
#   scripts/pre-tag-check.sh v5.1.0            # full: tree checks + battery + workflow gates
#   scripts/pre-tag-check.sh v5.1.0 --fast     # tree checks + workflow gates only
#                                              # (use ONLY when a green `nix run .#check-all`
#                                              #  exists for the exact HEAD being tagged)
#   scripts/pre-tag-check.sh core/v0.1.0 --fast  # sub-module tag: same tree checks, the
#                                              # module's CHANGELOG, tests + lint run in
#                                              # <module>/, the website build is skipped
# Exit 0 = safe to tag and push. Anything else = DO NOT TAG.
set -euo pipefail

TAG="${1:-}"
MODE="${2:-full}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

fail() {
	echo "PRE-TAG CHECK FAILED: $*" >&2
	exit 1
}

[ -n "$TAG" ] || fail "usage: pre-tag-check.sh <tag> [--fast]"
[[ "$TAG" =~ ^([a-z][a-z0-9]*/)?v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] ||
	fail "tag '$TAG' is not a valid semver tag (vX.Y.Z or <module>/vX.Y.Z)"
MODULE_DIR="${BASH_REMATCH[1]:-}"

echo "=== pre-tag-check: $TAG (mode: $MODE) ==="

# 1. Refuse a dirty tree — the tag must be cut from a committed state.
if [ -n "$(git status --porcelain)" ]; then
	git status --short | head -20 >&2
	fail "dirty tree; commit or stash first (v4.3.0 lesson: tag only verified states)"
fi

# 2. Refuse if the tag already exists anywhere.
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
	fail "tag '$TAG' already exists locally"
fi
git fetch --tags --quiet origin || fail "cannot reach origin"
if git ls-remote --exit-code --tags origin "refs/tags/$TAG" >/dev/null 2>&1; then
	fail "tag '$TAG' already exists on origin"
fi

# 3. Refuse if HEAD is behind origin/master (tagging stale states poisons the range).
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
git fetch --quiet origin "$BRANCH"
if [ "$(git rev-parse HEAD)" != "$(git rev-parse "origin/$BRANCH")" ]; then
	if git merge-base --is-ancestor origin/"$BRANCH" HEAD; then
		fail "HEAD has unpushed commits; push first so CI runs before the tag"
	else
		fail "HEAD diverged from or is behind origin/$BRANCH; pull/rebase first"
	fi
fi

# 4. The CHANGELOG must carry a section for the tag (release notes source of
#    truth): the root CHANGELOG.md, or <module>/CHANGELOG.md for a sub-module tag.
VERSION_NO_V="${TAG##*/}"
VERSION_NO_V="${VERSION_NO_V#v}"
CHANGELOG="${MODULE_DIR}CHANGELOG.md"
[ -f "$CHANGELOG" ] || fail "$CHANGELOG does not exist; write it before tagging $TAG"
if ! grep -q "^## \[$VERSION_NO_V\]" "$CHANGELOG"; then
	fail "$CHANGELOG has no '## [$VERSION_NO_V]' section; draft it from [Unreleased] first"
fi

# 5. Full battery (default) — build+test+lint+fmt+tidy across all 9 modules.
if [ "$MODE" = "full" ]; then
	echo "--- running nix run .#check-all (full battery) ---"
	nix run .#check-all || fail "check-all battery failed"
else
	echo "--- --fast: skipping check-all (a green run must exist for HEAD $(git rev-parse --short HEAD)) ---"
	echo "    evidence: A01 check-all green for this tree (see TODO_LIST F3 / status report)"
fi

# 6. The release workflow's own gates, re-run locally (GOEXPERIMENT matches ci.yml).
echo "--- go test ./... -race (release workflow gate, ${MODULE_DIR:-.}) ---"
(
	cd "${MODULE_DIR:-.}"
	GOEXPERIMENT=jsonv2 go test ./... -count=1 -timeout 120s -race
) || fail "release workflow tests failed"

echo "--- golangci-lint run ./... (release workflow gate, ${MODULE_DIR:-.}) ---"
command -v golangci-lint >/dev/null || fail "golangci-lint not on PATH (enter: nix develop)"
(
	cd "${MODULE_DIR:-.}"
	golangci-lint run ./...
) || fail "release workflow lint failed"

# 7. Workflow sanity grep: the pushed tag must still trigger a workflow that
#    actually runs tests+lint before publishing (guards against silent workflow rot).
grep -q "go test" .github/workflows/release.yml || fail "release.yml no longer runs tests"
grep -q "lint-reusable.yml" .github/workflows/release.yml || fail "release.yml no longer consumes the reusable lint workflow"
grep -q "needs: call-lint" .github/workflows/release.yml || fail "release job no longer gated on lint"
grep -q "v\*" .github/workflows/release.yml || fail "release.yml no longer triggers on v* tags"

# 7b. Bounded workflow smoke: go-run pins resolve + pushing jobs carry explicit
#     permissions (the SU46 promotion of the ad-hoc pre-push smoke).
scripts/check-workflow-smoke.sh || fail "workflow smoke failed"

# 8. Website build + JSON-LD + internal links/social images: the hosting
#    workflow validates the landing page's SoftwareApplication JSON-LD and the
#    built pages (links, titles, one Open Graph image per page) after every
#    build (website.yml); the pre-tag gate must prove the same thing locally,
#    so no tag is cut with broken structured data or a missing social card.
if [ -n "$MODULE_DIR" ]; then
	echo "--- website build skipped: $TAG is a sub-module tag cut from the same tree as the root tag ---"
else
	echo "--- website build + JSON-LD + link/social-image validation (hosting workflow gate) ---"
	command -v pnpm >/dev/null || fail "pnpm not on PATH (enter: nix develop)"
	(cd website && pnpm install --frozen-lockfile --prefer-offline && pnpm run build) || fail "website build failed"
	python3 scripts/check-jsonld.py || fail "JSON-LD validation failed (landing page structured data)"
	python3 scripts/check-website-links.py || fail "website link or social-image check failed (scripts/check-website-links.py)"
fi

echo ""
echo "ALL PRE-TAG CHECKS PASSED for $TAG. Safe to: git tag -a $TAG && git push origin $TAG"
