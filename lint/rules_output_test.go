//nolint:lll // inline Go fixtures are single-line strings by design
package lint

import (
	"testing"
)

func TestRuleHandRolledOutputTwoHopPositive(t *testing.T) {
	t.Parallel()

	// The exact crm doctor shape: the handler literal reaches
	// json.MarshalWrite only via doctorRun -> writeDoctorReport, so both
	// hops must be traced (issue #40). CG011 flags the NewCLI call on the
	// same evidence; CG008's missing-version finding on the same line is
	// expected and ignored here.
	findings := detectOn(t, map[string]string{
		"cli.go": `package crmcli

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build(out io.Writer) error {
	cli, err := v5.NewCLI("crm", "Kith CRM", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("doctor", struct{}{},
		func(ctx context.Context, cfg *Config, _ struct{}) error {
			return doctorRun(ctx, out, cfg)
		},
		v5.WithShort("Check the server"),
	)
	_, _ = cmd, err

	return err
}

func doctorRun(ctx context.Context, out io.Writer, cfg *Config) error {
	return writeDoctorReport(out, receipt{Status: 200})
}

func writeDoctorReport(out io.Writer, r receipt) {
	if err := json.MarshalWrite(out, r); err != nil {
		return
	}

	_, _ = fmt.Fprintln(out)
}

type receipt struct {
	Status int
}
`,
	})

	assertFinding(t, findings, RuleHandRolledOutput, "cli.go", 36)
	assertFinding(t, findings, RuleHandRolledOutput, "cli.go", 40)
	assertFinding(t, findings, RuleOutputBatteryNotAdopted, "cli.go", 15)
}

func TestRuleHandRolledOutputRelayPositive(t *testing.T) {
	t.Parallel()

	// The crm contact-show shape: the server's bytes relayed verbatim via a
	// raw out.Write plus the trailing Fprintln.
	findings := detectOn(t, map[string]string{
		"cli.go": `package crmcli

import (
	"context"
	"fmt"
	"io"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func buildRelay(out io.Writer) error {
	cli, err := v5.NewCLI("crm", "Kith CRM", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("contact-show", struct{}{},
		func(ctx context.Context, cfg *Config, args []string) error {
			return contactShow(ctx, out, cfg, args)
		},
		v5.WithShort("Show a contact"),
	)
	_, _ = cmd, err

	return err
}

func contactShow(ctx context.Context, out io.Writer, cfg *Config, args []string) error {
	body := []byte("{}")

	if _, err := out.Write(body); err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out)

	return nil
}
`,
	})

	assertFinding(t, findings, RuleHandRolledOutput, "cli.go", 33)
	assertFinding(t, findings, RuleHandRolledOutput, "cli.go", 37)
}

func TestRuleHandRolledOutputCrossFilePositive(t *testing.T) {
	t.Parallel()

	// Handler in one file, write in another file of the same directory: the
	// reachability closure is per directory group, not per file.
	findings := detectOn(t, map[string]string{
		"a.go": `package app

import (
	"context"
	"io"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build(out io.Writer) error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("doctor", struct{}{},
		func(ctx context.Context, cfg *Config, _ struct{}) error {
			return doctorRun(ctx, out, cfg)
		},
		v5.WithShort("Check"),
	)
	_, _ = cmd, err

	return err
}
`,
		"b.go": `package app

import (
	"context"
	"encoding/json"
	"io"
)

func doctorRun(ctx context.Context, out io.Writer, cfg *Config) error {
	return json.NewEncoder(out).Encode(map[string]int{"status": 200})
}
`,
	})

	assertFinding(t, findings, RuleHandRolledOutput, "b.go", 10)
	assertFinding(t, findings, RuleOutputBatteryNotAdopted, "a.go", 13)
}

func TestRuleHandRolledOutputNewParentCommandPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func main() {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return
	}

	parent, err := v5.NewParentCommand[Config]("groups",
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			fmt.Println("listing groups")
			return nil
		},
		v5.WithShort("Group commands"),
	)
	_, _ = parent, err
}
`,
	})

	assertFinding(t, findings, RuleHandRolledOutput, "main.go", 20)
	assertFinding(t, findings, RuleOutputBatteryNotAdopted, "main.go", 13)
}

func TestRuleOutputBatteryNotAdoptedAcceptsOutputFormat(t *testing.T) {
	t.Parallel()

	// WithOutputFormat present: CG011 stays silent even though the handler
	// still hand-rolls (CG012 keeps the conversion honest after the opt-in).
	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	output "github.com/larsartmann/go-output"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func main() {
	cli, err := v5.NewCLI("app", "App", Config{},
		v5.WithCLIVersion("1.0.0"),
		v5.WithOutputFormat(output.FormatTable),
	)
	if err != nil {
		return
	}

	cmd, err := v5.NewCommand("ping", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			fmt.Println("pong")
			return nil
		},
		v5.WithShort("Ping"),
	)
	_, _ = cli, cmd, err
}
`,
	})

	if hasRuleInFile(findings, RuleOutputBatteryNotAdopted, "main.go") {
		t.Fatalf("unexpected %s with WithOutputFormat: %v", RuleOutputBatteryNotAdopted, summarize(findings))
	}

	assertFinding(t, findings, RuleHandRolledOutput, "main.go", 24)
}

func TestRuleOutputBatteryNotAdoptedNewAppPositive(t *testing.T) {
	t.Parallel()

	// NewApp is a constructor site like NewCLI: the build callback registers
	// a NewCommand func-literal handler (through AddCommand) that hand-rolls
	// fmt.Println, so CG011 fires at the NewApp call and CG012 stays on the
	// Println line.
	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func main() {
	cli, err := v5.NewApp("app", "App", Config{},
		func(cli *v5.CLI[Config]) error {
			cmd, err := v5.NewCommand("ping", v5.NoFlags{},
				func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
					fmt.Println("pong")
					return nil
				},
				v5.WithShort("Ping"),
			)
			if err != nil {
				return err
			}

			return v5.AddCommand(cli, cmd)
		},
		v5.WithCLIVersion("1.0.0"),
	)
	if err != nil {
		return
	}

	_ = cli
}
`,
	})

	assertFinding(t, findings, RuleOutputBatteryNotAdopted, "main.go", 13)
	assertFinding(t, findings, RuleHandRolledOutput, "main.go", 17)
}

func TestRuleOutputBatteryNotAdoptedNewAppAcceptsOutputFormat(t *testing.T) {
	t.Parallel()

	// WithOutputFormat present on NewApp: CG011 stays silent even though the
	// handler still hand-rolls (CG012 keeps the conversion honest).
	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	output "github.com/larsartmann/go-output"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func main() {
	cli, err := v5.NewApp("app", "App", Config{},
		func(cli *v5.CLI[Config]) error {
			cmd, err := v5.NewCommand("ping", v5.NoFlags{},
				func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
					fmt.Println("pong")
					return nil
				},
				v5.WithShort("Ping"),
			)
			if err != nil {
				return err
			}

			return v5.AddCommand(cli, cmd)
		},
		v5.WithCLIVersion("1.0.0"),
		v5.WithOutputFormat(output.FormatJSON),
	)
	if err != nil {
		return
	}

	_ = cli
}
`,
	})

	if hasRuleInFile(findings, RuleOutputBatteryNotAdopted, "main.go") {
		t.Fatalf("unexpected %s with WithOutputFormat on NewApp: %v", RuleOutputBatteryNotAdopted, summarize(findings))
	}

	assertFinding(t, findings, RuleHandRolledOutput, "main.go", 18)
}

func TestRuleOutputBatteryNotAdoptedAcceptsOutputFormatName(t *testing.T) {
	t.Parallel()

	// The core-side spelling: WithOutputFormatName satisfies CG011 too — the
	// rule accepts either spelling of the option (survives the core split).
	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func main() {
	cli, err := v5.NewCLI("app", "App", Config{},
		v5.WithCLIVersion("1.0.0"),
		v5.WithOutputFormatName("json"),
	)
	if err != nil {
		return
	}

	cmd, err := v5.NewCommand("ping", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			fmt.Println("pong")
			return nil
		},
		v5.WithShort("Ping"),
	)
	_, _ = cli, cmd, err
}
`,
	})

	if hasRuleInFile(findings, RuleOutputBatteryNotAdopted, "main.go") {
		t.Fatalf("unexpected %s with WithOutputFormatName: %v", RuleOutputBatteryNotAdopted, summarize(findings))
	}

	assertFinding(t, findings, RuleHandRolledOutput, "main.go", 23)
}

func TestRuleOutputBatteryNotAdoptedWithoutOutputFormatName(t *testing.T) {
	t.Parallel()

	// The same file with the option removed: CG011 fires at the NewCLI call.
	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func main() {
	cli, err := v5.NewCLI("app", "App", Config{},
		v5.WithCLIVersion("1.0.0"),
	)
	if err != nil {
		return
	}

	cmd, err := v5.NewCommand("ping", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			fmt.Println("pong")
			return nil
		},
		v5.WithShort("Ping"),
	)
	_, _ = cli, cmd, err
}
`,
	})

	assertFinding(t, findings, RuleOutputBatteryNotAdopted, "main.go", 13)
	assertFinding(t, findings, RuleHandRolledOutput, "main.go", 22)
}

func TestRuleHandRolledOutputNegatives(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "stderr writes are exempt (the construction-error channel)",
			files: map[string]string{
				"main.go": `package main

import (
	"context"
	"fmt"
	"os"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return err
	}

	cmd, err := v5.NewCommand("run", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return run(ctx)
		},
		v5.WithShort("Run"),
	)
	_, _ = cli, cmd, err

	return nil
}

func run(ctx context.Context) error {
	fmt.Fprintln(os.Stderr, "progress goes to stderr")

	return nil
}
`,
			},
		},
		{
			name: "a request-body json.Marshal is not output",
			files: map[string]string{
				"main.go": `package main

import (
	"bytes"
	"context"
	"encoding/json"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("send", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return send(ctx)
		},
		v5.WithShort("Send"),
	)
	_, _ = cli, cmd, err

	return nil
}

func send(ctx context.Context) error {
	body, err := json.Marshal(map[string]string{"q": "x"})
	if err != nil {
		return err
	}

	_ = bytes.NewReader(body)

	return nil
}
`,
			},
		},
		{
			name: "io.Copy to io.Discard is a drain, not output",
			files: map[string]string{
				"main.go": `package main

import (
	"context"
	"io"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("probe", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return probe(ctx)
		},
		v5.WithShort("Probe"),
	)
	_, _ = cli, cmd, err

	return nil
}

func probe(ctx context.Context) error {
	_, _ = io.Copy(io.Discard, io.LimitReader(nil, 1))

	return nil
}
`,
			},
		},
		{
			name: "battery-rendering handler is exempt (the taskctl shape)",
			files: map[string]string{
				"main.go": `package main

import (
	"context"

	output "github.com/larsartmann/go-output"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("list", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			if rows := rowsFor(cfg); len(rows) == 0 {
				println("none")
			}

			return v5.OutputTable(output.FormatTable, []string{"ID"}, rowsFor(cfg))
		},
		v5.WithShort("List"),
	)
	_, _ = cli, cmd, err

	return nil
}

func rowsFor(cfg *Config) [][]string {
	return nil
}
`,
			},
		},
		{
			name: "named handlers are untraced (the erraudit/cmdguard-lint shape)",
			files: map[string]string{
				"main.go": `package main

import (
	"context"
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("list", v5.NoFlags{}, runListHandler, v5.WithShort("List"))
	_, _ = cli, cmd, err

	return nil
}

func runListHandler(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
	fmt.Println("hand-rolled, but the handler is a named function")

	return nil
}
`,
			},
		},
		{
			name: "spread options skip CG011",
			files: map[string]string{
				"main.go": `package main

import (
	"context"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	opts := []v5.CLIOption{}
	cli, err := v5.NewCLI("app", "App", Config{}, opts...)
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("run", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return nil
		},
		v5.WithShort("Run"),
	)
	_, _ = cli, cmd, err

	return nil
}
`,
			},
		},
		{
			name: "a CLI that prints nothing stays unflagged",
			files: map[string]string{
				"main.go": `package main

import (
	"context"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("noop", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return nil
		},
		v5.WithShort("Noop"),
	)
	_, _ = cli, cmd, err

	return nil
}
`,
			},
		},
		{
			name: "test files are skipped",
			files: map[string]string{
				"main_test.go": `package main

import (
	"context"
	"encoding/json/v2"
	"testing"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func TestBuild(t *testing.T) {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		t.Fatal(err)
	}

	cmd, err := v5.NewCommand("run", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return json.MarshalWrite(nil, cfg)
		},
		v5.WithShort("Run"),
	)
	_, _ = cli, cmd, err
}
`,
			},
		},
		{
			name: "methods and struct-field writers are untraced",
			files: map[string]string{
				"main.go": `package main

import (
	"bytes"
	"context"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

type renderer struct {
	buf bytes.Buffer
}

func (r *renderer) write(s string) {
	r.buf.WriteString(s)
}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("run", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			r := &renderer{}
			r.write("method writes are untraced")
			return nil
		},
		v5.WithShort("Run"),
	)
	_, _ = cli, cmd, err

	return nil
}
`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			findings := detectOn(t, tt.files)

			if hasRuleInFile(findings, RuleHandRolledOutput, anyFileOf(tt.files)) {
				t.Fatalf("unexpected %s: %v", RuleHandRolledOutput, summarize(findings))
			}

			if hasRuleInFile(findings, RuleOutputBatteryNotAdopted, anyFileOf(tt.files)) {
				t.Fatalf("unexpected %s: %v", RuleOutputBatteryNotAdopted, summarize(findings))
			}
		})
	}
}

// anyFileOf returns one file name from the fixture map.
func anyFileOf(files map[string]string) string {
	for name := range files {
		return name
	}

	return ""
}
