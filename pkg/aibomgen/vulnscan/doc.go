// Package vulnscan looks up the Hugging Face Hub security scan results for the
// model and dataset components of a CycloneDX BOM.
//
// [ScanBOM] calls the Hub's tree API once per component and turns unsafe,
// suspicious and caution findings into CycloneDX vulnerabilities. [ApplyToDOM]
// writes them into the BOM, replacing earlier Hub findings for the same
// component. [HighestSeverity] and [SeverityAtLeast] rank the result.
package vulnscan
