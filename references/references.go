// Package references turns the gf-site documentation into the skill's
// references/ folder and its indexes.
package references

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/util/gconv"

	"gogf-skills/internal/markdown"
)

const (
	// notSkillReference in a document's front matter excludes it from the skill.
	notSkillReference = "notSkillReference"
	// Pages shorter than this are navigation stubs, not reference material.
	minBodyBytes = 200
	minBodyLines = 10
	// siteURL is where documents that are not shipped with the skill live.
	siteURL = "https://goframe.org"
	// summaryRunes caps the per-entry description in the index.
	summaryRunes = 90
	// IndexName is the file name of every index inside references/.
	IndexName = "README.MD"
)

// legacyExampleModule is the old in-repo example module; its packages moved to
// gogf/examples, so code that imports them does not compile as written.
const (
	legacyExampleModule = "github.com/gogf/gf/example/"
	legacyExampleNote   = "> **说明**：本文代码引用的 `github.com/gogf/gf/example/...` 包来自已迁移的旧示例模块，照抄无法编译。请替换为当前项目模块下的对应包（如 `<module>/api/...`、`<module>/internal/controller/...`）；可运行的完整代码见 `examples/` 目录。"
)

// topicOrder lists the topics in the order a developer usually needs them;
// topics not listed here follow in name order.
var topicOrder = []string{
	"快速开始", "项目脚手架", "框架设计", "开发工具", "核心组件/数据库ORM", "核心组件",
	"WEB服务开发", "微服务开发", "服务可观测性", "组件列表", "项目部署",
}

// splitTopics are the nested folders that are topics of their own. Every other
// topic is a top-level folder. Split a folder when its index outgrows the size
// that TestReferenceIndexes allows.
var splitTopics = []string{"核心组件/数据库ORM"}

// Reference is one document copied into the skill.
type Reference struct {
	SrcPath      string // Absolute path of the source document.
	RelativePath string // Slash-separated path inside references/.
	Title        string // Front matter title.
	Description  string // Front matter description.
	Body         string // Cleaned Markdown body, links not yet rewritten.
}

// Manager collects, rewrites and saves references.
type Manager struct {
	docsPath       string            // gf-site docs root, the parent of the folders given to Collect.
	referencesPath string            // Output folder: <skill>/references.
	examplesPath   string            // Output folder: <skill>/examples.
	slugs          map[string]string // Source path -> site slug, for every scanned document.
	included       map[string]string // Source path -> RelativePath, for shipped documents.
	exampleDirs    map[string]bool   // Slash-separated example dirs shipped with the skill.
	unresolved     []string          // "file: target" of links dropped because their target is unknown.
}

// New creates a Manager reading from docsPath and writing into skillPath.
func New(docsPath, skillPath string) *Manager {
	return &Manager{
		docsPath:       filepath.Clean(docsPath),
		referencesPath: filepath.Join(skillPath, "references"),
		examplesPath:   filepath.Join(skillPath, "examples"),
		slugs:          map[string]string{},
		included:       map[string]string{},
	}
}

// Collect scans the given folders under the docs root and returns the
// documents worth shipping, sorted by path.
func (m *Manager) Collect(folders ...string) ([]Reference, error) {
	var refs []Reference
	for _, folder := range folders {
		root := filepath.Join(m.docsPath, folder)
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".md") {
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
			if slug := markdown.FrontMatterString(fm, "slug"); slug != "" {
				m.slugs[p] = slug
			}
			body := markdown.Body(string(content))
			if gconv.Bool(fm[notSkillReference]) ||
				len(body) < minBodyBytes || strings.Count(body, "\n") <= minBodyLines {
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			ref := Reference{
				SrcPath:      p,
				RelativePath: filepath.ToSlash(rel),
				Title:        markdown.FrontMatterString(fm, "title"),
				Description:  markdown.FrontMatterString(fm, "description"),
				Body:         body,
			}
			if ref.Title == "" {
				ref.Title = strings.TrimSuffix(path.Base(ref.RelativePath), path.Ext(ref.RelativePath))
			}
			refs = append(refs, ref)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("scan %s: %w", root, err)
		}
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].RelativePath < refs[j].RelativePath })
	for i, ref := range refs {
		// docs/ and quick/ are merged into one folder; refuse to overwrite.
		if i > 0 && refs[i-1].RelativePath == ref.RelativePath {
			return nil, fmt.Errorf("%s and %s both map to references/%s", refs[i-1].SrcPath, ref.SrcPath, ref.RelativePath)
		}
		m.included[ref.SrcPath] = ref.RelativePath
	}
	return refs, nil
}

// Save replaces the references folder with refs. exampleDirs lists the example
// folders shipped with the skill so links to them stay local.
func (m *Manager) Save(refs []Reference, exampleDirs []string) error {
	m.exampleDirs = map[string]bool{}
	for _, dir := range exampleDirs {
		m.exampleDirs[dir] = true
	}
	if err := os.RemoveAll(m.referencesPath); err != nil {
		return err
	}
	for _, ref := range refs {
		var (
			dst  = filepath.Join(m.referencesPath, filepath.FromSlash(ref.RelativePath))
			body = markdown.RewriteLinks(ref.Body, func(target string) string {
				return m.resolveLink(ref, target)
			})
			content = m.header(ref, body) + body + "\n"
		)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Unresolved lists the links Save turned into plain text as "file: target".
func (m *Manager) Unresolved() []string { return m.unresolved }

// header gives every document a title and its one-paragraph summary, which the
// site rendered from front matter and the copied body no longer has.
func (m *Manager) header(ref Reference, body string) string {
	if strings.HasPrefix(body, "# ") {
		return ""
	}
	h := "# " + strings.TrimSpace(markdown.Decoration(ref.Title)) + "\n\n"
	if ref.Description != "" {
		h += "> " + strings.Join(strings.Fields(ref.Description), " ") + "\n\n"
	}
	if strings.Contains(body, legacyExampleModule) {
		h += legacyExampleNote + "\n\n"
	}
	return h
}

// resolveLink maps a link written for the documentation site to a target that
// works inside the skill: a relative path to a shipped reference or example,
// a goframe.org URL, or "" to keep only the link text.
func (m *Manager) resolveLink(ref Reference, target string) string {
	if strings.HasPrefix(target, "#") || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
		return target
	}
	p, anchor, _ := strings.Cut(target, "#")
	if anchor != "" {
		anchor = "#" + anchor
	}
	if unescaped, err := url.PathUnescape(p); err == nil {
		p = unescaped
	}
	fromDir := path.Dir(path.Join("references", ref.RelativePath))
	if strings.HasPrefix(p, "/") {
		if dir := strings.Trim(strings.TrimPrefix(p, "/examples/"), "/"); strings.HasPrefix(p, "/examples/") && m.exampleDirs[dir] {
			return relLink(fromDir, path.Join("examples", dir), anchor)
		}
		return siteURL + markdown.EscapePath(p) + anchor
	}
	abs := filepath.Clean(filepath.Join(filepath.Dir(ref.SrcPath), filepath.FromSlash(p)))
	if rel, ok := m.included[abs]; ok {
		return relLink(fromDir, path.Join("references", rel), anchor)
	}
	if rel, err := filepath.Rel(filepath.Join(m.docsPath, "examples"), abs); err == nil && !strings.HasPrefix(rel, "..") {
		for dir := filepath.ToSlash(rel); dir != "." && dir != "/"; dir = path.Dir(dir) {
			if m.exampleDirs[dir] {
				return relLink(fromDir, path.Join("examples", dir), anchor)
			}
		}
	}
	if slug, ok := m.slugs[abs]; ok {
		return siteURL + markdown.EscapePath(slug) + anchor
	}
	m.unresolved = append(m.unresolved, ref.RelativePath+": "+target)
	return ""
}

func relLink(fromDir, to, anchor string) string {
	rel, err := filepath.Rel(filepath.FromSlash(fromDir), filepath.FromSlash(to))
	if err != nil {
		return ""
	}
	return markdown.EscapePath(filepath.ToSlash(rel)) + anchor
}

// Indexes renders the indexes, keyed by their path inside references/: the
// README.MD at the top lists the topics, and the one in each topic folder has a
// line per document. source names the gf-site revision the documents are from.
func (m *Manager) Indexes(refs []Reference, source string) map[string]string {
	var (
		indexes = map[string]string{}
		topics  = map[string][]Reference{}
		b       strings.Builder
	)
	for _, ref := range refs {
		topic := topicOf(ref.RelativePath)
		topics[topic] = append(topics[topic], ref)
	}
	fmt.Fprintf(&b, "# GoFrame 文档索引\n\n来源：gogf/gf-site %s。每个主题一份索引，索引中每行一篇文档：链接 + 一句话摘要。\n\n", source)
	for _, topic := range orderedTopics(topics) {
		file := path.Join(topic, IndexName)
		fmt.Fprintf(&b, "- [%s](%s)：%d 篇\n", topic, markdown.EscapePath(file), len(topics[topic]))
		indexes[file] = topicIndex(topic, topics[topic])
	}
	for _, ref := range topics[""] {
		b.WriteString(entry("", ref))
	}
	indexes[IndexName] = b.String()
	return indexes
}

// topicIndex renders the index of one topic, with a section per sub-folder.
func topicIndex(topic string, refs []Reference) string {
	var (
		b        strings.Builder
		names    []string
		sections = map[string][]Reference{}
	)
	for _, ref := range refs {
		name, _, found := strings.Cut(strings.TrimPrefix(ref.RelativePath, topic+"/"), "/")
		if !found {
			name = ""
		} else if sections[name] == nil {
			names = append(names, name)
		}
		sections[name] = append(sections[name], ref)
	}
	fmt.Fprintf(&b, "# %s\n\n", topic)
	if len(names) > 0 {
		fmt.Fprintf(&b, "分组：%s。\n\n", strings.Join(names, "、"))
	}
	for _, split := range splitTopics {
		if rel, ok := strings.CutPrefix(split, topic+"/"); ok {
			fmt.Fprintf(&b, "%s 单独索引：[%s](%s)。\n\n", rel, rel, markdown.EscapePath(path.Join(rel, IndexName)))
		}
	}
	for _, ref := range sections[""] {
		b.WriteString(entry(topic, ref))
	}
	for _, name := range names {
		fmt.Fprintf(&b, "\n## %s\n\n", name)
		for _, ref := range sections[name] {
			b.WriteString(entry(topic, ref))
		}
	}
	return strings.ReplaceAll(b.String(), "\n\n\n", "\n\n")
}

// entry renders one index line, linked relative to the topic's folder.
func entry(topic string, ref Reference) string {
	var (
		name = strings.TrimSuffix(path.Base(ref.RelativePath), path.Ext(ref.RelativePath))
		link = ref.RelativePath
	)
	if topic != "" {
		link = strings.TrimPrefix(link, topic+"/")
	}
	return fmt.Sprintf("- [%s](%s)：%s\n", name, markdown.EscapePath(link), markdown.Summary(ref.Description, summaryRunes))
}

// topicOf returns the topic folder of a document, or "" for a document that
// lies directly in references/.
func topicOf(relativePath string) string {
	for _, split := range splitTopics {
		if strings.HasPrefix(relativePath, split+"/") {
			return split
		}
	}
	topic, _, found := strings.Cut(relativePath, "/")
	if !found {
		return ""
	}
	return topic
}

func orderedTopics(topics map[string][]Reference) []string {
	var (
		seen   = map[string]bool{"": true}
		result []string
		rest   []string
	)
	for _, topic := range topicOrder {
		if _, ok := topics[topic]; ok {
			result = append(result, topic)
			seen[topic] = true
		}
	}
	for topic := range topics {
		if !seen[topic] {
			rest = append(rest, topic)
		}
	}
	sort.Strings(rest)
	return append(result, rest...)
}
