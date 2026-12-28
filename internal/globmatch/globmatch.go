package globmatch

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

var defaultSkipDirs = map[string]bool{
	".git":         true,
	".agents":      true,
	".claude":      true,
	".cursor":      true,
	"node_modules": true,
	"vendor":       true,
	".venv":        true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".next":        true,
}

// WalkRepoFiles returns sorted slash-normalized relative file paths in root,
// excluding VCS, build, and generated agent rule directories.
func WalkRepoFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && defaultSkipDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// Match reports whether a slash-separated relative path matches a glob pattern
// supporting `*`, `?`, character classes `[...]`, and recursive `**` directory segments.
func Match(pattern, relPath string) bool {
	pat := cleanSlash(pattern)
	target := cleanSlash(relPath)
	if pat == "" || target == "" {
		return false
	}
	if pat == "*" || pat == "**" || pat == "**/*" {
		return true
	}
	patSegs := strings.Split(pat, "/")
	pathSegs := strings.Split(target, "/")
	return matchSegments(patSegs, pathSegs)
}

// CountMatches returns the number of files in repoFiles matching pattern.
func CountMatches(pattern string, repoFiles []string) int {
	n := 0
	for _, f := range repoFiles {
		if Match(pattern, f) {
			n++
		}
	}
	return n
}

func matchSegments(patSegs, pathSegs []string) bool {
	if len(patSegs) == 0 {
		return len(pathSegs) == 0
	}
	if patSegs[0] == "**" {
		// Collapse consecutive "**" segments.
		for len(patSegs) > 1 && patSegs[1] == "**" {
			patSegs = patSegs[1:]
		}
		// "**" at the end matches zero or more remaining segments.
		if len(patSegs) == 1 {
			return true
		}
		// Try matching zero segments or consuming 1..N segments.
		for i := 0; i <= len(pathSegs); i++ {
			if matchSegments(patSegs[1:], pathSegs[i:]) {
				return true
			}
		}
		return false
	}
	if len(pathSegs) == 0 {
		return false
	}
	ok, err := filepath.Match(patSegs[0], pathSegs[0])
	if err != nil || !ok {
		return false
	}
	return matchSegments(patSegs[1:], pathSegs[1:])
}

func cleanSlash(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\\", "/"))
	s = strings.TrimPrefix(s, "./")
	s = strings.TrimPrefix(s, "/")
	return s
}
