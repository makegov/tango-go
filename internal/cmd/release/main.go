// Command release reads and sets the SDK version for the version workflow, and prints a version's CHANGELOG.md section for the release workflow.
//
// Usage:
//
//	go run ./internal/cmd/release current
//	go run ./internal/cmd/release bump X.Y.Z
//	go run ./internal/cmd/release notes vX.Y.Z
//
// The version workflow's release-cut action graduates CHANGELOG.md; this command only touches the version sources.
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
)

// versionSource is one file that carries the SDK version; pattern's first group is the version.
type versionSource struct {
	path    string
	pattern *regexp.Regexp
}

// versionSources lists every file that states the version. Each must match exactly once, so a reworded line fails the release instead of going stale.
var versionSources = []versionSource{
	{path: "version.go", pattern: regexp.MustCompile(`(?m)^const Version = "(\d+\.\d+\.\d+)"$`)},
	{path: "README.md", pattern: regexp.MustCompile(`Current version — v(\d+\.\d+\.\d+)\.`)},
}

const changelogPath = "CHANGELOG.md"

var semverPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: release current | bump X.Y.Z | notes VERSION")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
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
			return errors.New("usage: release bump X.Y.Z")
		}
		version := strings.TrimPrefix(fs.Arg(0), "v")
		if err := bump(*root, version); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, version)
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

// matchSource returns the version in content and its byte offsets.
func matchSource(src versionSource, content string) (string, []int, error) {
	matches := src.pattern.FindAllStringSubmatchIndex(content, -1)
	if len(matches) != 1 {
		return "", nil, fmt.Errorf("%s: expected exactly one match for %s, found %d", src.path, src.pattern, len(matches))
	}
	loc := matches[0][2:4]
	return content[loc[0]:loc[1]], loc, nil
}

func parseSemver(version string) ([3]int, error) {
	m := semverPattern.FindStringSubmatch(version)
	if m == nil {
		return [3]int{}, fmt.Errorf("%q is not X.Y.Z", version)
	}
	var parts [3]int
	for i := range parts {
		parts[i], _ = strconv.Atoi(m[i+1])
	}
	return parts, nil
}

// semverLess reports whether a sorts before b; both must be valid X.Y.Z.
func semverLess(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// bump sets every version source to next, which must be newer than the version they agree on. Nothing is written unless every source can be updated.
func bump(root, next string) error {
	nextParts, err := parseSemver(next)
	if err != nil {
		return err
	}
	current, err := currentVersion(root)
	if err != nil {
		return err
	}
	currentParts, err := parseSemver(current)
	if err != nil {
		return err
	}
	if !semverLess(currentParts, nextParts) {
		return fmt.Errorf("%s is not newer than the current version %s", next, current)
	}
	updates := map[string]string{}
	for _, src := range versionSources {
		content, err := os.ReadFile(filepath.Join(root, src.path))
		if err != nil {
			return err
		}
		_, loc, err := matchSource(src, string(content))
		if err != nil {
			return err
		}
		updates[src.path] = string(content[:loc[0]]) + next + string(content[loc[1]:])
	}
	for path, content := range updates {
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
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

func trimBlank(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
