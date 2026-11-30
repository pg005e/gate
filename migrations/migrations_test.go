package migrations_test

import (
	"testing"
	"testing/fstest"

	"github.com/pg005e/gate/migrations"
)

func TestUpFiles_SortedAndFiltered(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_add_ga_pools.up.sql":   &fstest.MapFile{Data: []byte("select 2;")},
		"0001_init.up.sql":           &fstest.MapFile{Data: []byte("select 1;")},
		"0001_init.down.sql":         &fstest.MapFile{Data: []byte("select 0;")},
		"0010_later.up.sql":          &fstest.MapFile{Data: []byte("select 10;")},
		"README.md":                  &fstest.MapFile{Data: []byte("docs")},
		"nested/0003_ignored.up.sql": &fstest.MapFile{Data: []byte("select 3;")},
	}

	got, err := migrations.UpFiles(fsys)
	if err != nil {
		t.Fatalf("UpFiles: %v", err)
	}
	want := []string{
		"0001_init.up.sql",
		"0002_add_ga_pools.up.sql",
		"0010_later.up.sql",
	}
	if len(got) != len(want) {
		t.Fatalf("UpFiles = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("UpFiles[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFS_IsReadable(t *testing.T) {
	// The embedded FS must be usable before any migration exists; adding
	// 0001_init.up.sql only extends the embed pattern.
	if _, err := migrations.UpFiles(migrations.FS); err != nil {
		t.Fatalf("UpFiles(embedded): %v", err)
	}
}
