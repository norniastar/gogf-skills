package main

import (
	"bytes"
	"go/format"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gogf-skills/internal/markdown"
	"gogf-skills/references"
)

const testSkillPath = "skills/goframe-v2"

// TestSkillFrontMatter checks the fields agents use to decide whether to load
// the skill.
func TestSkillFrontMatter(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(testSkillPath, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	fm, err := markdown.FrontMatter(string(content))
	if err != nil {
		t.Fatal(err)
	}
	if name := markdown.FrontMatterString(fm, "name"); name != filepath.Base(testSkillPath) {
		t.Errorf("name = %q, want %q", name, filepath.Base(testSkillPath))
	}
	desc := markdown.FrontMatterString(fm, "description")
	if desc == "" || len(desc) > 1024 || strings.ContainsAny(desc, "<>") {
		t.Errorf("description must be 1-1024 characters without < or >, got %d characters", len(desc))
	}
	if lines := strings.Count(string(content), "\n"); lines > 500 {
		t.Errorf("SKILL.md has %d lines; keep it under 500 and move detail into references", lines)
	}
}

// TestSkillMatchesTemplate catches edits made to the generated SKILL.md
// instead of SKILL.tpl.md.
func TestSkillMatchesTemplate(t *testing.T) {
	tpl, err := os.ReadFile("SKILL.tpl.md")
	if err != nil {
		t.Fatal(err)
	}
	skill, err := os.ReadFile(filepath.Join(testSkillPath, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.ReplaceAll(string(tpl), "{{SKILL_NAME}}", filepath.Base(testSkillPath)); string(skill) != want {
		t.Error("SKILL.md differs from SKILL.tpl.md: edit the template and run `make skills`")
	}
}

var (
	linkRe     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	codeSpanRe = regexp.MustCompile("`+[^`]*`+")
)

// TestRelativeLinks checks that every relative link in the skill's Markdown
// points to a file or directory that is shipped with the skill.
func TestRelativeLinks(t *testing.T) {
	err := filepath.WalkDir(testSkillPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".md") {
			return err
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var inFence bool
		for i, line := range strings.Split(string(content), "\n") {
			if strings.HasPrefix(strings.TrimSpace(strings.TrimLeft(line, "> ")), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			// Go generics in a code span, `New[T](limit)`, look like a link.
			line = codeSpanRe.ReplaceAllString(line, "")
			for _, m := range linkRe.FindAllStringSubmatch(line, -1) {
				target := m[1]
				if strings.HasPrefix(target, "#") || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
					continue
				}
				target, _, _ = strings.Cut(target, "#")
				if unescaped, err := url.PathUnescape(target); err == nil {
					target = unescaped
				}
				if _, err := os.Stat(filepath.Join(filepath.Dir(p), filepath.FromSlash(target))); err != nil {
					t.Errorf("%s:%d: broken link %q", p, i+1, m[1])
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// maxIndexBytes keeps an index readable in one call: agents' file tools cut a
// read at about 25,000 tokens, which is close to 60 KB of these indexes.
const maxIndexBytes = 48 << 10

// TestReferenceIndexes checks that the indexes list every document exactly
// once, that none is too long to read in one call, and that SKILL.md links to
// each topic index.
func TestReferenceIndexes(t *testing.T) {
	var (
		root   = filepath.Join(testSkillPath, "references")
		docs   []string
		topics []string
		listed = map[string]int{}
	)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if d.Name() != references.IndexName {
			docs = append(docs, p)
			return nil
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if len(content) > maxIndexBytes {
			t.Errorf("%s: %d bytes, want at most %d: add a sub-folder to splitTopics", p, len(content), maxIndexBytes)
		}
		if filepath.Dir(p) != root {
			topics = append(topics, p)
		}
		for _, target := range linkTargets(t, p, string(content)) {
			listed[target]++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) == 0 {
		t.Fatal("no topic indexes found")
	}
	for _, doc := range docs {
		if listed[doc] != 1 {
			t.Errorf("%s: listed %d times in the indexes, want once", doc, listed[doc])
		}
	}
	skillFile := filepath.Join(testSkillPath, "SKILL.md")
	skill, err := os.ReadFile(skillFile)
	if err != nil {
		t.Fatal(err)
	}
	targets := linkTargets(t, skillFile, string(skill))
	for _, topic := range topics {
		if !slices.Contains(targets, topic) {
			t.Errorf("SKILL.tpl.md does not link to %s", topic)
		}
	}
}

// linkTargets returns the links in content as paths, resolved against file.
func linkTargets(t *testing.T, file, content string) []string {
	t.Helper()
	var targets []string
	for _, m := range linkRe.FindAllStringSubmatch(content, -1) {
		target, err := url.PathUnescape(m[1])
		if err != nil {
			t.Errorf("%s: link %q: %v", file, m[1], err)
			continue
		}
		targets = append(targets, filepath.Join(filepath.Dir(file), filepath.FromSlash(target)))
	}
	return targets
}

var (
	mdxLeftoverRe  = regexp.MustCompile(`(?m)^:::|</?(Tabs|TabItem|DocCardList)\b|^import \w+ from '@theme/`)
	emptyHeadingRe = regexp.MustCompile(`(?m)^#{1,6}[ \t]*$`)
)

// TestReferenceHygiene checks every reference document for the site-only
// syntax and formatting faults that mislead an agent reading raw Markdown.
func TestReferenceHygiene(t *testing.T) {
	var count int
	err := filepath.WalkDir(filepath.Join(testSkillPath, "references"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "README.MD" || !strings.EqualFold(filepath.Ext(p), ".md") {
			return err
		}
		count++
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		text := string(content)
		if !strings.HasPrefix(text, "# ") {
			t.Errorf("%s: does not start with a title", p)
		}
		var fences int
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(strings.TrimLeft(line, "> ")), "```") {
				fences++
			}
		}
		if fences%2 != 0 {
			t.Errorf("%s: unbalanced code fences", p)
		}
		prose := regexp.MustCompile("(?s)```.*?```").ReplaceAllString(text, "")
		if m := mdxLeftoverRe.FindString(prose); m != "" {
			t.Errorf("%s: Docusaurus/MDX syntax left: %q", p, m)
		}
		if emptyHeadingRe.MatchString(prose) {
			t.Errorf("%s: empty heading", p)
		}
		if strings.Contains(text, "🔥") {
			t.Errorf("%s: decoration emoji left", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no reference documents found")
	}
}

// TestExamplesFormatted checks that every example Go file is gofmt-clean, as
// the skill tells the agent its own code must be.
func TestExamplesFormatted(t *testing.T) {
	err := filepath.WalkDir(filepath.Join(testSkillPath, "examples"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".go" {
			return err
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		formatted, err := format.Source(content)
		if err != nil {
			t.Errorf("%s: %v", p, err)
		} else if !bytes.Equal(content, formatted) {
			t.Errorf("%s: not gofmt-formatted", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
