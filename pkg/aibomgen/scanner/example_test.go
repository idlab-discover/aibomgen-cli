package scanner_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/scanner"
)

func ExampleScan() {
	dir, _ := os.MkdirTemp("", "scan")
	defer func() { _ = os.RemoveAll(dir) }()
	src := "from transformers import AutoModel\nmodel = AutoModel.from_pretrained(\"google-bert/bert-base-uncased\")\n"
	_ = os.WriteFile(filepath.Join(dir, "app.py"), []byte(src), 0o600)

	found, err := scanner.Scan(dir)
	if err != nil {
		panic(err)
	}
	for _, d := range found {
		fmt.Println(d.ID, d.Method)
	}
	// Output: google-bert/bert-base-uncased from_pretrained
}
