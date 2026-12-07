# Exit Codes

cmdguard maps a failed run to a process exit code in exactly one place. This
document is the contract: the precedence ladder, the default policy, the
signal and timeout numbers, and the rules for foreign `ExitCoder` types.

**The default is `1` for every failure.** Nothing here changes a code unless a
consumer installs an `ExitCodePolicy`, so existing `$?` handling keeps working.

## 1. The precedence ladder

`ExitCode(err)` (and the process itself) walks these rungs first-match-wins:

| # | Rung                                                                                     | Result                  | Worked example                                     |
| - | ---------------------------------------------------------------------------------------- | ----------------------- | -------------------------------------------------- |
| 1 | `err == nil`                                                                             | `0`                     | a successful `Execute`                             |
| 2 | `err` (or its chain) implements `ExitCoder` with a code in `1..255`                      | that code               | `v5.NewExitError(42, err)` exits `42`              |
| 3 | timeout policy set **and** the chain is `context.DeadlineExceeded` / `ErrCommandTimeout` | policy `OnTimeout`      | `WithExitCodePolicy{OnTimeout: 124}` exits `124`   |
| 4 | signal policy set **and** the run was cancelled by a mapped signal                       | policy `OnCancel[sig]`  | SIGINT → `130`, SIGTERM → `143`                    |
| 5 | class policy set **and** the error's envelope class is mapped                            | policy `ByClass[class]` | `{"flag": 2}` makes a required-flag error exit `2` |
| 6 | anything else                                                                            | `1`                     | any plain `errors.New`                             |

Rung 2 outranks the policy: a handler's own `ExitCoder` is the most specific
statement about what happened. Rungs 3–5 only exist when a policy supplies a
code; with the zero policy they are inert and every row falls to rung 6.

The JSON error envelope carries the same number in `code`, computed from the
same fold, so the envelope and the process status cannot disagree.

### Why a 0 or out-of-range `ExitCoder` code is ignored

`os.Exit` takes an `int`, but the OS keeps only the low 8 bits of the status.
Passing a foreign code through verbatim is therefore a silent rewrite:

```bash
bash -c 'exit 256'; echo $?   # 0   <- a FAILURE reported as success
bash -c 'exit 300'; echo $?   # 44
bash -c 'exit -1';  echo $?   # 255
```

`NewExitError` rejects codes outside `0..255`, but a third-party `ExitCoder`
never calls it. cmdguard therefore accepts only `1..255` from any `ExitCoder`
and falls back to `1` otherwise. `0` means "no override", because error
libraries (for example go-error-family) use it as their "not set" sentinel
while still representing a failure.

## 2. The default policy, and opting in

`ExitCodePolicy`'s zero value is the default:

```go
v5.ExitCodePolicy{
	OnTimeout: 0,   // keep timeouts at 1
	ByClass:   nil, // keep every class at 1
	OnCancel:  nil, // keep cancellation at 1
}
```

Install a policy with `WithExitCodePolicy`:

```go
cli, err := v5.NewCLI("myapp", "My app", cfg,
	v5.WithExitCodePolicy(v5.ExitCodePolicy{
		OnTimeout: 124,
		OnCancel: map[os.Signal]int{
			syscall.SIGINT:  130,
			syscall.SIGTERM: 143,
		},
		ByClass: map[string]int{
			"flag":   2,
			"config": 78,
		},
	}),
)
```

Rules that keep a policy honest:

- Every code must be in `1..255`; anything else is ignored and the rung falls
  through. The clamp is the same one that guards foreign `ExitCoder` types.
- `ByClass` keys are the envelope classes listed in
  [ERROR_REFERENCE.md](ERROR_REFERENCE.md): `flag`, `config`, `command`,
  `service`, `output`, `audit`, `exit_code`, `doctor`. `unknown` is a class
  like any other.
- Two classes sharing a code is legal but ambiguous; if you switch on a code,
  keep the map injective.

## 3. Signal and timeout numbers

The conventional POSIX numbers, available only when a policy maps them:

| Cause                                  | Code  | Why                             |
| -------------------------------------- | ----- | ------------------------------- |
| SIGINT (Ctrl-C)                        | `130` | `128 + 2`, the shell convention |
| SIGTERM                                | `143` | `128 + 15`                      |
| deadline expired / `ErrCommandTimeout` | `124` | the `timeout(1)` convention     |

The default stays `1` for all three because changing them silently would break
every script that already treats `1` as "the command failed". A `130` from
cmdguard is a _controlled_ exit, not a death by signal: the process installs
its own handler, cancels the execution context, runs DI graceful shutdown, and
then calls `os.Exit(130)`. A shell reports a real signal death as `128+n` too,
so only a process-level test asserting `ExitCode() == 130` **and**
`Signaled() == false` proves the difference.

## 4. Testing exit codes

Library code and tests should call the seam, never `os.Exit`:

```go
code := 0
_ = cli.ExecuteWithArgsToExit(ctx, []string{"deploy"}, func(c int) { code = c })
```

- `ExecuteWithArgsToExit` / `ExecuteToExit` take the exit hook and call it at
  most once, only on failure. `ExecuteAndExit` is a one-line delegate with
  `os.Exit`.
- `pkg/testutil` ships `AssertExitMatrix` (in-process matrix over the seam),
  `AssertExitMatrixGolden` (committed golden, `-update-golden` to rewrite),
  `AssertNonZeroExit` (handler-level), and `AssertFailureModesExitNonZero` plus
  `RunBinary` (process-level).
- `pkg/testutil` cannot import `pkg/cmdguard/v5` (v5's tests are in package
  `v5`; the import would close a cycle), so the harness takes the runner and
  the mapper — pass `v5.ExitCode` — as parameters.

A matrix assertion compares the hook's code with `ExitCode(err)`, so a
divergence between the process and the library fails the test instead of
rotting into two independently wrong literals. A harness self-test feeds a
deliberately wrong expectation and requires it to fail.
