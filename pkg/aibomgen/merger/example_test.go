package merger_test

import (
	"fmt"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/merger"
)

func ExampleMergeAIBOMsWithSBOM() {
	sbom := cdx.NewBOM()
	sbom.Metadata = &cdx.Metadata{Component: &cdx.Component{Type: cdx.ComponentTypeApplication, Name: "my-app", BOMRef: "app"}}
	sbom.Components = &[]cdx.Component{{Type: cdx.ComponentTypeLibrary, Name: "torch", BOMRef: "pkg:pypi/torch"}}

	aibom := cdx.NewBOM()
	aibom.Metadata = &cdx.Metadata{Component: &cdx.Component{Type: cdx.ComponentTypeMachineLearningModel, Name: "org/model", BOMRef: "model"}}

	res, err := merger.MergeAIBOMsWithSBOM(sbom, []*cdx.BOM{aibom}, merger.MergeOptions{DeduplicateComponents: true})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.MetadataComponent, res.SBOMComponents, res.ModelComponents)
	// Output: my-app [torch] [org/model]
}
