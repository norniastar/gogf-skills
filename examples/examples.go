// Package examples copies the runnable projects of gogf/examples into the
// skill's examples/ folder and renders their index.
package examples

import (
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/util/gconv"

	"gogf-skills/internal/markdown"
)

const (
	// notSkillReference in a README's front matter excludes the example.
	notSkillReference = "notSkillReference"
	// summaryRunes caps the per-entry description in the index.
	summaryRunes = 110
)

// skippedFiles are not copied: checksums carry no knowledge and only cost the
// agent context when it searches an example.
var skippedFiles = map[string]bool{"go.sum": true}

// Example is one example project shipped with the skill.
type Example struct {
	SrcDir       string // Absolute source directory.
	RelativePath string // Slash-separated directory inside examples/.
	Description  string // Front matter description of README.ZH.MD.
}

// Manager collects and saves examples.
type Manager struct {
	srcPath string // gogf/examples checkout.
	dstPath string // Output folder: <skill>/examples.
}

// New creates a Manager reading from examplesPath and writing into skillPath.
func New(examplesPath, skillPath string) *Manager {
	return &Manager{
		srcPath: filepath.Clean(examplesPath),
		dstPath: filepath.Join(skillPath, "examples"),
	}
}

// Collect returns every directory that has a Chinese README (README.ZH.MD)
// next to Go code or a go.mod, sorted by path.
func (m *Manager) Collect() ([]Example, error) {
	var list []Example
	err := filepath.WalkDir(m.srcPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != m.srcPath && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(p), ".md") || !strings.Contains(d.Name(), "ZH") {
			return nil
		}
		dir := filepath.Dir(p)
		ok, err := isExampleDir(dir)
		if err != nil || !ok {
			return err
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		fm, err := markdown.FrontMatter(string(content))
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		if gconv.Bool(fm[notSkillReference]) {
			return nil
		}
		rel, err := filepath.Rel(m.srcPath, dir)
		if err != nil {
			return err
		}
		list = append(list, Example{
			SrcDir:       dir,
			RelativePath: filepath.ToSlash(rel),
			Description:  markdown.FrontMatterString(fm, "description"),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", m.srcPath, err)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].RelativePath < list[j].RelativePath })
	return list, nil
}

// Dirs returns the RelativePath of every example.
func Dirs(list []Example) []string {
	dirs := make([]string, 0, len(list))
	for _, e := range list {
		dirs = append(dirs, e.RelativePath)
	}
	return dirs
}

// Save replaces the examples folder with copies of list.
func (m *Manager) Save(list []Example) error {
	if err := os.RemoveAll(m.dstPath); err != nil {
		return err
	}
	for _, e := range list {
		if err := copyDir(e.SrcDir, filepath.Join(m.dstPath, filepath.FromSlash(e.RelativePath))); err != nil {
			return fmt.Errorf("copy %s: %w", e.RelativePath, err)
		}
	}
	return nil
}

// IndexContent renders examples/README.MD, grouped by top-level folder. source
// names the gogf/examples revision the projects are from.
func (m *Manager) IndexContent(list []Example, source string) string {
	var (
		b    strings.Builder
		last string
	)
	fmt.Fprintf(&b, "# GoFrame 示例索引\n\n来源：gogf/examples %s。\n\n", source)
	b.WriteString("每个目录是一个完整、可运行的项目（含 README、配置与代码）。完整工程结构优先参考 `practices/`；集成某个中间件时打开对应目录即可。示例不附带 `go.sum`，要在本地运行时先执行 `go mod tidy`。\n")
	for _, e := range list {
		group, _, _ := strings.Cut(e.RelativePath, "/")
		if group != last {
			fmt.Fprintf(&b, "\n## %s\n\n", group)
			last = group
		}
		fmt.Fprintf(&b, "- [%s](%s)：%s\n", e.RelativePath, markdown.EscapePath(e.RelativePath), markdown.Summary(e.Description, summaryRunes))
	}
	return b.String()
}

func isExampleDir(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if entry.Name() == "go.mod" || path.Ext(entry.Name()) == ".go" {
			return true, nil
		}
	}
	return false, nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if skippedFiles[d.Name()] || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if filepath.Ext(p) == ".go" {
			return copyGoFile(p, target, info.Mode().Perm())
		}
		if strings.EqualFold(filepath.Ext(p), ".md") {
			return copyMarkdown(p, target, info.Mode().Perm())
		}
		return copyFile(p, target, info.Mode().Perm())
	})
}

// copyGoFile writes src gofmt-formatted, so examples match the formatting the
// skill asks the agent to keep. Files that do not parse are copied unchanged.
func copyGoFile(src, dst string, perm fs.FileMode) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if formatted, err := format.Source(content); err == nil {
		content = formatted
	}
	return os.WriteFile(dst, content, perm)
}

// copyMarkdown points links to a documentation site page of another example,
// "../name/name.md", at that example's directory: the page exists only there.
func copyMarkdown(src, dst string, perm fs.FileMode) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	text := markdown.RewriteLinks(string(content), func(target string) string {
		dir := path.Dir(target)
		if path.Base(target) != path.Base(dir)+".md" {
			return target
		}
		if info, err := os.Stat(filepath.Join(filepath.Dir(src), filepath.FromSlash(dir))); err != nil || !info.IsDir() {
			return target
		}
		return dir
	})
	return os.WriteFile(dst, []byte(text), perm)
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
