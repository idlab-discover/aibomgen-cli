package validator

import (
	"testing"

	"github.com/idlab-discover/aibomgen-cli/internal/fuzzseed"
)

func FuzzValidateData(f *testing.F) {
	fuzzseed.Add(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		res := ValidateData(data, ValidationOptions{StrictMode: true, MinCompletenessScore: 0.5})
		if res.Valid && len(res.Errors) > 0 {
			t.Fatalf("valid result with errors: %v", res.Errors)
		}
	})
}
