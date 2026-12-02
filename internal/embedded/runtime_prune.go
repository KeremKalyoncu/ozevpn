package embedded

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// runtimeTagRe matches the <hash> folder names EnsureRuntime creates (hex of 6 SHA-256 bytes).
var runtimeTagRe = regexp.MustCompile(`^[0-9a-f]{12}$`)

// pruneOldRuntimes removes runtime\<hash> folders of other versions next to keep. Every
// version (and every dev build) extracts its own folder, so without this they pile up
// (hundreds of MB each). A folder whose sing-box/Tor is still running is left alone: a
// running .exe cannot be opened for writing on Windows, while a folder rename would still
// succeed, so the exe probe is the in-use test. Returns how many folders were removed.
func pruneOldRuntimes(parent, keep string) int {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return 0
	}
	removed := 0
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == keep || !runtimeTagRe.MatchString(name) {
			continue
		}
		dir := filepath.Join(parent, name)
		if runtimeInUse(dir) {
			continue
		}
		if os.RemoveAll(dir) == nil {
			removed++
		}
	}
	return removed
}

// runtimeInUse reports whether any .exe below dir is running (or otherwise cannot be opened
// for writing, which also covers a folder this process may not change).
func runtimeInUse(dir string) bool {
	inUse := false
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || inUse {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			// extractZipSafe never creates links; refuse to follow one out of the folder.
			inUse = true
			return filepath.SkipAll
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".exe") {
			return nil
		}
		f, oErr := os.OpenFile(p, os.O_WRONLY, 0)
		if oErr != nil {
			inUse = true
			return filepath.SkipAll
		}
		_ = f.Close()
		return nil
	})
	return inUse
}
