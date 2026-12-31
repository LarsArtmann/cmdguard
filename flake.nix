{
  description = "cmdguard — validated Cobra CLI library with type-safe dependency injection";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{ self, flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      imports = [ inputs.treefmt-nix.flakeModule ];

      perSystem =
        { config, pkgs, ... }:
        let
          goPkg = pkgs.go_1_27;
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            programs = {
              nixfmt.enable = true;
              gofmt.enable = true;
              gofumpt.enable = true;
              # goimports shells out to `go` for import resolution. In the
              # sandboxed treefmt check there is no network, so the default
              # GOTOOLCHAIN=auto fails trying to download the toolchain the
              # go 1.27 directive names. Wrap it: GOTOOLCHAIN=local plus
              # go_1_27 on PATH satisfies the directive without any download.
              goimports = {
                enable = true;
                package = pkgs.writeShellApplication {
                  name = "goimports";
                  runtimeInputs = [ goPkg ];
                  text = ''
                    export GOTOOLCHAIN=local
                    export GOCACHE="''${GOCACHE:-$TMPDIR/goimports-cache}"
                    exec ${pkgs.gotools}/bin/goimports "$@"
                  '';
                };
              };
            };
          };

          devShells = {
            default = pkgs.mkShellNoCC {
              packages = [
                goPkg
                pkgs.gopls
                pkgs.golangci-lint
              ];

              GOWORK = "off";
              GOEXPERIMENT = "jsonv2";

              shellHook = ''
                # Go scratch is THE standard /mnt/buildcache/go-tmp (owner
                # directive 2026-11-29 — no private ~/.cache Go trees). A
                # caller's GOTMPDIR wins; hosts without /mnt/buildcache (CI,
                # macOS) keep the per-user ~/.cache/go-tmp.
                export GOTMPDIR="''${GOTMPDIR:-/mnt/buildcache/go-tmp}"
                if ! mkdir -p "$GOTMPDIR" 2>/dev/null; then
                  export GOTMPDIR="$HOME/.cache/go-tmp"
                  mkdir -p "$GOTMPDIR"
                fi
                echo "cmdguard dev shell — Go $(go version | awk '{print $3}')"

                # Keep the Crush skill fan-out pointing at this working checkout
                # ($PWD, never a store path — 2026-09 stale-skill incident).
                if [ -d "''${HOME:-}/.config/crush/skills" ] && [ -d "$PWD/.agents/skills/cmdguard" ]; then
                  ln -sfn "$PWD/.agents/skills/cmdguard" "$HOME/.config/crush/skills/cmdguard"
                fi
              '';
            };

            ci = pkgs.mkShellNoCC {
              packages = [
                goPkg
                pkgs.golangci-lint
              ];

              GOWORK = "off";
              GOEXPERIMENT = "jsonv2";

              shellHook = ''
                # Same Go-scratch rule as the default shell: standard
                # /mnt/buildcache/go-tmp, per-user fallback elsewhere.
                export GOTMPDIR="''${GOTMPDIR:-/mnt/buildcache/go-tmp}"
                if ! mkdir -p "$GOTMPDIR" 2>/dev/null; then
                  export GOTMPDIR="$HOME/.cache/go-tmp"
                  mkdir -p "$GOTMPDIR"
                fi
              '';
            };
          };

          checks.format = config.treefmt.build.check self;

          apps = {
            check-all = {
              type = "app";
              meta.description = "Run all quality gates: build, test (race), lint, vet, format check, go mod tidy + verify across all 9 modules";
              program = toString (
                pkgs.writeShellScript "check-all" ''
                  set -euo pipefail
                  export GOEXPERIMENT=jsonv2

                  echo "=== Build ==="
                  ${goPkg}/bin/go build ./...
                  for mod in core glamour prompts spinner telemetry flightrecorder lint schema; do
                    (cd "$mod" && ${goPkg}/bin/go build ./...)
                  done

                  echo "=== Test (race) ==="
                  ${goPkg}/bin/go test ./... -count=1 -timeout 120s -race
                  for mod in core glamour prompts spinner telemetry flightrecorder lint schema; do
                    (cd "$mod" && ${goPkg}/bin/go test ./... -count=1 -timeout 120s -race)
                  done

                  echo "=== Lint ==="
                  ${pkgs.golangci-lint}/bin/golangci-lint run ./...
                  for mod in core glamour prompts spinner telemetry flightrecorder lint schema; do
                    (cd "$mod" && ${pkgs.golangci-lint}/bin/golangci-lint run ./...)
                  done

                  echo "=== Vet ==="
                  ${goPkg}/bin/go vet ./...
                  for mod in core glamour prompts spinner telemetry flightrecorder lint schema; do
                    (cd "$mod" && ${goPkg}/bin/go vet ./...)
                  done

                  echo "=== samber-linter (health-washing ratchet) ==="
                  # Advisory when the binary is absent (not a flake input yet);
                  # with the committed baseline it fails only on regressions.
                  # The DI registrations live in the core module since the split
                  # (ADR-002); the wrapper package registers none, and the tool
                  # reads 0 of 0 registered services as a drop below the baseline.
                  if command -v samber-linter >/dev/null 2>&1; then
                    (cd core && samber-linter ./... --baseline ../.samber-linter-baseline.json --no-color)
                  else
                    echo "  skipped: samber-linter not on PATH"
                  fi

                  echo "=== Format check ==="
                  nix --extra-experimental-features 'nix-command flakes' flake check

                  echo "=== go mod tidy check ==="
                  # Workspace-aware tidy: with GOWORK=off, tidy rewrites the
                  # replaced sibling requires in go.mod to unfetchable
                  # pseudo-versions (v0.0.0-00010101-...), which would poison
                  # published tags. The workspace keeps the real version pins.
                  for dir in . core glamour prompts spinner telemetry flightrecorder lint schema; do
                    if [ -f "$dir/go.mod" ]; then
                      (cd "$dir" && ${goPkg}/bin/go mod tidy)
                      if ! (cd "$dir" && git diff --exit-code go.mod go.sum >/dev/null 2>&1); then
                        (cd "$dir" && git restore go.mod go.sum 2>/dev/null || true)
                        echo "FAIL: $dir/go.mod or go.sum not tidy. Run: (cd $dir && go mod tidy)"
                        exit 1
                      fi
                      echo "  OK: $dir/go.mod tidy"
                    fi
                  done

                  echo "=== go mod verify ==="
                  for dir in . core glamour prompts spinner telemetry flightrecorder lint schema; do
                    if [ -f "$dir/go.mod" ]; then
                      (cd "$dir" && ${goPkg}/bin/go mod verify >/dev/null)
                      echo "  OK: $dir/go.mod verified"
                    fi
                  done

                  echo "=== docs vs website guide sync ==="
                  PATH="${goPkg}/bin:${pkgs.python3}/bin:$PATH" \
                    GOEXPERIMENT=jsonv2 bash scripts/check-guide-sync.sh

                  echo "=== AGENTS.md dependency tables vs go.mod ==="
                  bash scripts/check-dep-tables.sh

                  echo ""
                  echo "All checks passed!"
                ''
              );
            };
          };
        };
    };
}
