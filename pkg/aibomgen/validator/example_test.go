package validator_test

import (
	"fmt"

	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/validator"
)

func ExampleValidateData() {
	data := []byte(`{
	  "bomFormat": "CycloneDX", "specVersion": "1.6", "version": 1,
	  "metadata": {"component": {"type": "machine-learning-model", "name": "org/model", "bom-ref": "m"}},
	  "dependencies": [{"ref": "m", "dependsOn": ["missing"]}]
	}`)

	res := validator.ValidateData(data, validator.ValidationOptions{MinCompletenessScore: 0.1})
	fmt.Println("valid:", res.Valid)
	for _, e := range res.Errors {
		fmt.Println("error:", e)
	}
	for _, w := range res.Warnings {
		fmt.Println("warning:", w)
	}
	// Output:
	// valid: false
	// error: completeness score 0.07 below minimum 0.10
	// warning: dangling reference: "m" dependsOn "missing" has no matching bom-ref
}
