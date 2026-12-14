// Package fuzzseed provides seed inputs for the fuzz tests of the BOM readers.
package fuzzseed

import (
	"bytes"
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/idlab-discover/aibomgen-cli/pkg/aibomgen/generator"
)

// minimalXML is a small hand-written XML BOM, so the XML decoder is exercised
// with something that is not produced by cyclonedx-go itself.
const minimalXML = `<?xml version="1.0" encoding="UTF-8"?>
<bom xmlns="http://cyclonedx.org/schema/bom/1.6" version="1">
  <metadata><component type="machine-learning-model" bom-ref="m"><name>org/m</name></component></metadata>
  <components><component type="data" bom-ref="d"><name>ds</name></component></components>
  <dependencies><dependency ref="m"><dependency ref="d"/></dependency></dependencies>
</bom>`

// Add seeds f with an empty input, a minimal JSON and XML BOM, and the
// fully populated dummy AIBOM encoded as JSON and as XML.
func Add(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte(`{"bomFormat":"CycloneDX","specVersion":"1.6","version":1}`))
	f.Add([]byte(minimalXML))

	boms, err := generator.BuildDummyBOM()
	if err != nil {
		f.Fatal(err)
	}
	for _, format := range []cdx.BOMFileFormat{cdx.BOMFileFormatJSON, cdx.BOMFileFormatXML} {
		var buf bytes.Buffer
		if err := cdx.NewBOMEncoder(&buf, format).Encode(boms[0].BOM); err != nil {
			f.Fatal(err)
		}
		f.Add(buf.Bytes())
	}
}

// Decode decodes data as a JSON or XML BOM (sniffed like bomio.ReadBOM). It
// returns nil when data is not a BOM.
func Decode(data []byte) *cdx.BOM {
	format := cdx.BOMFileFormatJSON
	if t := bytes.TrimLeft(data, " \t\r\n\ufeff"); len(t) > 0 && t[0] == '<' {
		format = cdx.BOMFileFormatXML
	}
	bom := new(cdx.BOM)
	if cdx.NewBOMDecoder(bytes.NewReader(data), format).Decode(bom) != nil {
		return nil
	}
	return bom
}
