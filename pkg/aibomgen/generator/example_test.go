package generator_test

import (
	"fmt"

	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/generator"
)

func ExampleParseModelRef() {
	ref, err := generator.ParseModelRef("google-bert/bert-base-uncased@main")
	if err != nil {
		panic(err)
	}
	fmt.Println(ref.ID, ref.Revision)
	// Output: google-bert/bert-base-uncased main
}

// BuildDummyBOM needs no network; it is what "scan --hf-mode dummy" writes.
func ExampleBuildDummyBOM() {
	boms, err := generator.BuildDummyBOM()
	if err != nil {
		panic(err)
	}
	fmt.Println(boms[0].BOM.Metadata.Component.Name)
	// Output: dummy-org/dummy-model
}
