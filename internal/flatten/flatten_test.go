package flatten

import (
	"os/exec"
	"strings"
	"testing"
)

func TestFlattenJoinsContinuationLinesAndKeepsQuotedSpaces(t *testing.T) {
	got, err := Flatten("docker run \\\n  -it \\\n  ubuntu echo 'a  b'")
	if err != nil {
		t.Fatal(err)
	}
	want := "docker run -it ubuntu echo 'a  b'"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenKeepsURLSlashes(t *testing.T) {
	got, err := Flatten("curl https://example.com/a\n  -I")
	if err != nil {
		t.Fatal(err)
	}
	want := "curl https://example.com/a -I"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenStripsShellCommentsAndKeepsHashInWords(t *testing.T) {
	got, err := Flatten("echo a # note\necho b\necho a#b")
	if err != nil {
		t.Fatal(err)
	}
	want := "echo a; echo b; echo a#b"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenContinuesOnlyOutsideQuotes(t *testing.T) {
	got, err := Flatten("echo hello\\\nworld\necho 'a\\\nb'\necho \"say \\\"hi\\\"\"")
	if err != nil {
		t.Fatal(err)
	}
	want := "echo hello world; echo 'a\\\nb'; echo \"say \\\"hi\\\"\""
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenBackslashContinuationInsertsSingleSpace(t *testing.T) {
	inputs := []string{
		"echo hello\\\nworld",
		"echo hello \\\nworld",
		"echo hello\\\n  world",
		"echo hello \\ \nworld",
	}
	for _, src := range inputs {
		got, err := Flatten(src)
		if err != nil {
			t.Fatalf("Flatten(%q) unexpected error: %v", src, err)
		}
		if got != "echo hello world" {
			t.Fatalf("Flatten(%q) = %q, want %q", src, got, "echo hello world")
		}
	}
}

func TestFlattenKeepsOperatorsAndHeredoc(t *testing.T) {
	got, err := Flatten("echo a &&\necho b ||\necho c |\necho d;\ncat <<EOF\nhi\nEOF\necho e")
	if err != nil {
		t.Fatal(err)
	}
	want := "echo a && echo b || echo c | echo d; cat <<EOF\nhi\nEOF\necho e"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenJoinsLineBreakInsideDoubleQuotes(t *testing.T) {
	src := " cd /tmp/example/project && rsync -avz --exclude='.venv' --exclude='.env' --exclude='__pycache__' --exclude='tests' -e \"ssh -i\n  ~/.ssh/example.key\" hosted/ user@192.0.2.10:/opt/app/hosted/"
	got, err := Flatten(src)
	if err != nil {
		t.Fatal(err)
	}
	want := "cd /tmp/example/project && rsync -avz --exclude='.venv' --exclude='.env' --exclude='__pycache__' --exclude='tests' -e \"ssh -i ~/.ssh/example.key\" hosted/ user@192.0.2.10:/opt/app/hosted/"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlattenJoinsLineBreaksInsideQuotes(t *testing.T) {
	cases := map[string]string{
		"echo 'a \n   b'":          "echo 'a b'",
		"echo \"a\r\n\tb\"":        "echo \"a b\"",
		"echo \"a\n\n  b\"":        "echo \"a b\"",
		"echo \"a\\\n  b\"":        "echo \"a  b\"",
		"echo \"a\\\\\n  b\"":      "echo \"a\\\\ b\"",
		"echo \"x\\\"\n y\" && ls": "echo \"x\\\" y\" && ls",
	}
	for src, want := range cases {
		got, err := Flatten(src)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Flatten(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestFlattenRules(t *testing.T) {
	cases := map[string]string{
		"if true\nthen\n  echo hi\nfi":                "if true; then echo hi; fi",
		"for x in a b\ndo\n  echo \"$x\"\ndone":       "for x in a b; do echo \"$x\"; done",
		"f() {\n  echo hi\n}":                         "f() { echo hi; }",
		"echo a\necho b":                              "echo a; echo b",
		"echo a\n\necho b":                            "echo a; echo b",
		"echo foo\\\\\necho bar":                      "echo foo\\\\; echo bar",
		"echo hello \\ \nworld":                       "echo hello world",
		"echo hello \\\n> world":                      "echo hello world",
		"echo hello\n> out.txt":                       "echo hello; > out.txt",
		"$ echo a\n$ echo b":                          "echo a; echo b",
		"echo $HOME":                                  "echo $HOME",
		"# echo a\n# echo b":                          "echo a; echo b",
		"# comment":                                   "",
		"│ echo a\n│ echo b":                          "echo a; echo b",
		"+ echo a\n+ echo b":                          "echo a; echo b",
		"```bash\necho hello \\\nworld\n```":          "echo hello world",
		"\x1b[31mecho hi\x1b[0m":                      "echo hi",
		"\uFEFFecho hi":                               "echo hi",
		"echo \u2018hi\u2019":                         "echo 'hi'",
		"echo \u2212n hi":                             "echo -n hi",
		"echo foo\u2212bar":                           "echo foo\u2212bar",
		"Bash(echo hello)":                            "echo hello",
		"● Bash\necho hello":                          "echo hello",
		"  echo a\n  echo b":                          "echo a; echo b",
		"docker run\n  -it ubuntu":                    "docker run -it ubuntu",
		"cat <<< hello\necho next":                    "cat <<< hello; echo next",
		"echo a\ncat <<END-HERE\nx\nEND-HERE\necho b": "echo a; cat <<END-HERE\nx\nEND-HERE\necho b",
		"cat <<EOF\nhi":                               "cat <<EOF\nhi",
		"cat <<'END'\nx\nEND\necho y":                 "cat <<'END'\nx\nEND\necho y",
		"cat <<-END\n\tx\n\tEND\necho y":              "cat <<-END\n\tx\n\tEND\necho y",
		"python3 -c 'print(1)\nprint(2)'":             "python3 -c 'print(1)\nprint(2)'",
		"echo $(echo very-long-\npath)":               "echo $(echo very-long-path)",
		"1 │ echo a\n2 │ echo b":                      "echo a; echo b",
		"% echo hi":                                   "echo hi",
		"❯ echo hi":                                   "echo hi",
		"echo a\u200Bb":                               "echo ab",
		"if true\nthen\n  echo a\nelse\n  echo b\nfi": "if true; then echo a; else echo b; fi",
	}
	for src, want := range cases {
		got, err := Flatten(src)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Flatten(%q) = %q, want %q", src, got, want)
		}
	}
	ps2, err := Flatten("echo hello \\\n> world")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ps2, ">") {
		t.Fatalf("PS2 prompt leaked: %q", ps2)
	}
}

func TestFlattenBashAgrees(t *testing.T) {
	scripts := []string{
		"echo a\necho b",
		"echo hello \\\nworld",
		"echo foo\\\\\necho bar",
		"if true\nthen\n  echo hi\nfi",
		"printf '%s\\n' one\nprintf '%s\\n' two",
		"for x in a b\ndo\n  echo \"$x\"\ndone",
		"f() {\n  echo hi\n}\nf",
	}
	for _, src := range scripts {
		got, err := Flatten(src)
		if err != nil {
			t.Fatal(err)
		}
		bashN(t, got)
		orig := bashOut(t, src)
		flat := bashOut(t, got)
		if orig != flat {
			t.Fatalf("stdout mismatch\nsrc %q\nflat %q\norig %q\nflat out %q", src, got, orig, flat)
		}
	}
	grammar := []string{
		"cat <<< hello\necho next",
		"echo a\ncat <<END-HERE\nx\nEND-HERE\necho b",
		"python3 -c 'print(1)\nprint(2)'",
		"git commit -m \"$(cat <<'EOF'\nhello\nEOF\n)\"",
		"if true\nthen\n  echo a\nelse\n  echo b\nfi",
	}
	for _, src := range grammar {
		got, err := Flatten(src)
		if err != nil {
			t.Fatal(err)
		}
		bashN(t, got)
	}
}

func bashN(t *testing.T, script string) {
	t.Helper()
	cmd := exec.Command("bash", "-n", "-c", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bash -n %q: %v\n%s", script, err, out)
	}
}

func bashOut(t *testing.T, script string) string {
	t.Helper()
	cmd := exec.Command("bash", "-c", script)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("bash %q: %v", script, err)
	}
	return string(out)
}
