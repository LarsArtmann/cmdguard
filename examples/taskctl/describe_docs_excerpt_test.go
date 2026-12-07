package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	// machineContractGuidePath is the website guide whose describe excerpt
	// this file pins, relative to the repository root.
	machineContractGuidePath = "website/src/content/docs/guides/machine-contract.mdx"

	// describeGoldenPath is the golden TestDescribeContract pins byte for
	// byte, relative to this package.
	describeGoldenPath = "testdata/describe.golden.json"

	// describePrompt opens the excerpt: the excerpt is every line between
	// this prompt and the closing code fence.
	describePrompt = "$ taskctl describe"

	codeFence    = "```"
	elisionOpen  = "/*"
	elisionClose = "*/"

	// firstLineNumber turns a 0-based slice index into the 1-based line
	// number an editor shows for the mdx file.
	firstLineNumber = 1

	// minComparedExcerptLines is the floor below which a pass would be
	// vacuous: the excerpt shrank or the prompt anchor landed elsewhere.
	minComparedExcerptLines = 40
)

// excerptLine is one line of the guide's describe excerpt, carrying its
// 1-based mdx line number so a failure points at the exact spot.
type excerptLine struct {
	number int
	text   string
}

// TestMachineContractGuideExcerptMatchesGolden pins the website guide's
// hand-pasted `taskctl describe` excerpt (machine-contract.mdx) to the same
// golden TestDescribeContract pins, so a contract change that forgets the doc
// fails CI instead of reaching readers. Lines that belong to a /* ... */
// elision comment stand in for omitted parts and are skipped; every other
// excerpt line must be a verbatim, in-order line of the golden. On a
// mismatch, re-paste the real bytes from `go run ./examples/taskctl describe`
// into the guide, or, if the contract change is intentional, regenerate the
// golden with -update-golden.
func TestMachineContractGuideExcerptMatchesGolden(t *testing.T) {
	t.Parallel()

	guide := readLines(t, filepath.Join("..", "..", machineContractGuidePath))
	golden := readLines(t, describeGoldenPath)

	excerpt := describeExcerpt(t, guide)
	compared := dropElisions(excerpt)
	t.Logf(
		"comparing %d of %d excerpt lines against %s; the other %d are elision comment lines",
		len(compared), len(excerpt), describeGoldenPath, len(excerpt)-len(compared),
	)

	requireExcerptFloor(t, compared)
	assertExcerptPinnedToGolden(t, compared, golden)
}

// readLines returns the lines of the file at path. A file that cannot be read
// fails the test with the path in the message; it is never a skip.
func readLines(t *testing.T, path string) []string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}

	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}

// describeExcerpt returns the lines strictly between the `$ taskctl describe`
// prompt line and the closing code fence that ends its block. The prompt line
// and the fences are excluded.
func describeExcerpt(t *testing.T, guide []string) []excerptLine {
	t.Helper()

	prompt := slices.Index(guide, describePrompt)
	if prompt < 0 {
		t.Fatalf(
			"%s: no %q line; the describe excerpt moved or was reworded, point this test at it",
			machineContractGuidePath, describePrompt,
		)
	}

	first := prompt + 1
	span := slices.Index(guide[first:], codeFence)
	if span < 0 {
		t.Fatalf(
			"%s:%d: the %q block has no closing code fence",
			machineContractGuidePath, prompt+firstLineNumber, describePrompt,
		)
	}

	excerpt := make([]excerptLine, 0, span)
	for i := first; i < first+span; i++ {
		excerpt = append(excerpt, excerptLine{number: i + firstLineNumber, text: guide[i]})
	}

	return excerpt
}

// dropElisions removes the lines that belong to a /* ... */ elision comment:
// from a line whose trimmed text starts with /* through the line containing
// */. They stand in for omitted parts of the golden and are never compared.
func dropElisions(excerpt []excerptLine) []excerptLine {
	kept := make([]excerptLine, 0, len(excerpt))
	inElision := false

	for _, line := range excerpt {
		trimmed := strings.TrimSpace(line.text)
		if inElision || strings.HasPrefix(trimmed, elisionOpen) {
			inElision = !strings.Contains(trimmed, elisionClose)
			continue
		}

		kept = append(kept, line)
	}

	return kept
}

// requireExcerptFloor fails the test when fewer excerpt lines than the floor
// are left to compare, so a misplaced anchor or a shrunken excerpt cannot
// pass vacuously.
func requireExcerptFloor(t *testing.T, compared []excerptLine) {
	t.Helper()

	if len(compared) < minComparedExcerptLines {
		t.Fatalf(
			"comparing only %d excerpt lines from %s, want at least %d: the excerpt shrank or the %q prompt moved",
			len(compared), machineContractGuidePath, minComparedExcerptLines, describePrompt,
		)
	}
}

// assertExcerptPinnedToGolden fails the test for every excerpt line that is
// not a verbatim, in-order line of the golden. It walks the golden forward
// once: each excerpt line must equal the next golden line at or after the
// current position, and the golden lines jumped over are the elided parts.
func assertExcerptPinnedToGolden(t *testing.T, compared []excerptLine, golden []string) {
	t.Helper()

	position := 0
	for _, line := range compared {
		match := slices.Index(golden[position:], line.text)
		if match < 0 {
			reportStaleLine(t, line)
			continue
		}

		position += match + 1
	}
}

// reportStaleLine fails the test for one excerpt line the golden no longer
// holds at or after the previous match, and says how to fix it.
func reportStaleLine(t *testing.T, line excerptLine) {
	t.Helper()

	t.Errorf(
		"%s:%d: excerpt line %q is not a verbatim, in-order line of %s\n"+
			"fix: re-paste the real bytes from `go run ./examples/taskctl describe`, or, if the contract change is "+
			"intentional, regenerate the golden with `go test ./examples/taskctl -run TestDescribeContract -update-golden`",
		machineContractGuidePath, line.number, line.text, describeGoldenPath,
	)
}
