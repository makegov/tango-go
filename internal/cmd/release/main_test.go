package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureVersionGo = `package tango

// Version is the tango-go SDK version.
const Version = "0.4.0"
`

const fixtureReadme = `# Tango Go SDK

> **Current version — v0.4.0.** Semantic versioning.
`

const fixtureChangelog = `# Changelog

## [Unreleased]

### Added

- **New thing.**

## [0.4.0] - 2026-10-29

### Added

- **DIBBS FSC filter.**
`

var fixtureFiles = []string{"version.go", "README.md", "CHANGELOG.md"}

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	defaults := map[string]string{"version.go": fixtureVersionGo, "README.md": fixtureReadme, "CHANGELOG.md": fixtureChangelog}
	for name, content := range defaults {
		if override, ok := files[name]; ok {
			content = override
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func readFile(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCurrent(t *testing.T) {
	root := writeRepo(t, nil)
	var out bytes.Buffer
	if err := run([]string{"current", "-root", root}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "0.4.0\n" {
		t.Errorf("current = %q, want 0.4.0", got)
	}
}

func TestBumpRewritesEverySourceAndLeavesChangelog(t *testing.T) {
	root := writeRepo(t, nil)
	var out bytes.Buffer
	if err := run([]string{"bump", "-root", root, "v0.5.0"}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "0.5.0\n" {
		t.Errorf("stdout = %q, want the new version", got)
	}
	if got, want := readFile(t, root, "version.go"), strings.Replace(fixtureVersionGo, `"0.4.0"`, `"0.5.0"`, 1); got != want {
		t.Errorf("version.go:\n%s", got)
	}
	if got, want := readFile(t, root, "README.md"), strings.Replace(fixtureReadme, "v0.4.0", "v0.5.0", 1); got != want {
		t.Errorf("README.md:\n%s", got)
	}
	if got := readFile(t, root, "CHANGELOG.md"); got != fixtureChangelog {
		t.Errorf("CHANGELOG.md changed:\n%s", got)
	}
}

func TestBumpRefusesAndWritesNothing(t *testing.T) {
	cases := []struct {
		name    string
		version string
		files   map[string]string
	}{
		{"sources disagree", "0.5.0", map[string]string{"README.md": strings.Replace(fixtureReadme, "v0.4.0", "v0.3.1", 1)}},
		{"README banner reworded", "0.5.0", map[string]string{"README.md": "# Tango Go SDK\n\nVersion 0.4.0.\n"}},
		{"README banner twice", "0.5.0", map[string]string{"README.md": fixtureReadme + fixtureReadme}},
		{"version const missing", "0.5.0", map[string]string{"version.go": "package tango\n"}},
		{"same version", "0.4.0", nil},
		{"older version", "0.3.9", nil},
		{"major below current", "0.10.0", map[string]string{"version.go": strings.Replace(fixtureVersionGo, "0.4.0", "0.11.0", 1), "README.md": strings.Replace(fixtureReadme, "0.4.0", "0.11.0", 1)}},
		{"not semver", "0.5", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := writeRepo(t, c.files)
			before := map[string]string{}
			for _, f := range fixtureFiles {
				before[f] = readFile(t, root, f)
			}
			if err := run([]string{"bump", "-root", root, c.version}, &bytes.Buffer{}); err == nil {
				t.Fatal("bump succeeded")
			}
			for f, content := range before {
				if readFile(t, root, f) != content {
					t.Errorf("%s changed", f)
				}
			}
		})
	}
}

func TestNotes(t *testing.T) {
	root := writeRepo(t, nil)
	var out bytes.Buffer
	if err := run([]string{"notes", "-root", root, "v0.4.0"}, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "### Added\n\n- **DIBBS FSC filter.**\n"; got != want {
		t.Errorf("notes = %q, want %q", got, want)
	}
	if err := run([]string{"notes", "-root", root, "0.9.0"}, &bytes.Buffer{}); err == nil {
		t.Error("notes succeeded for a version with no section")
	}
}

func TestNotesRefusesEmptySection(t *testing.T) {
	root := writeRepo(t, map[string]string{"CHANGELOG.md": "## [Unreleased]\n\n## [0.4.0] - 2026-10-29\n\n## [0.3.0] - 2026-10-01\n\n- x\n"})
	if err := run([]string{"notes", "-root", root, "0.4.0"}, &bytes.Buffer{}); err == nil {
		t.Fatal("notes succeeded for an empty section")
	}
}

// Runs against the real repo files, so a reworded version line fails CI on that PR instead of failing the next release.
func TestRepoVersionSourcesAgree(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	version, err := currentVersion(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseNotes(readFile(t, root, "CHANGELOG.md"), version); err != nil {
		t.Errorf("version.go says %s: %v", version, err)
	}
}
