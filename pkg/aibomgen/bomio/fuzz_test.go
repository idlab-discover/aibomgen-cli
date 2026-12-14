package bomio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/idlab-discover/aibomgen-cli/internal/fuzzseed"
)

func FuzzReadBOM(f *testing.F) {
	fuzzseed.Add(f)
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(dir, "bom")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		bom, err := ReadBOM(path)
		if err == nil && bom == nil {
			t.Fatal("ReadBOM returned neither a BOM nor an error")
		}
	})
}
