package internal

import (
	"strings"
	"testing"
)

func TestHTMLFromMarkdownTables(t *testing.T) {
	md := []byte(`---
title: Options
---

| Option | Default | Description |
| :--- | :---: | ---: |
| ` + "`WithHost`" + ` | ` + "`0.0.0.0`" + ` | Bind host |
| ` + "`WithPort`" + ` | ` + "`3000`" + ` | Bind port |
`)

	got := string(htmlFromMarkdown(md))

	for _, want := range []string{
		"<table>",
		"<thead>",
		"<tbody>",
		`<th style="text-align:left">Option</th>`,
		`<th style="text-align:center">Default</th>`,
		`<th style="text-align:right">Description</th>`,
		`<code>WithHost</code>`,
		`Bind host`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected rendered HTML to contain %q, got:\n%s", want, got)
		}
	}
}
