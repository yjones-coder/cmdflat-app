package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestFlattenArgumentJoinsTwoCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"flatten", "echo a\necho b"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %q)", code, stderr.String())
	}
	if got, want := stdout.String(), "echo a; echo b\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestFlattenStdinJoinsContinuation(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"flatten"}, strings.NewReader("echo hello\\\nworld"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %q)", code, stderr.String())
	}
	if got, want := stdout.String(), "echo hello world\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestFlattenIgnoresStdinWhenArgumentPresent(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"flatten", "echo a\necho b"}, strings.NewReader("echo ignored"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %q)", code, stderr.String())
	}
	if got, want := stdout.String(), "echo a; echo b\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestFlattenEmptyInputWritesNothing(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"flatten"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %q)", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestFlattenRejectsInputOver1MiB(t *testing.T) {
	var stdout, stderr bytes.Buffer
	over := strings.Repeat("a", 1048577)
	code := Run([]string{"flatten"}, strings.NewReader(over), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2, got %d", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if got, want := stderr.String(), "cmdflat flatten: input is larger than 1 MiB\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}

	stdout.Reset()
	stderr.Reset()
	exact := strings.Repeat("a", 1048576)
	code = Run([]string{"flatten"}, strings.NewReader(exact), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0 for 1 MiB input, got %d (stderr: %q)", code, stderr.String())
	}
	if got, want := stdout.String(), exact+"\n"; got != want {
		t.Fatalf("stdout len = %d, want %d", len(got), len(want))
	}
}

func TestFlattenRejectsExtraArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"flatten", "echo a", "echo b"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2, got %d", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if got, want := stderr.String(), "cmdflat flatten: pass one argument, or pipe stdin\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestHelpOnStdout(t *testing.T) {
	cases := [][]string{
		{"--help"},
		{"-h"},
		{"flatten", "--help"},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("args %v: expected exit code 0, got %d (stderr: %q)", args, code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("args %v: expected empty stderr, got %q", args, stderr.String())
		}
		out := stdout.String()
		if !strings.Contains(out, "cmdflat flatten [command]") {
			t.Fatalf("args %v: stdout missing usage line: %q", args, out)
		}
		if !strings.Contains(out, "https://github.com/yjones-coder/cmdflat-app/releases") {
			t.Fatalf("args %v: stdout missing releases URL: %q", args, out)
		}
	}
}

func TestNoArgsWritesHelpToStderr(t *testing.T) {
	for _, args := range [][]string{nil, {}} {
		var stdout, stderr bytes.Buffer
		code := Run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 2 {
			t.Fatalf("args %v: expected exit code 2, got %d", args, code)
		}
		if stdout.Len() != 0 {
			t.Fatalf("args %v: expected empty stdout, got %q", args, stdout.String())
		}
		errOut := stderr.String()
		if !strings.Contains(errOut, "cmdflat flatten [command]") || !strings.Contains(errOut, "https://github.com/yjones-coder/cmdflat-app/releases") {
			t.Fatalf("args %v: stderr missing help text: %q", args, errOut)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"serve"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2, got %d", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "cmdflat: unknown command serve") {
		t.Fatalf("stderr = %q, want prefix %q", stderr.String(), "cmdflat: unknown command serve")
	}
}

func TestHelpTextOverride(t *testing.T) {
	t.Cleanup(func() {
		HelpText = ""
	})
	HelpText = "custom help\n"

	var stdout, stderr bytes.Buffer
	code := Run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %q)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
	if got, want := stdout.String(), "custom help\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}
