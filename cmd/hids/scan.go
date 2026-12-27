package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/msakhraoui/falseFighter/internal/baseline"
	"github.com/msakhraoui/falseFighter/internal/differ"
	"github.com/msakhraoui/falseFighter/internal/scanner"
)

func runScan(paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("usage: hids scan <path>")
	}
	b, err := baseline.Load("baseline.json")
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	seen := make(map[string]bool)
	found := 0
	for _, rec := range paths {
		currRecs, err := scanner.Walk(rec)
		if err != nil {
			// a scanned path that is gone entirely means every
			// baseline file under it was deleted, reported below
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return fmt.Errorf("walk %w", err)
		}
		for _, currRec := range currRecs {
			seen[filepath.Clean(currRec.Path)] = true
			baseRec := b.Get(currRec.Path)
			change := differ.Diff(baseRec, &currRec)
			if change != nil {
				fmt.Println(change.Type, change.Path)
				found++
			}
		}
	}
	for _, change := range findDeleted(b, paths, seen) {
		fmt.Println(change.Type, change.Path)
		found++
	}
	if found == 0 {
		fmt.Println("no changes found")
	}
	return nil
}

// findDeleted returns a Deleted change for every baseline file that lives under
// one of the scanned roots, was not seen during the walk and no longer exists.
// Files that still exist but were skipped (unreadable, no longer regular) are
// not reported as deleted.
func findDeleted(b *baseline.Baseline, roots []string, seen map[string]bool) []*differ.Change {
	var missing []string
	for path := range b.Files {
		clean := filepath.Clean(path)
		if seen[clean] || !underAny(clean, roots) {
			continue
		}
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		missing = append(missing, path)
	}
	sort.Strings(missing)
	var changes []*differ.Change
	for _, path := range missing {
		if change := differ.Diff(b.Get(path), nil); change != nil {
			changes = append(changes, change)
		}
	}
	return changes
}

// underAny reports whether path is one of roots or inside one of them.
func underAny(path string, roots []string) bool {
	for _, root := range roots {
		root = filepath.Clean(root)
		if path == root {
			return true
		}
		prefix := root
		if !strings.HasSuffix(prefix, string(filepath.Separator)) {
			prefix += string(filepath.Separator)
		}
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
