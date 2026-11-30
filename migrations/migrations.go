// Package migrations embeds the SQL migration files so the binary can apply
// them without reading the filesystem.
package migrations

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

// FS holds the embedded migrations directory. Runtime wiring applies the
// .up.sql files in lexical order (spec 01). The pattern grows to include
// *.up.sql together with the first real migration.
//
//go:embed README.md
var FS embed.FS

// UpFiles returns the migration filenames in fsys sorted lexically, which is
// also numeric order for zero-padded NNNN_ prefixes.
func UpFiles(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}
