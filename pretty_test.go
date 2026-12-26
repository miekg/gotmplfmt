package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPretty(t *testing.T) {
	dir := "testdata"
	testFiles, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("Could not read %q: %s", dir, err)
	}
	for _, f := range testFiles {
		if f.IsDir() {
			continue
		}
		if filepath.Ext(f.Name()) != ".tmpl" {
			continue
		}
		prettyfile := dir + "/" + f.Name()[:len(f.Name())-4] + "pretty"
		if _, err := os.ReadFile(prettyfile); err != nil {
			continue
		}

		t.Run(f.Name(), func(t *testing.T) {
			buf, err := os.ReadFile(dir + "/" + f.Name())
			if err != nil {
				t.Errorf("Could not read %q: %s", dir+"/"+f.Name(), err)
			}

			prettyfile := dir + "/" + f.Name()[:len(f.Name())-4] + "pretty"
			prettybuf, _ := os.ReadFile(prettyfile) // checked above

			lexer := NewLexer(string(buf))
			tokens := lexer.Lex()
			b := &bytes.Buffer{}
			w := NewSuppressWriter(b)
			PrettyDumb(w, tokens)

			if diff := cmp.Diff(string(prettybuf), b.String()); diff != "" {
				t.Errorf("TestPretty (%s) mismatch (-want +got):\n%s", f.Name(), diff)
			}
		})
	}
}

// The content of <script> and <style> is kept as written, also when it holds a '<', for instance in a string.
func TestRawTagKeepsLessThan(t *testing.T) {
	for _, in := range []string{
		"<script>\nvar s = \"a<b\";\nif (x<y && z>w) {}\n</script>\n",
		"<script>\nvar s = \"<div>\";\n</script>\n",
		"<style>\na > b::after { content: \"<b>\" }\n</style>\n",
	} {
		b := &bytes.Buffer{}
		PrettyDumb(NewSuppressWriter(b), NewLexer(in).Lex())
		out := b.String()
		for _, line := range strings.Split(in, "\n") {
			if line != "" && !strings.Contains(out, line+"\n") {
				t.Errorf("line %q of %q was changed, got %q", line, in, out)
			}
		}
	}
}
