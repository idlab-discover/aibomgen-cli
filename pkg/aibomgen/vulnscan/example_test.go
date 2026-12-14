package vulnscan_test

import (
	"fmt"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/vulnscan"
)

func ExampleHighestSeverity() {
	v := cdx.Vulnerability{Ratings: &[]cdx.VulnerabilityRating{{Severity: cdx.SeverityMedium}, {Severity: cdx.SeverityHigh}}}

	sev := vulnscan.HighestSeverity(v)
	fmt.Println(sev, vulnscan.SeverityAtLeast(sev, cdx.SeverityMedium))
	// Output: high true
}
