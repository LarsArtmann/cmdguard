package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

func newTestCLI(t *testing.T) *v5.CLI[AppConfig] {
	t.Helper()

	cli := newBareTestCLI(t)
	seedTasks(cli)

	return cli
}

// mustExec creates a test CLI and executes the given args, failing on error.
func mustExec(t *testing.T, args ...string) {
	t.Helper()

	runAndFailOnError(t, newTestCLI(t), args...)
}

// mustExecOnCLI executes args on an existing CLI, failing on error.
// Use this when tests need to share state (e.g. tasks added in earlier steps).
func mustExecOnCLI(t *testing.T, cli *v5.CLI[AppConfig], args ...string) {
	t.Helper()

	runAndFailOnError(t, cli, args...)
}

// runAndFailOnError executes args on cli and fails the test if any error occurs.
// Shared body for mustExec and mustExecOnCLI.
func runAndFailOnError(t *testing.T, cli *v5.CLI[AppConfig], args ...string) {
	t.Helper()

	if err := cli.ExecuteWithArgs(context.Background(), args); err != nil {
		t.Fatalf("%s: %v", args[0], err)
	}
}

// expectError executes the given args and fails the test if no error is returned.
func expectError(t *testing.T, args ...string) {
	t.Helper()

	cli := newTestCLI(t)
	if err := cli.ExecuteWithArgs(context.Background(), args); err == nil {
		t.Fatalf("expected error for %v, got nil", args)
	}
}

// newBareTestCLI creates the minimal test CLI the command tests rely on:
// version 1.0.0, no env prefix, no production-only flags, no seed tasks. It
// is the shape newEmptyTestCLI had before the contract test moved to the
// production wiring; command tests keep it so their behavior does not change.
func newBareTestCLI(t *testing.T) *v5.CLI[AppConfig] {
	t.Helper()

	cli, err := v5.NewCLI[AppConfig](
		"taskctl", "A production-grade task manager CLI", AppConfig{},
		v5.WithCLIVersion("1.0.0"),
		v5.WithStrictValidation(),
		v5.WithGroup("tasks", "Task Management"),
		v5.WithGroup("system", "System"),
	)
	if err != nil {
		t.Fatalf("failed to create CLI: %v", err)
	}

	if err := v5.Provide(cli.Scope(), NewTaskStore); err != nil {
		t.Fatalf("failed to register TaskStore: %v", err)
	}

	if err := buildCommands(cli); err != nil {
		t.Fatalf("failed to build commands: %v", err)
	}

	return cli
}

// newEmptyTestCLI builds the CLI through the exact production wiring main()
// uses (buildApp), which is what TestDescribeContract pins: the version
// stamp, the TASKCTL_ env prefix, the debug and output flags, and every
// registered command. The name is kept for its existing callers, but it now
// seeds demo tasks like the binary does; command tests that need the old
// minimal shape use newBareTestCLI (via newTestCLI).
//
// It only constructs the CLI, so the process-wide parts of the production
// composition stay dormant in parallel tests: signal handlers, the config
// file under $HOME, and the flight recorder are all wired at Execute time,
// never here. Nothing reaches disk: TaskStore is in-memory (its data-dir is
// only logged), and the recorder's output dir is a t.TempDir() from
// newTestRecorder. One cosmetic detail is normalized: the --output usage
// string gets its format names sorted (see normalizeOutputFlagUsage),
// because the binary itself renders them in per-process random order.
func newEmptyTestCLI(t *testing.T) *v5.CLI[AppConfig] {
	t.Helper()

	cli, err := buildApp(newTestRecorder(t))
	if err != nil {
		t.Fatalf("buildApp: %v", err)
	}

	normalizeOutputFlagUsage(cli)

	return cli
}

// normalizeOutputFlagUsage rewrites the --output flag's usage so the
// registered format names appear in sorted order. go-output serves them in
// map order, which reshuffles from process to process, so the raw usage text
// can never be pinned by a golden. The name set is identical; only the order
// becomes deterministic, and the flag help and the contract stay in sync
// because both render from the same flag.
func normalizeOutputFlagUsage(cli *v5.CLI[AppConfig]) {
	flag := cli.RootCommand().PersistentFlags().Lookup("output")
	if flag == nil {
		return
	}

	openIdx := strings.Index(flag.Usage, "(")
	closeIdx := strings.LastIndex(flag.Usage, ")")
	if openIdx < 0 || closeIdx < openIdx {
		return
	}

	names := strings.Split(flag.Usage[openIdx+1:closeIdx], ", ")
	slices.Sort(names)
	flag.Usage = flag.Usage[:openIdx+1] + strings.Join(names, ", ") + flag.Usage[closeIdx:]
}

// --- CLI Construction ---

func TestCLI_Construction(t *testing.T) {
	t.Parallel()

	cli, err := v5.NewCLI[AppConfig]("taskctl", "test", AppConfig{})
	if err != nil {
		t.Fatalf("NewCLI: %v", err)
	}
	if cli == nil {
		t.Fatal("cli is nil")
	}
	if cli.Config() == nil {
		t.Fatal("config is nil")
	}
}

func TestCLI_WithOptions(t *testing.T) {
	t.Parallel()

	cli, err := v5.NewCLI[AppConfig](
		"taskctl", "test", AppConfig{},
		v5.WithCLIVersion("2.0.0"),
		v5.WithEnvPrefix("TASKCTL_"),
		v5.WithStrictValidation(),
		v5.WithGroup("tasks", "Tasks"),
		v5.WithGroup("system", "System"),
	)
	if err != nil {
		t.Fatalf("NewCLI with options: %v", err)
	}

	root := cli.RootCommand()
	if root.Use != "taskctl" {
		t.Errorf("Use = %q, want %q", root.Use, "taskctl")
	}
}

func TestCLI_ConfigDefaults(t *testing.T) {
	t.Parallel()

	cli, err := v5.NewCLI[AppConfig]("taskctl", "test", AppConfig{})
	if err != nil {
		t.Fatalf("NewCLI: %v", err)
	}

	cfg := cli.Config()
	// Defaults from struct tags are applied during flag parsing, not at construction.
	// At construction time, config has Go zero values.
	if cfg.DataDir != "" {
		t.Errorf("DataDir = %q at construction, want empty (zero value)", cfg.DataDir)
	}
	if cfg.Verbose != 0 {
		t.Errorf("Verbose = %d at construction, want 0", cfg.Verbose)
	}
}

// --- DI Services ---

func TestDI_TaskStoreRegistration(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)

	store, err := v5.Invoke[*TaskStore](cli.Scope())
	if err != nil {
		t.Fatalf("Invoke TaskStore: %v", err)
	}
	if store == nil {
		t.Fatal("store is nil")
	}
}

func TestDI_HealthCheckCtx(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)

	if err := cli.HealthCheck(t.Context()); err != nil {
		t.Errorf("HealthCheck: %v", err)
	}
}

func TestDI_Shutdown(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := cli.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown: %v", err)
	}
}

// --- List Command ---

func TestListCommand_Default(t *testing.T) {
	t.Parallel()

	mustExec(t, "list")
}

func TestListCommand_JSON(t *testing.T) {
	t.Parallel()

	mustExec(t, "list", "--format", "json")
}

func TestListCommand_CSV(t *testing.T) {
	t.Parallel()

	mustExec(t, "list", "--format", "csv")
}

func TestListCommand_YAML(t *testing.T) {
	t.Parallel()

	mustExec(t, "list", "--format", "yaml")
}

func TestListCommand_All(t *testing.T) {
	t.Parallel()

	mustExec(t, "list", "--all")
}

func TestListCommand_FilterPriority(t *testing.T) {
	t.Parallel()

	mustExec(t, "list", "--priority", "high")
}

func TestListCommand_InvalidFormat(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"list", "--format", "invalid"})
	if err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestListCommand_AliasLS(t *testing.T) {
	t.Parallel()

	mustExec(t, "ls")
}

func TestListCommand_Empty(t *testing.T) {
	t.Parallel()

	cli := newBareTestCLI(t)

	err := cli.ExecuteWithArgs(context.Background(), []string{"list"})
	if err != nil {
		t.Fatalf("list empty: %v", err)
	}
}

// --- Add Command ---

func TestAddCommand_Valid(t *testing.T) {
	t.Parallel()

	mustExec(t, "add", "--title", "Write tests")
}

func TestAddCommand_WithPriority(t *testing.T) {
	t.Parallel()

	mustExec(t, "add", "--title", "Fix bug", "--priority", "high")
}

func TestAddCommand_InvalidPriority(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"add", "--title", "Valid title", "--priority", "urgent"})
	if err == nil {
		t.Fatal("expected error for invalid priority")
	}
}

// --- Done Command ---

func TestDoneCommand_Valid(t *testing.T) {
	t.Parallel()

	mustExec(t, "done", "--id", "1")
}

func TestDoneCommand_NotFound(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"done", "--id", "999"})
	if err == nil {
		t.Fatal("expected error for not-found task")
	}
}

func TestDoneCommand_MissingID(t *testing.T) {
	t.Parallel()

	expectError(t, "done")
}

// --- Stats Command ---

func TestStatsCommand_Default(t *testing.T) {
	t.Parallel()

	mustExec(t, "stats")
}

func TestStatsCommand_JSON(t *testing.T) {
	t.Parallel()

	mustExec(t, "stats", "--format", "json")
}

// --- DB Subcommands (NewParentCommand) ---

func TestDBCommand_Migrate(t *testing.T) {
	t.Parallel()

	mustExec(t, "db", "migrate", "--env", "production")
}

func TestDBCommand_Seed(t *testing.T) {
	t.Parallel()

	mustExec(t, "db", "seed")
}

func TestDBCommand_Status(t *testing.T) {
	t.Parallel()

	mustExec(t, "db", "status")
}

// --- Doctor Command (DoctorCommand) ---

func TestDoctorCommand(t *testing.T) {
	t.Parallel()

	mustExec(t, "doctor")
}

// --- Version Command ---

func TestVersionCommand(t *testing.T) {
	t.Parallel()

	mustExec(t, "version")
}

// --- Config Command ---

func TestConfigShowCommand(t *testing.T) {
	t.Parallel()

	mustExec(t, "config", "show")
}

// --- Hidden Command ---

func TestHiddenCommand(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)

	// Hidden command should still execute
	err := cli.ExecuteWithArgs(context.Background(), []string{"secret"})
	if err != nil {
		t.Fatalf("secret: %v", err)
	}

	// But not show in help
	root := cli.RootCommand()
	for _, cmd := range root.Commands() {
		if cmd.Name() == "secret" && !cmd.Hidden {
			t.Error("secret command should be hidden")
		}
	}
}

// --- Deprecated Command ---

func TestDeprecatedCommand(t *testing.T) {
	t.Parallel()

	mustExec(t, "complete")
}

// --- Error Handling ---

func TestErrorHandling_FlagError(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"list", "--format", "invalid"})

	if err == nil {
		t.Fatal("expected error")
	}

	if flagErr, ok := errors.AsType[*v5.FlagError](err); ok {
		if flagErr.FlagName != "format" {
			t.Errorf("FlagName = %q, want %q", flagErr.FlagName, "format")
		}
	}
}

func TestErrorHandling_ExitCode(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"done", "--id", "999"})
	if err == nil {
		t.Fatal("expected error")
	}

	if exitCoder, ok := errors.AsType[*v5.ExitError](err); ok {
		if exitCoder.Code != 2 {
			t.Errorf("ExitCode = %d, want 2", exitCoder.Code)
		}
	}
}

// --- Help Output ---

func TestHelpOutput(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"--help"})
	// --help returns a special error in cobra, that's expected
	_ = err
}

// --- Priority Parsing ---

func TestParsePriority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
		err   bool
	}{
		{"low", PriorityLow, false},
		{"medium", PriorityMedium, false},
		{"high", PriorityHigh, false},
		{"urgent", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			got, err := v5.ParseEnum(tt.input, strings.Split(allowedPriorities, ","))
			if tt.err {
				if err == nil {
					t.Error("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != tt.want {
				t.Errorf("ParseEnum(%q) = %q, want %q", tt.input, got.String(), tt.want)
			}
		})
	}
}

// --- ValueOrDefault helper ---

func TestValueOrDefault(t *testing.T) {
	t.Parallel()

	s := "hello"
	if got := v5.ValueOrDefault(&s, "default"); got != "hello" {
		t.Errorf("ValueOrDefault = %q, want %q", got, "hello")
	}
	if got := v5.ValueOrDefault[string](nil, "default"); got != "default" {
		t.Errorf("ValueOrDefault(nil) = %q, want %q", got, "default")
	}
}

// --- EnsureValid helper ---

func TestEnsureValid(t *testing.T) {
	t.Parallel()

	s := "value"
	if err := v5.EnsureValid(&s, "test"); err != nil {
		t.Errorf("EnsureValid with non-nil: %v", err)
	}
	if err := v5.EnsureValid[string](nil, "test"); err == nil {
		t.Error("EnsureValid with nil should error")
	}
}

// --- Integration: Full Workflow ---

func TestIntegration_FullWorkflow(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)

	// List seeded tasks
	mustExecOnCLI(t, cli, "list")

	// Add a new task
	mustExecOnCLI(t, cli, "add", "--title", "Integration test task")

	// Complete task #1
	mustExecOnCLI(t, cli, "done", "--id", "1")

	// Stats
	mustExecOnCLI(t, cli, "stats")

	// Doctor check
	mustExecOnCLI(t, cli, "doctor")
}

// --- Inspect Command ---

func TestInspectCommand(t *testing.T) {
	t.Parallel()

	mustExec(t, "inspect", "1")
}

func TestInspectCommand_NoArgs(t *testing.T) {
	t.Parallel()

	expectError(t, "inspect")
}

func TestInspectCommand_TooManyArgs(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	err := cli.ExecuteWithArgs(context.Background(), []string{"inspect", "1", "2"})
	if err == nil {
		t.Fatal("expected error for inspect with too many args")
	}
}

// --- Root command structure ---

func TestRootCommand_Structure(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)
	root := cli.RootCommand()

	names := make(map[string]bool)
	for _, cmd := range root.Commands() {
		names[cmd.Name()] = true
	}

	expected := []string{
		"list",
		"add",
		"done",
		"stats",
		"inspect",
		"db",
		"doctor",
		"config",
		"version",
		"secret",
		"complete",
	}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("missing command: %s", name)
		}
	}
}

// --- TaskStore domain logic ---

func TestTaskStore_AddAndList(t *testing.T) {
	t.Parallel()

	store := &TaskStore{mu: sync.Mutex{}, tasks: []Task{}, next: 1}

	task := store.Add("Test task", PriorityHigh)
	if task.ID.Get() != 1 {
		t.Errorf("task.ID = %d, want 1", task.ID.Get())
	}
	if task.Title != "Test task" {
		t.Errorf("task.Title = %q, want %q", task.Title, "Test task")
	}
	if task.Done {
		t.Error("new task should not be done")
	}

	tasks := store.List("", true)
	if len(tasks) != 1 {
		t.Fatalf("len(tasks) = %d, want 1", len(tasks))
	}
}

func TestTaskStore_Done(t *testing.T) {
	t.Parallel()

	store := &TaskStore{mu: sync.Mutex{}, tasks: []Task{}, next: 1}
	store.Add("Task 1", PriorityMedium)

	task, err := store.Done(NewTaskID(1))
	if err != nil {
		t.Fatalf("Done: %v", err)
	}
	if !task.Done {
		t.Error("task should be done")
	}
}

func TestTaskStore_DoneNotFound(t *testing.T) {
	t.Parallel()

	store := &TaskStore{mu: sync.Mutex{}, tasks: []Task{}, next: 1}
	_, err := store.Done(NewTaskID(999))
	if err == nil {
		t.Fatal("expected error for not-found task")
	}
}

func TestTaskStore_FilterPriority(t *testing.T) {
	t.Parallel()

	store := &TaskStore{mu: sync.Mutex{}, tasks: []Task{}, next: 1}
	store.Add("Low task", PriorityLow)
	store.Add("High task", PriorityHigh)

	high := store.List("high", true)
	if len(high) != 1 {
		t.Errorf("len(high) = %d, want 1", len(high))
	}

	low := store.List("low", true)
	if len(low) != 1 {
		t.Errorf("len(low) = %d, want 1", len(low))
	}
}

func TestTaskStore_Stats(t *testing.T) {
	t.Parallel()

	store := &TaskStore{mu: sync.Mutex{}, tasks: []Task{}, next: 1}
	store.Add("Task 1", PriorityHigh)
	store.Add("Task 2", PriorityLow)
	_, _ = store.Done(NewTaskID(1))

	total, pending, done, byPriority := store.Stats()
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if pending != 1 {
		t.Errorf("pending = %d, want 1", pending)
	}
	if done != 1 {
		t.Errorf("done = %d, want 1", done)
	}
	if byPriority[PriorityHigh] != 1 {
		t.Errorf("high = %d, want 1", byPriority[PriorityHigh])
	}
}

func TestTaskStore_IDs(t *testing.T) {
	t.Parallel()

	store := &TaskStore{mu: sync.Mutex{}, tasks: []Task{}, next: 1}
	store.Add("Task 1", PriorityMedium)
	store.Add("Task 2", PriorityMedium)

	ids := store.IDs()
	if len(ids) != 2 {
		t.Fatalf("len(ids) = %d, want 2", len(ids))
	}
	if ids[0] != "1" || ids[1] != "2" {
		t.Errorf("ids = %v, want [1 2]", ids)
	}
}

// --- Parse helper ---

func TestParseDuration(t *testing.T) {
	t.Parallel()

	got, err := v5.ParseDuration("5s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Duration().String() != "5s" {
		t.Errorf("ParseDuration(5s) = %v, want 5s", got)
	}
}

// --- Duration type ---

func TestDurationType(t *testing.T) {
	t.Parallel()

	d, err := v5.ParseDuration("1h30m")
	if err != nil {
		t.Fatalf("ParseDuration: %v", err)
	}
	if d.Duration().Minutes() != 90 {
		t.Errorf("Duration = %v, want 90m", d.Duration())
	}
}

// --- LogLevel type ---

func TestLogLevelType(t *testing.T) {
	t.Parallel()

	ll, err := v5.ParseLogLevel("debug")
	if err != nil {
		t.Fatalf("ParseLogLevel: %v", err)
	}
	if ll.String() != "debug" {
		t.Errorf("LogLevel = %q, want %q", ll.String(), "debug")
	}
}

// --- Enum type ---

func TestEnumType(t *testing.T) {
	t.Parallel()

	e, err := v5.ParseEnum("high", []string{"low", "medium", "high"})
	if err != nil {
		t.Fatalf("ParseEnum: %v", err)
	}
	if e.String() != "high" {
		t.Errorf("Enum = %q, want %q", e.String(), "high")
	}
}

func TestEnumType_Invalid(t *testing.T) {
	t.Parallel()

	_, err := v5.ParseEnum("urgent", []string{"low", "medium", "high"})
	if err == nil {
		t.Fatal("expected error for invalid enum value")
	}
}

// --- Port type ---

func TestPortType(t *testing.T) {
	t.Parallel()

	p, err := v5.ParsePort("8080")
	if err != nil {
		t.Fatalf("ParsePort: %v", err)
	}
	if p.String() != "8080" {
		t.Errorf("Port = %q, want %q", p.String(), "8080")
	}
}

// --- BranchingFlowContext ---

func TestBranchingFlowContext(t *testing.T) {
	t.Parallel()

	mustExec(t, "inspect", "1")
}

// --- NewCommandError / NewServiceError ---

func TestCommandError(t *testing.T) {
	t.Parallel()

	inner := fmt.Errorf("inner error")
	cmdErr := v5.NewCommandError("test", inner)
	if !strings.Contains(cmdErr.Error(), "test") {
		t.Errorf("CommandError should contain command name: %v", cmdErr)
	}
}

func TestServiceError(t *testing.T) {
	t.Parallel()

	inner := fmt.Errorf("inner error")
	svcErr := v5.NewServiceError("*TaskStore", inner)
	if !strings.Contains(svcErr.Error(), "*TaskStore") {
		t.Errorf("ServiceError should contain service type: %v", svcErr)
	}
}

// --- NewExitError ---

func TestNewExitError(t *testing.T) {
	t.Parallel()

	exitErr, err := v5.NewExitError(42, fmt.Errorf("test"))
	if err != nil {
		t.Fatalf("NewExitError: %v", err)
	}
	if exitErr.Code != 42 {
		t.Errorf("ExitCode = %d, want 42", exitErr.Code)
	}
}

func TestNewExitError_InvalidCode(t *testing.T) {
	t.Parallel()

	_, err := v5.NewExitError(300, fmt.Errorf("test"))
	if err == nil {
		t.Fatal("expected error for invalid exit code")
	}
}

// --- FlagError ---

func TestFlagError(t *testing.T) {
	t.Parallel()

	flagErr := v5.NewFlagError("port", fmt.Errorf("out of range"))
	if !strings.Contains(flagErr.Error(), "port") {
		t.Errorf("FlagError should contain flag name: %v", flagErr)
	}
}

func TestFlagError_WithSuggestion(t *testing.T) {
	t.Parallel()

	flagErr := v5.NewFlagErrorWithSuggestion("prot", fmt.Errorf("unknown flag"), "port")
	if flagErr.Suggestion != "port" {
		t.Errorf("Suggestion = %q, want %q", flagErr.Suggestion, "port")
	}
	if !strings.Contains(flagErr.Error(), "prot") {
		t.Errorf("FlagError should contain flag name: %v", flagErr)
	}
}

func TestCloneAndOverride(t *testing.T) {
	t.Parallel()

	t.Run("cloned CLI uses overridden TaskStore", func(t *testing.T) {
		t.Parallel()

		cli := newTestCLI(t)

		clonedScope := v5.CloneScope(cli.Scope())

		overrideStore := &TaskStore{tasks: []Task{
			{ID: NewTaskID(99), Title: "mocked task", Priority: "high", Done: true, CreatedAt: time.Now()},
		}, next: 100}

		if err := v5.OverrideValue(clonedScope, overrideStore); err != nil {
			t.Fatalf("OverrideValue failed: %v", err)
		}

		store, err := v5.Invoke[*TaskStore](clonedScope)
		if err != nil {
			t.Fatalf("Invoke on cloned scope failed: %v", err)
		}

		tasks := store.List("", true)
		if len(tasks) != 1 {
			t.Fatalf("expected 1 task from overridden store, got %d", len(tasks))
		}

		if tasks[0].Title != "mocked task" {
			t.Errorf("Title = %q, want %q", tasks[0].Title, "mocked task")
		}
	})
}

// TestExitCodeMatrix is the reference consumer of the exit-code harness: one
// table pins the codes taskctl's scripts can switch on, using the CLI's own
// fold (v5.ExitCode) so the process and the library cannot drift.
func TestExitCodeMatrix(t *testing.T) {
	t.Parallel()

	cli := newTestCLI(t)

	testutil.AssertExitMatrix(t, cli, v5.ExitCode, []testutil.ExitCase{
		{Name: "list succeeds", Args: []string{"list"}, WantCode: 0, WantErrIs: nil},
		{Name: "done on unknown id exits 2", Args: []string{"done", "--id", "999"}, WantCode: 2, WantErrIs: nil},
		{Name: "missing required title exits 1", Args: []string{"add"}, WantCode: 1, WantErrIs: v5.ErrRequiredFlag},
		{Name: "unknown command exits 1", Args: []string{"nope"}, WantCode: 1, WantErrIs: nil},
	})
}
