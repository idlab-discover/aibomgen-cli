package completeness

import (
	"testing"

	"github.com/idlab-discover/aibomgen-cli/internal/fuzzseed"
)

func FuzzCheck(f *testing.F) {
	fuzzseed.Add(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		bom := fuzzseed.Decode(data)
		if bom == nil {
			return
		}
		res := Check(bom)
		if res.Score < 0 || res.Score > 1 || res.Passed > res.Total {
			t.Fatalf("bad result: score %v, passed %d of %d", res.Score, res.Passed, res.Total)
		}
	})
}
