package merger

import (
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/idlab-discover/aibomgen-cli/internal/fuzzseed"
)

func FuzzMerge(f *testing.F) {
	fuzzseed.Add(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		// Decode twice: the merge must not depend on SBOM and AIBOM being distinct objects.
		sbom, aibom := fuzzseed.Decode(data), fuzzseed.Decode(data)
		if sbom == nil {
			return
		}
		res, err := MergeAIBOMsWithSBOM(sbom, []*cdx.BOM{aibom}, MergeOptions{DeduplicateComponents: true})
		if err == nil && res.MergedBOM == nil {
			t.Fatal("merge returned no BOM and no error")
		}
	})
}
