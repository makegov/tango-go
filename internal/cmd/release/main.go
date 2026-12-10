// Command release reads and bumps the SDK version and graduates CHANGELOG.md for the version workflow.
//
// Usage:
//
//	go run ./internal/cmd/release current
//	go run ./internal/cmd/release bump [-date YYYY-MM-DD] patch|minor|major
//	go run ./internal/cmd/release notes vX.Y.Z
//
// bump prints the new version; notes prints that version's CHANGELOG.md section for the GitHub Release.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// versionSource is one file that carries the SDK version; pattern's first group is the version.
type versionSource struct {
	path    string
	pattern *regexp.Regexp
}

// versionSources lists every file that states the version. Each must match exactly once, so a reworded line fails the release instead of going stale.
var versionSources = []versionSource{
	{path: "version.go", pattern: regexp.MustCompile(`(?m)^const Version = "(\d+\.\d+\.\d+)"$`)},
	{path: "README.md", pattern: regexp.MustCompile(`In development — v(\d+\.\d+\.\d+)\.`)},
}

const changelogPath = "CHANGELOG.md"

const unreleasedHeading = "## [Unreleased]"

var semverPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: release current | bump [-date YYYY-MM-DD] patch|minor|major | notes VERSION")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	date := fs.String("date", time.Now().Format(time.DateOnly), "release date for the CHANGELOG.md heading")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	switch args[0] {
	case "current":
		if fs.NArg() != 0 {
			return errors.New("usage: release current")
		}
		version, err := currentVersion(*root)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, version)
		return err
	case "bump":
		if fs.NArg() != 1 {
			return errors.New("usage: release bump [-date YYYY-MM-DD] patch|minor|major")
		}
		if _, err := time.Parse(time.DateOnly, *date); err != nil {
			return fmt.Errorf("-date takes YYYY-MM-DD, got %q", *date)
		}
		version, err := bump(*root, fs.Arg(0), *date)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, version)
		return err
	case "notes":
		if fs.NArg() != 1 {
			return errors.New("usage: release notes VERSION")
		}
		changelog, err := os.ReadFile(filepath.Join(*root, changelogPath))
		if err != nil {
			return err
		}
		body, err := releaseNotes(string(changelog), strings.TrimPrefix(fs.Arg(0), "v"))
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, body)
		return err
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

// currentVersion returns the version every source agrees on.
func currentVersion(root string) (string, error) {
	version := ""
	for _, src := range versionSources {
		content, err := os.ReadFile(filepath.Join(root, src.path))
		if err != nil {
			return "", err
		}
		found, _, err := matchSource(src, string(content))
		if err != nil {
			return "", err
		}
		if version != "" && found != version {
			return "", fmt.Errorf("%s says %s but %s says %s", src.path, found, versionSources[0].path, version)
		}
		version = found
	}
	return version, nil
}

// matchSource returns the version in content and the byte offsets of it.
func matchSource(src versionSource, content string) (string, []int, error) {
	matches := src.pattern.FindAllStringSubmatchIndex(content, -1)
	if len(matches) != 1 {
		return "", nil, fmt.Errorf("%s: expected exactly one match for %s, found %d", src.path, src.pattern, len(matches))
	}
	loc := matches[0][2:4]
	return content[loc[0]:loc[1]], loc, nil
}

// nextVersion applies a SemVer bump. A 0.x major bump goes to 1.0.0.
func nextVersion(current, kind string) (string, error) {
	m := semverPattern.FindStringSubmatch(current)
	if m == nil {
		return "", fmt.Errorf("%q is not X.Y.Z", current)
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	switch kind {
	case "major":
		return fmt.Sprintf("%d.0.0", major+1), nil
	case "minor":
		return fmt.Sprintf("%d.%d.0", major, minor+1), nil
	case "patch":
		return fmt.Sprintf("%d.%d.%d", major, minor, patch+1), nil
	default:
		return "", fmt.Errorf("bump type must be patch, minor, or major, got %q", kind)
	}
}

// bump rewrites every version source and graduates CHANGELOG.md. Nothing is written unless every file can be updated.
func bump(root, kind, date string) (string, error) {
	current, err := currentVersion(root)
	if err != nil {
		return "", err
	}
	next, err := nextVersion(current, kind)
	if err != nil {
		return "", err
	}
	updates := map[string]string{}
	for _, src := range versionSources {
		content, err := os.ReadFile(filepath.Join(root, src.path))
		if err != nil {
			return "", err
		}
		_, loc, err := matchSource(src, string(content))
		if err != nil {
			return "", err
		}
		updates[src.path] = string(content[:loc[0]]) + next + string(content[loc[1]:])
	}
	changelog, err := os.ReadFile(filepath.Join(root, changelogPath))
	if err != nil {
		return "", err
	}
	graduated, err := graduate(string(changelog), next, date)
	if err != nil {
		return "", err
	}
	updates[changelogPath] = graduated
	for path, content := range updates {
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	return next, nil
}

// graduate moves the `## [Unreleased]` body under a new `## [version] - date` heading, leaving Unreleased empty.
func graduate(changelog, version, date string) (string, error) {
	trailingNewline := strings.HasSuffix(changelog, "\n")
	lines := strings.Split(strings.TrimSuffix(changelog, "\n"), "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimRight(line, " \t") != unreleasedHeading {
			continue
		}
		if start != -1 {
			return "", fmt.Errorf("%s has more than one %s", changelogPath, unreleasedHeading)
		}
		start = i
	}
	if start == -1 {
		return "", fmt.Errorf("%s has no %s heading", changelogPath, unreleasedHeading)
	}
	if sectionStart(lines, version) != -1 {
		return "", fmt.Errorf("%s already has a [%s] section", changelogPath, version)
	}
	end := sectionEnd(lines, start)
	body := dropEmptySubsections(lines[start+1 : end])
	if len(body) == 0 {
		return "", fmt.Errorf("%s is empty in %s: add a changelog fragment, or label the PR `skip version`", unreleasedHeading, changelogPath)
	}
	out := append([]string{}, lines[:start+1]...)
	out = append(out, "", fmt.Sprintf("## [%s] - %s", version, date), "")
	out = append(out, body...)
	if end < len(lines) {
		out = append(out, "")
		out = append(out, lines[end:]...)
	}
	result := strings.Join(out, "\n")
	if trailingNewline {
		result += "\n"
	}
	return result, nil
}

// releaseNotes returns the body of the `## [version]` section.
func releaseNotes(changelog, version string) (string, error) {
	lines := strings.Split(changelog, "\n")
	start := sectionStart(lines, version)
	if start == -1 {
		return "", fmt.Errorf("%s has no [%s] section", changelogPath, version)
	}
	body := trimBlank(lines[start+1 : sectionEnd(lines, start)])
	if len(body) == 0 {
		return "", fmt.Errorf("the [%s] section of %s is empty", version, changelogPath)
	}
	return strings.Join(body, "\n"), nil
}

func sectionStart(lines []string, version string) int {
	heading := "## [" + version + "]"
	for i, line := range lines {
		if line == heading || strings.HasPrefix(line, heading+" ") {
			return i
		}
	}
	return -1
}

// sectionEnd returns the index of the next `## ` heading after start, or len(lines).
func sectionEnd(lines []string, start int) int {
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			return i
		}
	}
	return len(lines)
}

// dropEmptySubsections removes `### ` headings with nothing under them, since a released section must not publish one, and trims blank edges.
func dropEmptySubsections(lines []string) []string {
	var out []string
	for i := 0; i < len(lines); {
		if !strings.HasPrefix(lines[i], "### ") {
			out = append(out, lines[i])
			i++
			continue
		}
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(lines[j], "### ") {
			j++
		}
		if len(trimBlank(lines[i+1:j])) > 0 {
			out = append(out, lines[i:j]...)
		}
		i = j
	}
	return trimBlank(out)
}

func trimBlank(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
