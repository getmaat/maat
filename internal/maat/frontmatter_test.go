package maat

import (
	"reflect"
	"strings"
	"testing"
)

func TestFrontmatterLineEndings(t *testing.T) {
	cases := []struct {
		name, text, body string
	}{
		{"LF", "---\ntitle: T\nstatus: current\n---\n\n# Heading\nText\n", "# Heading\nText\n"},
		{"CRLF", "---\r\ntitle: T\r\nstatus: current\r\n---\r\n\r\n# Heading\r\nText\r\n", "# Heading\r\nText\r\n"},
		{"CRLF without blank line", "---\r\ntitle: T\r\nstatus: current\r\n---\r\n# Heading\r\n", "# Heading\r\n"},
		{"CRLF with BOM and two blank lines", "\ufeff---\r\ntitle: T\r\nstatus: current\r\n---\r\n\r\n\r\n# Heading\r\n", "\r\n# Heading\r\n"},
		{"mixed blank line endings", "---\r\ntitle: T\nstatus: current\r\n---\r\n\r\n\n# Heading\n", "\n# Heading\n"},
		{"mixed endings", "---\n\ntitle: T\r\nstatus: current\n---\r\n\n\r\n# Heading\r\n", "\r\n# Heading\r\n"},
		{"closing fence at EOF", "---\r\ntitle: T\r\nstatus: current\r\n---", ""},
	}
	want := map[string]any{"title": "T", "status": "current"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			meta, body, err := fmSplit(tc.text)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(meta, want) || body != tc.body {
				t.Errorf("got metadata %#v and body %q, want %#v and %q", meta, body, want, tc.body)
			}
		})
	}
}

func TestFrontmatterCRLFDoesNotHideMalformedFence(t *testing.T) {
	_, _, err := fmSplit("---\r\ntitle: T\r\nstatus: current\r\n")
	if _, ok := err.(*FrontMatterError); !ok {
		t.Fatalf("expected FrontMatterError, got %v", err)
	}
}

func TestFrontmatterOrdinaryCRLFMarkdownUnchanged(t *testing.T) {
	text := "# Heading\r\n\r\n---\r\nText\r\n"
	meta, body, err := fmSplit(text)
	if err != nil || len(meta) != 0 || body != text {
		t.Fatalf("ordinary Markdown changed: metadata %#v, body %q, error %v", meta, body, err)
	}
}

func TestCheckCRLFFrontmatter(t *testing.T) {
	root := initRepo(t)
	const rel = "docs/guides/line-endings.md"
	const lf = "---\ntitle: Example title\nstatus: current\nsummary: A documented example.\n---\n\n# Heading\n\nExample body.\n"
	writeFile(t, root, rel, lf)
	if out, stderr, code := run(t, "sync", root); code != 0 {
		t.Fatalf("sync LF: exit %d: %s%s", code, out, stderr)
	}
	if out, stderr, code := run(t, "check", root); code != 0 {
		t.Fatalf("check LF: exit %d: %s%s", code, out, stderr)
	}
	index := readFile(t, root, "docs/llms.txt")
	crlf := strings.ReplaceAll(lf, "\n", "\r\n")
	writeFile(t, root, rel, crlf)
	if out, stderr, code := run(t, "check", root); code != 0 {
		t.Fatalf("check CRLF: exit %d: %s%s", code, out, stderr)
	}
	if out, stderr, code := run(t, "sync", root); code != 0 {
		t.Fatalf("sync CRLF: exit %d: %s%s", code, out, stderr)
	}
	if readFile(t, root, rel) != crlf {
		t.Fatal("sync rewrote the source document")
	}
	if readFile(t, root, "docs/llms.txt") != index {
		t.Fatal("changing only line endings changed the generated index")
	}
}
