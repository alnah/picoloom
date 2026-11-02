package pipeline

import (
	"context"
	"strings"
	"testing"
)

func FuzzGoldmarkConverterToHTML(f *testing.F) {
	seeds := []string{
		"# Heading\n\nParagraph with **bold** and *italic* text.",
		"| A | B |\n|---|---|\n| 1 | 2 |",
		"- [x] Done\n- [ ] Todo\n\nhttps://example.com",
		"Text[^1]\n\n[^1]: Footnote content",
		"```go\nfunc main() { println(\"hello\") }\n```",
		"<script>alert('xss')</script>",
		"[broken link](\n\n![image](../logo.png)",
		"# 日本語\n\nBonjour le monde\n\n> Citation",
		"> [!NOTE]\n> Body.",
		"> [!TIP] Title\n> More.",
		"> [!CAUTION] <script>alert(1)</script>\n> Body.",
		"::: tip\nBody.\n:::",
		":::: note\n::: tip\nNested.\n:::\n::::",
		"::: bogus\nBody.\n:::",
		"::: error\nBody.\n:::",
		"::: error Custom title\nBody.\n:::",
		"::: title\nBody.\n:::",
		"::: 123\nBody.",
		":::note\nBody.",
		"> [!ERROR]\n> Custom.",
		"> [!ERROR] Custom title\n> Body.",
		"> [!1BAD]\n> Body.",
		"> [!<script>]\n> Body.",
		"> > [!NOTE]\n> > Inner.",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	converter := NewGoldmarkConverter()
	f.Fuzz(func(t *testing.T, markdown string) {
		if len(markdown) > 16*1024 {
			t.Skip("keep fuzz case small")
		}

		got, err := converter.ToHTML(context.Background(), markdown)
		if err != nil {
			t.Fatalf("ToHTML(ctx, markdown) error = %v", err)
		}
		for _, want := range []string{"<!DOCTYPE html>", "<html>", "<body>", "</html>"} {
			if !strings.Contains(got, want) {
				t.Fatalf("ToHTML(ctx, markdown) missing wrapper %q; got: %q", want, got)
			}
		}
	})
}
