package app

import (
	"errors"
	"strings"
	"testing"
)

type fakeClipboard struct {
	written []string
	err     error
}

func (f *fakeClipboard) WriteAll(s string) error {
	f.written = append(f.written, s)
	return f.err
}

func TestFlattenJoinsTwoCommands(t *testing.T) {
	a := New(&fakeClipboard{})
	got, err := a.Flatten("echo a\necho b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "echo a; echo b"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenEmptyInput(t *testing.T) {
	a := New(&fakeClipboard{})
	got, err := a.Flatten("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty string", got)
	}
}

func TestFlattenRejectsInputOver1MiB(t *testing.T) {
	a := New(&fakeClipboard{})

	over := strings.Repeat("a", MaxInputBytes+1)
	got, err := a.Flatten(over)
	if err == nil {
		t.Fatalf("expected error for input over 1 MiB, got nil")
	}
	if err.Error() != "input is larger than 1 MiB" {
		t.Fatalf("got error %q, want %q", err.Error(), "input is larger than 1 MiB")
	}
	if got != "" {
		t.Fatalf("got %q, want empty string", got)
	}

	atLimit := strings.Repeat("a", MaxInputBytes)
	if _, err := a.Flatten(atLimit); err != nil {
		t.Fatalf("unexpected error at 1 MiB limit: %v", err)
	}
}

func TestCopyWritesToClipboard(t *testing.T) {
	fake := &fakeClipboard{}
	a := New(fake)

	if err := a.Copy("echo a; echo b"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.written) != 1 || fake.written[0] != "echo a; echo b" {
		t.Fatalf("clipboard got %v, want [\"echo a; echo b\"]", fake.written)
	}
}

func TestCopyReturnsClipboardError(t *testing.T) {
	wantErr := errors.New("denied")
	fake := &fakeClipboard{err: wantErr}
	a := New(fake)

	err := a.Copy("echo a")
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}

func TestAlwaysOnTopStartsOff(t *testing.T) {
	a := New(&fakeClipboard{})
	if a.AlwaysOnTop() {
		t.Fatalf("expected AlwaysOnTop to start false")
	}
	a.SetAlwaysOnTop(true)
	if !a.AlwaysOnTop() {
		t.Fatalf("expected AlwaysOnTop to be true after SetAlwaysOnTop(true)")
	}
	a.SetAlwaysOnTop(false)
	if a.AlwaysOnTop() {
		t.Fatalf("expected AlwaysOnTop to be false after SetAlwaysOnTop(false)")
	}
}

func TestNewPanicsOnNilClipboard(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected New(nil) to panic")
		}
	}()
	New(nil)
}
