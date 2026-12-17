package main

import (
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gogf-skills/internal/markdown"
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

var linkRe = regexp.MustCompile(`\]\(([^)\s]+)\)`)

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
