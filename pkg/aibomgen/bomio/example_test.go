package bomio_test

import (
	"fmt"
	"os"
	"path/filepath"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/bomio"
)

// WriteBOM picks the encoding from the extension; ReadBOM detects it from the content.
func ExampleWriteBOM() {
	dir, _ := os.MkdirTemp("", "bomio")
	defer func() { _ = os.RemoveAll(dir) }()

	bom := cdx.NewBOM()
	bom.Metadata = &cdx.Metadata{Component: &cdx.Component{Type: cdx.ComponentTypeMachineLearningModel, Name: "org/model"}}
	path := filepath.Join(dir, "model.aibom.cdx.xml")
	if err := bomio.WriteBOM(bom, path, "1.5"); err != nil {
		panic(err)
	}

	back, err := bomio.ReadBOM(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(back.SpecVersion, back.Metadata.Component.Name)
	// Output: 1.5 org/model
}
