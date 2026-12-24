// Command main regenerates skills/<name> from a gf-site checkout (docs) and a
// gogf/examples checkout (examples):
//
//	go run . -docs ../gf-site/docs -examples ../examples
//
// It rewrites SKILL.md from SKILL.tpl.md and replaces the references/ and
// examples/ folders together with their README.MD indexes, which record the
// upstream commits they were generated from.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gogf-skills/examples"
	"gogf-skills/references"
)

// docFolders are the gf-site folders, relative to -docs, that become references.
var docFolders = []string{"docs", "quick"}

func main() {
	var (
		docsPath     = flag.String("docs", envOr("GF_DOCS_PATH", "../gf-site/docs"), "gf-site docs directory (contains docs/ and quick/); env GF_DOCS_PATH")
		examplesPath = flag.String("examples", envOr("GF_EXAMPLES_PATH", "../examples"), "gogf/examples checkout; env GF_EXAMPLES_PATH")
		skillsPath   = flag.String("out", "skills", "skills output directory")
		skillName    = flag.String("name", "goframe-v2", "skill name, also the output sub-directory")
		tplPath      = flag.String("tpl", "SKILL.tpl.md", "SKILL.md template")
	)
	flag.Parse()
	if err := run(*docsPath, *examplesPath, filepath.Join(*skillsPath, *skillName), *skillName, *tplPath); err != nil {
		log.Fatal(err)
	}
}

func run(docsPath, examplesPath, skillPath, skillName, tplPath string) error {
	for _, p := range []string{docsPath, examplesPath, tplPath} {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("required input missing: %w", err)
		}
	}
	tpl, err := os.ReadFile(tplPath)
	if err != nil {
		return err
	}
	docsRevision, err := gitRevision(docsPath)
	if err != nil {
		return err
	}
	examplesRevision, err := gitRevision(examplesPath)
	if err != nil {
		return err
	}

	var (
		refsManager     = references.New(docsPath, skillPath)
		examplesManager = examples.New(examplesPath, skillPath)
	)
	exampleList, err := examplesManager.Collect()
	if err != nil {
		return err
	}
	refs, err := refsManager.Collect(docFolders...)
	if err != nil {
		return err
	}
	if err = examplesManager.Save(exampleList); err != nil {
		return err
	}
	if err = refsManager.Save(refs, examples.Dirs(exampleList)); err != nil {
		return err
	}

	files := map[string]string{
		"SKILL.md":                             strings.ReplaceAll(string(tpl), "{{SKILL_NAME}}", skillName),
		filepath.Join("examples", "README.MD"): examplesManager.IndexContent(exampleList, examplesRevision),
	}
	for name, content := range refsManager.Indexes(refs, docsRevision) {
		files[filepath.Join("references", filepath.FromSlash(name))] = content
	}
	for name, content := range files {
		if err = os.WriteFile(filepath.Join(skillPath, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("references: %d, examples: %d\n", len(refs), len(exampleList))
	for _, link := range refsManager.Unresolved() {
		fmt.Printf("link target not found, kept as plain text: %s\n", link)
	}
	return nil
}

// gitRevision returns the commit and date of the checkout that contains dir.
func gitRevision(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "log", "-1", "--abbrev=12", "--format=%h（%cs）").Output()
	if err != nil {
		return "", fmt.Errorf("read git revision of %s: %w", dir, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
