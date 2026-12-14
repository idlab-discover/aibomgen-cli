package completeness_test

import (
	"fmt"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/completeness"
)

func ExampleCheck() {
	bom := cdx.NewBOM()
	bom.Metadata = &cdx.Metadata{Component: &cdx.Component{
		Type: cdx.ComponentTypeMachineLearningModel,
		Name: "org/model",
	}}

	res := completeness.Check(bom)
	fmt.Printf("%s: %d of %d fields present\n", res.ModelID, res.Passed, res.Total)
	// Output: org/model: 1 of 36 fields present
}
