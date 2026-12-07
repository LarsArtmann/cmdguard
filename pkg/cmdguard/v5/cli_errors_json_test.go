package v5

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

type jsonErrConfig struct {
	Verbose bool `default:"false" flag:"verbose" help:"Enable verbose output" short:"v"`
}

func TestClassifyError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		wantType string
	}{
		{"flag parse", fmt.Errorf("%w: bad flag", ErrFlagParseFailed), "flag"},
		{"required flag", fmt.Errorf("%w: --name", ErrRequiredFlag), "flag"},
		{"config validation", fmt.Errorf("%w: missing field", ErrConfigValidation), "config"},
		{"config file load", fmt.Errorf("%w: file not found", ErrConfigFileLoad), "config"},
		{"invalid command", fmt.Errorf("%w: bad cmd", ErrInvalidCommand), "command"},
		{"service not found", fmt.Errorf("%w: missing svc", ErrServiceNotFound), "service"},
		{"value out of range", fmt.Errorf("%w: 999 into int8", ErrValueOutOfRange), "flag"},
		{"unsupported format", fmt.Errorf("%w: xml", ErrUnsupportedFormat), "output"},
		{"unknown error", errors.New("something unexpected"), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := classifyError(tt.err)
			if got != tt.wantType {
				t.Errorf("classifyError(%v) = %q, want %q", tt.err, got, tt.wantType)
			}
		})
	}
}

func TestWriteJSONError(t *testing.T) {
	t.Parallel()

	t.Run("produces valid JSON envelope", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		err := writeJSONError(
			&buf,
			fmt.Errorf("%w: --name is required", ErrRequiredFlag),
			ExitCode(fmt.Errorf("%w: --name is required", ErrRequiredFlag)),
		)
		testutil.AssertNoError(t, err)

		var envelope jsonErrorEnvelope
		decodeErr := json.Unmarshal(buf.Bytes(), &envelope)
		testutil.AssertNoError(t, decodeErr)

		if envelope.Error.Type != "flag" {
			t.Errorf("Error.Type = %q, want %q", envelope.Error.Type, "flag")
		}

		if envelope.Error.Code != 1 {
			t.Errorf("Error.Code = %d, want %d", envelope.Error.Code, 1)
		}

		if !strings.Contains(envelope.Error.Message, "--name is required") {
			t.Errorf("Error.Message = %q, want to contain '--name is required'", envelope.Error.Message)
		}
	})

	t.Run("includes exit code from ExitCoder", func(t *testing.T) {
		t.Parallel()

		exitErr, exitErrErr := NewExitError(42, fmt.Errorf("%w: bad", ErrInvalidCommand))
		testutil.AssertNoError(t, exitErrErr)

		var buf bytes.Buffer
		writeErr := writeJSONError(&buf, exitErr, ExitCode(exitErr))
		testutil.AssertNoError(t, writeErr)

		var envelope jsonErrorEnvelope
		decodeErr := json.Unmarshal(buf.Bytes(), &envelope)
		testutil.AssertNoError(t, decodeErr)

		if envelope.Error.Code != 42 {
			t.Errorf("Error.Code = %d, want %d", envelope.Error.Code, 42)
		}

		if envelope.Error.Type != "command" {
			t.Errorf("Error.Type = %q, want %q", envelope.Error.Type, "command")
		}
	})
}

func TestExtractExitCode(t *testing.T) {
	t.Parallel()

	t.Run("returns 1 for plain errors", func(t *testing.T) {
		t.Parallel()

		code := extractExitCode(errors.New("plain"))
		if code != 1 {
			t.Errorf("extractExitCode(plain error) = %d, want 1", code)
		}
	})

	t.Run("returns code from ExitCoder", func(t *testing.T) {
		t.Parallel()

		exitErr, err := NewExitError(99, errors.New("bad"))
		testutil.AssertNoError(t, err)

		code := extractExitCode(exitErr)
		if code != 99 {
			t.Errorf("extractExitCode(ExitError) = %d, want 99", code)
		}
	})

	t.Run("returns code from wrapped ExitCoder", func(t *testing.T) {
		t.Parallel()

		exitErr, err := NewExitError(7, errors.New("wrapped"))
		testutil.AssertNoError(t, err)

		wrapped := fmt.Errorf("outer: %w", exitErr)
		code := extractExitCode(wrapped)
		if code != 7 {
			t.Errorf("extractExitCode(wrapped ExitError) = %d, want 7", code)
		}
	})

	t.Run("zero code from ExitCoder means no override, falls back to 1", func(t *testing.T) {
		t.Parallel()

		// Mirrors go-error-family's contract: an Error without an explicit
		// WithExitCode override reports 0 from ExitCode() while still being a
		// real failure. extractExitCode must not map that to a successful exit.
		stub := zeroExitError{errors.New("family failure")}

		if code := extractExitCode(stub); code != 1 {
			t.Errorf("extractExitCode(zero ExitCoder) = %d, want 1", code)
		}

		wrapped := fmt.Errorf("outer: %w", stub)
		if code := extractExitCode(wrapped); code != 1 {
			t.Errorf("extractExitCode(wrapped zero ExitCoder) = %d, want 1", code)
		}
	})
}

// zeroExitError is an ExitCoder whose ExitCode is always 0, modeling
// third-party error types (e.g. go-error-family) that use 0 as their
// "no explicit override" sentinel.
type zeroExitError struct{ err error }

func (e zeroExitError) Error() string { return e.err.Error() }

func (e zeroExitError) Unwrap() error { return e.err }

func (e zeroExitError) ExitCode() int { return 0 }

// rawExitError is a foreign ExitCoder (no cmdguard constructor, so no range
// validation) that reports an arbitrary code.
type rawExitError struct {
	err  error
	code int
}

func (e rawExitError) Error() string { return e.err.Error() }

func (e rawExitError) Unwrap() error { return e.err }

func (e rawExitError) ExitCode() int { return e.code }

func TestExtractExitCodeForeignRange(t *testing.T) {
	t.Parallel()

	// os.Exit masks to the low 8 bits, so an unclamped foreign code can turn
	// a failure into a different code or even into success: exit 256 is exit
	// 0 (CI reads green), exit 300 is exit 44, exit -1 is exit 255.
	tests := []struct {
		name string
		code int
		want int
	}{
		{"256 would exit 0", 256, 1},
		{"300 would exit 44", 300, 1},
		{"negative would exit 255", -1, 1},
		{"zero is no override", 0, 1},
		{"one is a usable failure", 1, 1},
		{"255 is the ceiling", 255, 255},
		{"128+n signal convention stays", 130, 130},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := fmt.Errorf("outer: %w", rawExitError{errors.New("foreign failure"), tt.code})
			if got := extractExitCode(err); got != tt.want {
				t.Errorf("extractExitCode(foreign ExitCoder %d) = %d, want %d", tt.code, got, tt.want)
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	t.Parallel()

	t.Run("nil error returns 0 (success)", func(t *testing.T) {
		t.Parallel()

		if code := ExitCode(nil); code != 0 {
			t.Errorf("ExitCode(nil) = %d, want 0", code)
		}
	})

	t.Run("plain error returns generic failure code 1", func(t *testing.T) {
		t.Parallel()

		if code := ExitCode(errors.New("boom")); code != 1 {
			t.Errorf("ExitCode(plain) = %d, want 1", code)
		}
	})

	t.Run("ExitCoder error returns its code", func(t *testing.T) {
		t.Parallel()

		exitErr, err := NewExitError(42, errors.New("bad"))
		testutil.AssertNoError(t, err)

		if code := ExitCode(exitErr); code != 42 {
			t.Errorf("ExitCode(ExitError) = %d, want 42", code)
		}
	})

	t.Run("zero ExitCoder code is not success, falls back to 1", func(t *testing.T) {
		t.Parallel()

		if code := ExitCode(zeroExitError{errors.New("family failure")}); code != 1 {
			t.Errorf("ExitCode(zero ExitCoder) = %d, want 1", code)
		}
	})
}

//nolint:paralleltest // os.Stderr manipulation
func TestJSONErrorIntegration(t *testing.T) {
	tests := []struct {
		name           string
		cliOpts        []CLIOption
		handlerErr     error
		assertEnvelope func(t *testing.T, stderrOutput string, execErr error)
	}{
		{
			name:       "no JSON output when output format not set",
			cliOpts:    nil,
			handlerErr: errors.New("plain error"),
			assertEnvelope: func(t *testing.T, stderrOutput string, execErr error) {
				t.Helper()
				if execErr == nil {
					t.Fatal("expected error from failing command")
				}
				var envelope jsonErrorEnvelope
				if decodeErr := json.Unmarshal([]byte(stderrOutput), &envelope); decodeErr == nil {
					t.Error("expected no JSON envelope when output format is not set, but got valid JSON")
				}
			},
		},
		{
			name:       "silences cobra errors when JSON output is active",
			cliOpts:    []CLIOption{WithOutputFormat(output.FormatJSON)},
			handlerErr: errors.New("plain error"),
			assertEnvelope: func(t *testing.T, stderrOutput string, execErr error) {
				t.Helper()
				if execErr == nil {
					t.Fatal("expected error from failing command")
				}
				var envelope jsonErrorEnvelope
				decodeErr := json.Unmarshal([]byte(stderrOutput), &envelope)
				testutil.AssertNoError(t, decodeErr)
				testutil.AssertBoolTrue(t, envelope.Error.Code == 1, "exit code should be 1")
			},
		},
		{
			name:       "YAML output also triggers structured errors",
			cliOpts:    []CLIOption{WithOutputFormat(output.FormatYAML)},
			handlerErr: fmt.Errorf("%w: missing", ErrConfigValidation),
			assertEnvelope: func(t *testing.T, stderrOutput string, execErr error) {
				t.Helper()
				if execErr == nil {
					t.Fatal("expected error from failing command")
				}
				var envelope jsonErrorEnvelope
				decodeErr := json.Unmarshal([]byte(stderrOutput), &envelope)
				testutil.AssertNoError(t, decodeErr)
				if envelope.Error.Type != "config" {
					t.Errorf("Error.Type = %q, want %q", envelope.Error.Type, "config")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cli, cliErr := NewCLI("test", "test", jsonErrConfig{}, tt.cliOpts...)
			testutil.AssertNoError(t, cliErr)

			cmd, cmdErr := NewCommand(
				"fail",
				NoFlags{},
				func(_ context.Context, _ *jsonErrConfig, _ NoFlags) error {
					return tt.handlerErr
				},
				WithShort("fails"),
			)
			testutil.AssertNoError(t, cmdErr)
			testutil.AssertNoError(t, AddCommand(cli, cmd))

			oldStderr := os.Stderr
			r, w, pipeErr := os.Pipe()
			if pipeErr != nil {
				t.Fatalf("pipe: %v", pipeErr)
			}

			os.Stderr = w

			execErr := cli.ExecuteWithArgs(context.Background(), []string{"fail"})

			w.Close()
			os.Stderr = oldStderr

			var buf bytes.Buffer
			_, _ = buf.ReadFrom(r)

			tt.assertEnvelope(t, buf.String(), execErr)
		})
	}
}
