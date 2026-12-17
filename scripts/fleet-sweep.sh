#!/usr/bin/env bash
# fleet-sweep.sh — go vet + golangci-lint across the cmdguard consumer fleet.
# Read-only sweep; prints a per-repo verdict table for the findings doc.
#
# FLEET_ROOT   directory holding one checkout per repository (default ~/projects)
# FLEET_REPOS  space-separated repository names (default: the list below)
# --list       print the repository names and exit, for a caller that clones them first
set -uo pipefail
export GOEXPERIMENT=jsonv2

FLEET_ROOT="${FLEET_ROOT:-$HOME/projects}"
FLEET_REPOS="${FLEET_REPOS:-AutoCart InboxClean Standup-Killer Zlota44 code-duplicate-analyzer crm docs-organizer erraudit file-and-image-renamer go-auto-upgrade go-credentials-store go-version-auto-configure go-wizard-sdk google-domain-detector io-surface lean-business-plan media-atlas mr-sync nsfw-classifier pim-sync projects-management-automation samber-linter securitymd terraform-diagrams-aggregator timesheets yt-history-intel}"

read -r -a fleet_repos <<<"$FLEET_REPOS"

if [ "${1:-}" = "--list" ]; then
	printf '%s\n' "${fleet_repos[@]}"
	exit 0
fi

for repo in "${fleet_repos[@]}"; do
	d=$FLEET_ROOT/$repo
	[ -d "$d" ] || {
		echo "MISSING $repo"
		continue
	}
	cd "$d" || continue
	vet=OK
	lint=0
	go vet ./... >/dev/null 2>&1 || vet=FAIL
	if command -v golangci-lint >/dev/null; then
		lint=$(golangci-lint run ./... --no-color 2>/dev/null | grep -cE "^[a-z].*\.go:[0-9]+" || true)
	fi
	echo "$repo vet=$vet lint_issues=$lint"
done
