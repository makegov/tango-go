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

> **In development — v0.4.0.** Pre-1.0.
`

const fixtureChangelog = `<!-- markdownlint-disable MD024 MD013 -->
# Changelog

## [Unreleased]

### Added

- **New thing:** it does stuff.

### Changed

### Fixed

- **Old thing:** it works now.

## [0.4.0] - 2026-10-29

### Added

- **DIBBS FSC filter.**
`

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range map[string]string{"version.go": fixtureVersionGo, "README.md": fixtureReadme, "CHANGELOG.md": fixtureChangelog} {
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

func TestNextVersion(t *testing.T) {
	cases := []struct{ current, kind, want string }{
		{"0.4.0", "patch", "0.4.1"},
		{"0.4.7", "minor", "0.5.0"},
		{"0.4.7", "major", "1.0.0"},
		{"1.9.9", "minor", "1.10.0"},
		{"2.3.4", "major", "3.0.0"},
	}
	for _, c := range cases {
		got, err := nextVersion(c.current, c.kind)
		if err != nil || got != c.want {
			t.Errorf("nextVersion(%q, %q) = %q, %v; want %q", c.current, c.kind, got, err, c.want)
		}
	}
	if _, err := nextVersion("0.4.0", "skip"); err == nil {
		t.Error("nextVersion accepted an unknown bump type")
	}
}

func TestBumpRewritesEverySourceAndGraduatesChangelog(t *testing.T) {
	root := writeRepo(t, nil)
	var out bytes.Buffer
	if err := run([]string{"bump", "-root", root, "-date", "2026-12-10", "minor"}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "0.5.0\n" {
		t.Errorf("stdout = %q, want the new version", got)
	}
	if got := readFile(t, root, "version.go"); got != strings.Replace(fixtureVersionGo, `"0.4.0"`, `"0.5.0"`, 1) {
		t.Errorf("version.go:\n%s", got)
	}
	if got := readFile(t, root, "README.md"); !strings.Contains(got, "In development — v0.5.0.") {
		t.Errorf("README.md:\n%s", got)
	}
	want := `<!-- markdownlint-disable MD024 MD013 -->
# Changelog

## [Unreleased]

## [0.5.0] - 2026-12-10

### Added

- **New thing:** it does stuff.

### Fixed

- **Old thing:** it works now.

## [0.4.0] - 2026-10-29

### Added

- **DIBBS FSC filter.**
`
	if got := readFile(t, root, "CHANGELOG.md"); got != want {
		t.Errorf("CHANGELOG.md:\n%s\nwant:\n%s", got, want)
	}
}

func TestBumpWithNoEarlierRelease(t *testing.T) {
	root := writeRepo(t, map[string]string{"CHANGELOG.md": "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- **First.**\n"})
	if err := run([]string{"bump", "-root", root, "-date", "2026-12-10", "patch"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\n## [Unreleased]\n\n## [0.4.1] - 2026-12-10\n\n### Added\n\n- **First.**\n"
	if got := readFile(t, root, "CHANGELOG.md"); got != want {
		t.Errorf("CHANGELOG.md = %q, want %q", got, want)
	}
}

func TestBumpRefusesAndWritesNothing(t *testing.T) {
	cases := map[string]map[string]string{
		"sources disagree":         {"README.md": strings.Replace(fixtureReadme, "v0.4.0", "v0.3.1", 1)},
		"README banner reworded":   {"README.md": "# Tango Go SDK\n\nVersion 0.4.0.\n"},
		"README banner twice":      {"README.md": fixtureReadme + fixtureReadme},
		"version const missing":    {"version.go": "package tango\n"},
		"two Unreleased headings":  {"CHANGELOG.md": fixtureChangelog + "\n## [Unreleased]\n"},
		"no Unreleased heading":    {"CHANGELOG.md": "# Changelog\n\n## [0.4.0] - 2026-10-29\n\n- x\n"},
		"Unreleased only headings": {"CHANGELOG.md": "# Changelog\n\n## [Unreleased]\n\n### Added\n\n### Fixed\n\n## [0.4.0] - 2026-10-29\n\n- x\n"},
		"target already released":  {"CHANGELOG.md": fixtureChangelog + "\n## [0.5.0] - 2026-11-01\n\n- x\n"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			root := writeRepo(t, files)
			before := map[string]string{}
			for _, f := range []string{"version.go", "README.md", "CHANGELOG.md"} {
				before[f] = readFile(t, root, f)
			}
			if err := run([]string{"bump", "-root", root, "-date", "2026-12-10", "minor"}, &bytes.Buffer{}); err == nil {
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

func TestBumpRejectsBadDate(t *testing.T) {
	root := writeRepo(t, nil)
	if err := run([]string{"bump", "-root", root, "-date", "12/10/2026", "patch"}, &bytes.Buffer{}); err == nil {
		t.Fatal("bump accepted a non-ISO date")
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
	changelog := readFile(t, root, "CHANGELOG.md")
	if n := strings.Count(changelog, "\n"+unreleasedHeading+"\n"); n != 1 {
		t.Errorf("CHANGELOG.md has %d %s headings, want 1", n, unreleasedHeading)
	}
	if _, err := releaseNotes(changelog, version); err != nil {
		t.Errorf("version.go says %s: %v", version, err)
	}
}
