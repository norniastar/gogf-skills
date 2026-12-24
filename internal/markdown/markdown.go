// Package markdown holds the Markdown helpers shared by the reference and
// example generators: front matter parsing, Docusaurus/MDX clean-up and link
// rewriting.
package markdown

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/encoding/gyaml"
	"github.com/gogf/gf/v2/util/gconv"
)

var (
	frontMatterRe  = regexp.MustCompile(`^---\r?\n([\s\S]+?)\r?\n---\r?\n?`)
	imageRe        = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	themeImportRe  = regexp.MustCompile(`(?m)^import \w+ from '@theme/[^']+';[ \t]*\r?\n?`)
	tabItemOpenRe  = regexp.MustCompile(`^\s*<TabItem\b[^>]*\blabel="([^"]*)"[^>]*>\s*$`)
	tabTagRe       = regexp.MustCompile(`^\s*</?(Tabs|TabItem)\b[^>]*>\s*$`)
	admonitionOpen = regexp.MustCompile(`^:::\s*(\w+)\s*(.*)$`)
	blankLinesRe   = regexp.MustCompile(`\n{3,}`)
	emptyHeadingRe = regexp.MustCompile(`(?m)^#{1,6}[ \t]*$`)
	// fenceAtEndRe matches a code line whose closing fence was written at the
	// end of the line, e.g. "  </p> ```", which leaves the fence open.
	fenceAtEndRe    = regexp.MustCompile("^((?:> ?)*)(.*\\S)\\s*```\\s*$")
	inlineLinkRe    = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)\)`)
	codeSpanRe      = regexp.MustCompile("`+[^`]*`+")
	admonitionTitle = map[string]string{
		"tip":     "提示",
		"info":    "说明",
		"note":    "注意",
		"warning": "警告",
		"caution": "警告",
		"danger":  "危险",
	}
)

// FrontMatter parses the YAML front matter at the top of content.
// It returns an empty map when content has no front matter.
func FrontMatter(content string) (map[string]any, error) {
	match := frontMatterRe.FindStringSubmatch(strings.TrimLeft(content, " \t\r\n"))
	if len(match) < 2 {
		return map[string]any{}, nil
	}
	result, err := gyaml.Decode([]byte(match[1]))
	if err != nil {
		return nil, fmt.Errorf("decode front matter: %w", err)
	}
	return result, nil
}

// FrontMatterString returns the string value of key in front matter fm.
func FrontMatterString(fm map[string]any, key string) string {
	return strings.TrimSpace(gconv.String(fm[key]))
}

// Body strips the front matter and the Docusaurus-only syntax that an agent
// cannot use (images, MDX imports, <Tabs>, :::admonitions) from content.
// Admonitions become plain Markdown blockquotes so their text is kept.
func Body(content string) string {
	body := frontMatterRe.ReplaceAllString(strings.TrimLeft(content, " \t\r\n"), "")
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = imageRe.ReplaceAllString(body, "")
	body = themeImportRe.ReplaceAllString(body, "")
	body = strings.ReplaceAll(body, "<DocCardList />", "")
	body = Decoration(body)
	body = convertBlocks(body)
	body = emptyHeadingRe.ReplaceAllString(body, "")
	body = blankLinesRe.ReplaceAllString(body, "\n\n")
	return strings.TrimSpace(body)
}

// convertBlocks rewrites <Tabs>/<TabItem> wrappers and :::admonition blocks
// line by line, leaving fenced code untouched.
func convertBlocks(body string) string {
	var (
		lines        = strings.Split(body, "\n")
		out          = make([]string, 0, len(lines))
		inFence      bool
		inAdmonition bool
	)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if inFence {
			if m := fenceAtEndRe.FindStringSubmatch(line); m != nil && !strings.HasPrefix(strings.TrimSpace(strings.TrimLeft(line, "> ")), "```") {
				out = append(out, prefix(inAdmonition)+m[1]+m[2])
				line, trimmed = m[1]+"```", "```"
			}
		}
		if strings.HasPrefix(strings.TrimLeft(trimmed, "> "), "```") {
			inFence = !inFence
		}
		if !inFence {
			if m := tabItemOpenRe.FindStringSubmatch(line); m != nil {
				out = append(out, prefix(inAdmonition)+"**"+m[1]+"**")
				continue
			}
			if tabTagRe.MatchString(line) {
				continue
			}
			if !inAdmonition {
				if m := admonitionOpen.FindStringSubmatch(trimmed); m != nil {
					inAdmonition = true
					label := admonitionTitle[strings.ToLower(m[1])]
					if label == "" {
						label = m[1]
					}
					if title := strings.TrimSpace(m[2]); title != "" && title != label {
						label += "：" + title
					}
					out = append(out, "", "> **"+label+"**", ">")
					continue
				}
			} else if trimmed == ":::" {
				// A blank line ends the blockquote; without it the next
				// paragraph would be read as part of the quote.
				inAdmonition = false
				out = append(out, "")
				continue
			}
		}
		if inAdmonition {
			if trimmed == "" {
				out = append(out, ">")
			} else {
				out = append(out, "> "+line)
			}
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// Decoration removes the site's emphasis emoji, which only cost the agent
// tokens: "代码生成-gen(🔥重点🔥)" becomes "代码生成-gen".
func Decoration(s string) string {
	s = strings.ReplaceAll(s, "(🔥重点🔥)", "")
	return strings.ReplaceAll(s, "🔥", "")
}

func prefix(inAdmonition bool) string {
	if inAdmonition {
		return "> "
	}
	return ""
}

// RewriteLinks calls resolve for every inline Markdown link outside code and
// replaces the link with the returned target. When resolve returns an empty
// target the link is replaced by its plain text.
func RewriteLinks(body string, resolve func(target string) string) string {
	var (
		lines   = strings.Split(body, "\n")
		inFence bool
	)
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(strings.TrimLeft(line, "> ")), "```") {
			inFence = !inFence
			continue
		}
		if inFence || !strings.Contains(line, "](") {
			continue
		}
		lines[i] = rewriteLine(line, resolve)
	}
	return strings.Join(lines, "\n")
}

// rewriteLine rewrites the links of one line. A match that starts inside a
// code span is Go generics, such as `New[T](limit)`, and stays as it is.
func rewriteLine(line string, resolve func(target string) string) string {
	var (
		b     strings.Builder
		last  int
		spans = codeSpanRe.FindAllStringIndex(line, -1)
	)
	for _, m := range inlineLinkRe.FindAllStringSubmatchIndex(line, -1) {
		if inSpan(spans, m[0]) {
			continue
		}
		label, target := line[m[2]:m[3]], resolve(line[m[4]:m[5]])
		b.WriteString(line[last:m[0]])
		if target == "" {
			b.WriteString(label)
		} else {
			b.WriteString("[" + label + "](" + target + ")")
		}
		last = m[1]
	}
	return b.String() + line[last:]
}

func inSpan(spans [][]int, pos int) bool {
	for _, s := range spans {
		if s[0] <= pos && pos < s[1] {
			return true
		}
	}
	return false
}

// Summary returns the first sentence of text, cut to at most maxRunes runes.
func Summary(text string, maxRunes int) string {
	text = strings.Join(strings.Fields(text), " ")
	text = strings.ReplaceAll(text, "|", "/")
	if i := strings.Index(text, "。"); i > 0 {
		text = text[:i+len("。")]
	}
	if utf8.RuneCountInString(text) <= maxRunes {
		return text
	}
	return string([]rune(text)[:maxRunes]) + "…"
}

// EscapePath percent-encodes the characters that break Markdown link targets.
func EscapePath(p string) string {
	return strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29").Replace(p)
}
