package v5

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	output "github.com/larsartmann/go-output"
)

type jsonErrorEnvelope struct {
	Error jsonErrorDetail `json:"error"`
}

type jsonErrorDetail struct {
	Type      string `json:"type"`
	Message   string `json:"message"`
	Hint      string `json:"hint,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Code      int    `json:"code,omitempty"`
}

// classifyError names the error class for the JSON envelope's type field.
// It walks the canonical sentinel fact table most-specific-first; an error
// that wraps no cmdguard sentinel classifies as "unknown".
func classifyError(err error) string {
	fact, ok := classifySentinel(err)
	if !ok {
		return "unknown"
	}

	return fact.class
}

func extractExitCode(err error) int {
	if exitCoder, ok := errors.AsType[ExitCoder](err); ok {
		// A 0 from an ExitCoder means "no override, fall back to the generic
		// failure code", not "success": err is non-nil here, so the process
		// failed and must not exit 0. Third-party error types (e.g.
		// go-error-family) use 0 as their "no explicit code set" sentinel while
		// still implementing ExitCoder; trusting it verbatim made failed CLIs
		// exit 0.
		//
		// A foreign code outside 1..255 is equally untrustworthy: os.Exit
		// keeps only the low 8 bits of the status, so 256 becomes 0 (success)
		// and 300 becomes 44. NewExitError validates this range, but a foreign
		// ExitCoder never calls it.
		if code := exitCoder.ExitCode(); isUsableExitCode(code) {
			return code
		}
	}

	return 1
}

// isUsableExitCode reports whether a code can be handed to os.Exit verbatim:
// 1..255 is the portable failure range. 0 means "no override" (and would be
// success), values above 255 wrap modulo 256, and negatives become 255.
func isUsableExitCode(code int) bool {
	return code >= 1 && code <= 255
}

// ExitCode extracts the process exit code from an error returned by Execute.
//
// If the error (or any error in its chain) implements ExitCoder with a code in
// the portable failure range 1..255, that code is used. A zero code from an
// ExitCoder is treated as "no override" (third-party error types use 0 as
// their "not set" sentinel), and any out-of-range code is clamped to the
// generic failure code 1. A nil error yields 0.
//
// The range check matters because os.Exit keeps only the low 8 bits of the
// status: a foreign ExitCoder returning 256 would make a failed CLI exit 0,
// which CI reads as success. Reproduce the masking in any POSIX shell:
//
//	bash -c 'exit 256'; echo $?   # 0
//	bash -c 'exit 300'; echo $?   # 44
//	bash -c 'exit -1';  echo $?   # 255
//
// cmdguard already prints the error exactly once (styled via fang when enabled,
// plain via cobra when disabled). The value returned by Execute is therefore for
// exit-code mapping and programmatic inspection only — do NOT print it again.
//
// Use ExecuteAndExit for the common case. Use ExitCode when you must run code
// after execution (flush logs, export an audit log, tear down resources) before
// the process exits:
//
//	err := cli.Execute(ctx)
//	// ...flush / export audit log / teardown...
//	os.Exit(v5.ExitCode(err))
func ExitCode(err error) int {
	if err == nil {
		return 0
	}

	return extractExitCode(err)
}

// writeJSONError emits the machine-readable error envelope. code is the
// process exit code the same run will use, so the envelope's int code and the
// process status can never disagree: both come from one fold.
func writeJSONError(w io.Writer, err error, code int) error {
	envelope := jsonErrorEnvelope{
		Error: jsonErrorDetail{
			Type:      classifyError(err),
			Message:   err.Error(),
			Hint:      ErrorHint(err),
			ErrorCode: ErrorCode(err),
			Code:      code,
		},
	}

	enc := jsontext.NewEncoder(w, jsontext.WithIndent("  "))

	encodeErr := json.MarshalEncode(enc, envelope)
	if encodeErr != nil {
		return fmt.Errorf("encoding JSON error envelope: %w", encodeErr)
	}

	return nil
}

func (cli *CLI[T]) writeFormattedError(err error) {
	if cli.spec.outputFormat == "" {
		return
	}

	// Formats in which errors are emitted as structured JSON envelopes
	// instead of plain text.
	machineReadable := []output.Format{
		output.FormatJSON,
		output.FormatJSONL,
		output.FormatYAML,
		output.FormatTOML,
	}

	if !slices.Contains(machineReadable, cli.spec.outputFormat) {
		return
	}

	writeErr := writeJSONError(os.Stderr, err, cli.exitCode(err))
	if writeErr != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
	}
}
