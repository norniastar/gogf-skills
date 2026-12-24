package markdown

import "testing"

func TestBody(t *testing.T) {
	in := "---\ntitle: 'T'\ndescription: 'D'\n---\nimport Tabs from '@theme/Tabs';\n" +
		"intro ![img](a.png)\n:::warning 废弃提示\nold API\n```go\n:::\n```\n:::\nnext\n" +
		"<Tabs>\n    <TabItem value=\"a\" label=\"Array\">\nbody\n    </TabItem>\n</Tabs>\n<DocCardList />"
	want := "intro \n\n> **警告：废弃提示**\n>\n> old API\n> ```go\n> :::\n> ```\n\nnext\n**Array**\nbody"
	if got := Body(in); got != want {
		t.Errorf("Body() =\n%q\nwant\n%q", got, want)
	}
}

func TestRewriteLinks(t *testing.T) {
	in := "see [a](x.md) and [b](gone.md)\n```\n[c](x.md)\n```"
	got := RewriteLinks(in, func(target string) string {
		if target == "x.md" {
			return "y.md"
		}
		return ""
	})
	if want := "see [a](y.md) and b\n```\n[c](x.md)\n```"; got != want {
		t.Errorf("RewriteLinks() = %q, want %q", got, want)
	}
}

func TestRewriteLinksSkipsCodeSpans(t *testing.T) {
	in := "call `New[T](limit)`, see [`New`](x.md)"
	got := RewriteLinks(in, func(string) string { return "y.md" })
	if want := "call `New[T](limit)`, see [`New`](y.md)"; got != want {
		t.Errorf("RewriteLinks() = %q, want %q", got, want)
	}
}

func TestSummary(t *testing.T) {
	if got := Summary("第一句。第二句。", 50); got != "第一句。" {
		t.Errorf("Summary() = %q", got)
	}
	if got := Summary("一二三四五", 3); got != "一二三…" {
		t.Errorf("Summary() = %q", got)
	}
	if got := Summary("a | b", 10); got != "a / b" {
		t.Errorf("Summary() = %q", got)
	}
}

func TestBodyRepairsUpstreamQuirks(t *testing.T) {
	in := "## 注意事项🔥\n\n#### \n\n> ```yaml\n> msg: |\n>   </p> ```\n\nafter\n:::tip\ninside\n:::"
	want := "## 注意事项\n\n> ```yaml\n> msg: |\n>   </p>\n> ```\n\nafter\n\n> **提示**\n>\n> inside"
	if got := Body(in); got != want {
		t.Errorf("Body() =\n%q\nwant\n%q", got, want)
	}
}

func TestDecoration(t *testing.T) {
	if got := Decoration("代码生成-gen(🔥重点🔥)"); got != "代码生成-gen" {
		t.Errorf("Decoration() = %q", got)
	}
}
