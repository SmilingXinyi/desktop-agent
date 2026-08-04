package driver

import (
	"errors"
	"strings"
	"testing"
)

func TestExecOptionsValidate(t *testing.T) {
	if err := (ExecOptions{}).Validate(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("empty: %v", err)
	}
	if err := (ExecOptions{Command: "a", Shell: "b"}).Validate(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("both: %v", err)
	}
	if err := (ExecOptions{Command: "echo"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (ExecOptions{Shell: "echo hi", TimeoutMs: -1}).Validate(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("timeout: %v", err)
	}
}

func TestRunExecShell(t *testing.T) {
	res, err := runExec(t.Context(), ExecOptions{Shell: "echo hello-exec"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.ExitCode != 0 {
		t.Fatalf("res=%+v", res)
	}
	if !strings.Contains(res.Stdout, "hello-exec") {
		t.Fatalf("stdout=%q", res.Stdout)
	}
}

func TestRunExecDetach(t *testing.T) {
	res, err := runExec(t.Context(), ExecOptions{Shell: "echo detached", Detach: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || !res.Detached || res.PID <= 0 {
		t.Fatalf("res=%+v", res)
	}
}

func TestRunExecNonZero(t *testing.T) {
	res, err := runExec(t.Context(), ExecOptions{Shell: "exit 7"})
	if err != nil {
		t.Fatal(err)
	}
	if res.OK || res.ExitCode != 7 {
		t.Fatalf("res=%+v", res)
	}
}
