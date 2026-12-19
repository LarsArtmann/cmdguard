// Tests for the `--output` flag across taskctl's table-rendering commands:
// JSON stdout on request, table on the default run, the JSON error envelope
// on stderr, and the describe contract's sorted format list. These tests run
// against the production wiring (buildApp) because only it registers the
// `--output` flag via WithOutputFormat; the bare test CLI has no such flag.
package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

// captureStdout runs fn with os.Stdout redirected to a pipe and returns
// everything written. Swapping the os.Stdout variable is where both the
// handlers (fmt.Println) and go-output's renderer (nil Writer falls back to
// os.Stdout at render time) resolve their destination, so the captured bytes
// are exactly what the command printed.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	return captureStream(t, &os.Stdout, fn)
}

// captureStderr is captureStdout for os.Stderr (used for the error envelope,
// which cmdguard writes to stderr in machine-readable formats).
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()

	return captureStream(t, &os.Stderr, fn)
}

// captureStream redirects one process std stream to a pipe for the duration
// of fn and returns everything written to it.
func captureStream(t *testing.T, stream **os.File, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}

	saved := *stream
	*stream = w

	read := make(chan string, 1)
	go func() {
		data, readErr := io.ReadAll(r)
		if readErr != nil {
			data = nil
		}
		read <- string(data)
	}()

	fn()

	if closeErr := w.Close(); closeErr != nil {
		t.Fatalf("closing capture pipe: %v", closeErr)
	}
	*stream = saved

	// Wait for the reader to drain the pipe and see EOF (closing the read
	// end early would cut it off mid-read and lose large payloads).
	out := <-read
	_ = r.Close()

	return out
}

// jsonPayload extracts the outermost JSON object from captured stderr, which
// may carry non-JSON lines (store init, timing middleware) around it.
func jsonPayload(s string) (string, bool) {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return "", false
	}

	return s[start : end+1], true
}

// TestTableCommands_OutputFlagJSON proves (a): every table-rendering command
// prints valid JSON on stdout when asked via --output json.
//
//nolint:paralleltest // captures os.Stdout; drives the production CLI composition
func TestTableCommands_OutputFlagJSON(t *testing.T) {
	commands := []struct {
		name string
		args []string
	}{
		{"stats", []string{"stats", "--output", "json"}},
		{"db status", []string{"db", "status", "--output", "json"}},
		{"config show", []string{"config", "show", "--output", "json"}},
		{"config edit", []string{"config", "edit", "--output", "json"}},
	}

	for _, tc := range commands {
		t.Run(tc.name, func(t *testing.T) {
			cli := newEmptyTestCLI(t)

			stdout := captureStdout(t, func() {
				if err := cli.ExecuteWithArgs(context.Background(), tc.args); err != nil {
					t.Errorf("execute %v: %v", tc.args, err)
				}
			})

			var payload any
			if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
				t.Fatalf("%v: stdout is not valid JSON (%v):\n%s", tc.args, err, stdout)
			}

			if payload == nil {
				t.Fatalf("%v: empty JSON payload:\n%s", tc.args, stdout)
			}
		})
	}
}

// TestTableCommands_DefaultRunStillTable proves (b): without --output the
// same command keeps its human-readable table.
//
//nolint:paralleltest // captures os.Stdout; drives the production CLI composition
func TestTableCommands_DefaultRunStillTable(t *testing.T) {
	cli := newEmptyTestCLI(t)

	stdout := captureStdout(t, func() {
		if err := cli.ExecuteWithArgs(context.Background(), []string{"stats"}); err != nil {
			t.Errorf("stats: %v", err)
		}
	})

	if stdout == "" {
		t.Fatal("stats printed nothing to stdout")
	}

	var payload any
	if err := json.Unmarshal([]byte(stdout), &payload); err == nil {
		t.Fatalf("default stats run must print a table, got JSON:\n%s", stdout)
	}

	if !strings.Contains(stdout, "Metric") {
		t.Errorf("default stats run missing table header, got:\n%s", stdout)
	}
}

// TestErrorEnvelope_CarriesErrorCode proves (c): a failing command run with
// --output json prints the JSON error envelope to stderr with a machine
// error_code, exactly as docs/guides/machine-contract.mdx walks it for
// `taskctl add` without the required --title flag.
//
//nolint:paralleltest // captures os.Stderr; drives the production CLI composition
func TestErrorEnvelope_CarriesErrorCode(t *testing.T) {
	cli := newEmptyTestCLI(t)

	stderr := captureStderr(t, func() {
		_ = cli.ExecuteWithArgs(context.Background(), []string{"add", "--output", "json"})
	})

	raw, ok := jsonPayload(stderr)
	if !ok {
		t.Fatalf("no JSON envelope on stderr, got:\n%s", stderr)
	}

	var envelope struct {
		Error struct {
			Type      string `json:"type"`
			Message   string `json:"message"`
			ErrorCode string `json:"error_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		t.Fatalf("stderr does not carry a JSON error envelope (%v):\n%s", err, stderr)
	}

	if envelope.Error.ErrorCode == "" {
		t.Errorf("envelope without error_code member:\n%s", stderr)
	}

	if envelope.Error.ErrorCode != "required_flag" {
		t.Errorf("error_code = %q, want %q; stderr:\n%s", envelope.Error.ErrorCode, "required_flag", stderr)
	}
}

// TestDescribe_ListsOutputFlagSorted proves (d): the live describe contract
// still lists the `output` flag with the sorted format list (the same bytes
// the describe golden pins).
//
//nolint:paralleltest // captures os.Stdout; drives the production CLI composition
func TestDescribe_ListsOutputFlagSorted(t *testing.T) {
	cli := newEmptyTestCLI(t)

	stdout := captureStdout(t, func() {
		if err := cli.ExecuteWithArgs(context.Background(), []string{"describe"}); err != nil {
			t.Errorf("describe: %v", err)
		}
	})

	var contract struct {
		Commands []struct {
			Name  string `json:"name"`
			Flags []struct {
				Name  string `json:"name"`
				Usage string `json:"usage"`
			} `json:"flags"`
		} `json:"commands"`
	}
	if err := json.Unmarshal([]byte(stdout), &contract); err != nil {
		t.Fatalf("describe stdout is not valid JSON (%v):\n%s", err, stdout)
	}

	const wantUsage = "Output format (asciidoc, csv, d2, dot, html, json, jsonl, markdown, mermaid, plantuml, table, toml, tree, tsv, xml, yaml)"

	found := false
	for _, cmd := range contract.Commands {
		for _, flag := range cmd.Flags {
			if flag.Name != "output" {
				continue
			}

			found = true
			if flag.Usage != wantUsage {
				t.Errorf("describe %s output flag usage = %q, want %q", cmd.Name, flag.Usage, wantUsage)
			}
		}
	}

	if !found {
		t.Fatal("describe does not list an output flag")
	}
}

// TestOutputFlag_InvalidFormatFails pins the accessor's error path: an
// unknown --output value fails with the library's unsupported-format error
// instead of silently rendering in the default format.
//
//nolint:paralleltest // drives the production CLI composition
func TestOutputFlag_InvalidFormatFails(t *testing.T) {
	cli := newEmptyTestCLI(t)

	err := cli.ExecuteWithArgs(context.Background(), []string{"stats", "--output", "bogus"})
	if err == nil {
		t.Fatal("expected error for --output bogus")
	}

	if !errors.Is(err, v5.ErrUnsupportedFormat) {
		t.Errorf("error for --output bogus should wrap ErrUnsupportedFormat, got: %v", err)
	}
}
