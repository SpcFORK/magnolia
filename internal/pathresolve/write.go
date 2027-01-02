package pathresolve

import (
	"os"
	"path/filepath"
	"strings"
)

// ForWrite resolves existing ancestors even when the final path does
// not exist. A dangling link or other resolution failure is not a safe path.
// This is a path check, not an atomic defense against concurrent replacement.
func ForWrite(p string) string {
	if p == "" {
		return ""
	}
	var abs string
	if filepath.IsAbs(p) {
		abs = p
	} else {
		// Drive-relative paths on Windows have per-drive semantics, not cwd semantics.
		if filepath.VolumeName(p) != "" {
			return ""
		}
		cwd, err := os.Getwd()
		if err != nil {
			return ""
		}
		abs = cwd + string(filepath.Separator) + p
	}
	if rp, err := filepath.EvalSymlinks(abs); err == nil {
		return rp
	}
	// Walk parent traversals from the physical root instead of cleaning them
	// lexically across symlinks. A traversal through a missing component is
	// ambiguous and is refused.
	parts := strings.Split(filepath.ToSlash(abs), "/")
	hasParent := false
	for _, part := range parts {
		if part == ".." {
			hasParent = true
			break
		}
	}
	if hasParent {
		volume := filepath.VolumeName(abs)
		current := volume + string(filepath.Separator)
		missing := false
		for _, part := range strings.Split(filepath.ToSlash(abs[len(volume):]), "/") {
			switch part {
			case "", ".":
				continue
			case "..":
				if missing {
					return ""
				}
				info, err := os.Stat(current)
				if err != nil || !info.IsDir() {
					return ""
				}
				current = filepath.Dir(current)
			default:
				next := filepath.Join(current, part)
				if missing {
					current = next
					continue
				}
				if rp, err := filepath.EvalSymlinks(next); err == nil {
					current = rp
					continue
				}
				if _, err := os.Lstat(next); !os.IsNotExist(err) {
					return ""
				}
				missing = true
				current = next
			}
		}
		return current
	}
	current := filepath.Clean(abs)
	var missing []string
	for {
		if rp, err := filepath.EvalSymlinks(current); err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				rp = filepath.Join(rp, missing[i])
			}
			return rp
		}
		// If the entry exists, resolution failed for another reason (including
		// a dangling link). Do not turn it into a lexical path.
		if _, err := os.Lstat(current); !os.IsNotExist(err) {
			return ""
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}
