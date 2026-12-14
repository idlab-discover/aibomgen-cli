# Architecture

aibomgen-cli is a single Go binary. The commands are thin [Cobra](https://github.com/spf13/cobra) wrappers; the logic lives in packages that other tools can import.

## Packages

```mermaid
flowchart TD
  main["main.go<br/>(fang, exit codes)"] --> cmd["cmd/aibomgen-cli<br/>Cobra commands, flags, config"]
  cmd --> ui["internal/ui<br/>TUI, reports, logging"]
  cmd --> enricher["internal/enricher<br/>enrich forms and YAML"]
  cmd --> pkg

  subgraph pkg ["pkg/aibomgen (public API)"]
    scanner --> generator
    generator --> bomio
    validator --> completeness
    validator --> vulnscan
    merger
  end

  generator --> fetcher["internal/fetcher<br/>Hugging Face HTTP client"]
  generator --> builder["internal/builder<br/>CycloneDX BOM assembly"]
  vulnscan --> fetcher
  builder --> metadata["internal/metadata<br/>field registry"]
  completeness --> metadata
  enricher --> metadata
```

| Package | Role |
| --- | --- |
| `cmd/aibomgen-cli` | One file per command. Reads flags, the config file and `AIBOMGEN_*` variables through Viper, calls the packages below, and prints the result. |
| `internal/ui` | Styled reports, progress spinners, the interactive model selector and the logger that holds log lines back while a prompt is open. |
| `internal/enricher` | Fills missing fields of a BOM from interactive forms or a YAML file. |
| `internal/fetcher` | HTTP client for the Hugging Face Hub: model and dataset API, README, file tree with security scan results, search. Dummy fetchers return fixed data for `--hf-mode dummy`. |
| `internal/builder` | Assembles the CycloneDX BOM: metadata component, dataset components, dependencies, evidence, vulnerabilities. |
| `internal/metadata` | The field registry: for every AIBOM field, its sources, how to apply a value, how to tell whether it is present, its weight and whether it is required. [docs/mapping/](mapping/README.md) documents it, and a test keeps the two in sync. |
| `pkg/aibomgen/scanner` | Walks a source tree and returns the model and dataset references it finds. |
| `pkg/aibomgen/generator` | Turns discoveries or model IDs into BOMs: fetch, then build. |
| `pkg/aibomgen/bomio` | Reads BOMs (format detected from the content) and writes them (format from the extension, optional spec downgrade). |
| `pkg/aibomgen/completeness` | Scores a BOM against the field registry. |
| `pkg/aibomgen/validator` | Schema, reference, completeness and vulnerability checks. |
| `pkg/aibomgen/vulnscan` | Looks up Hub security scans for the components of an existing BOM. |
| `pkg/aibomgen/merger` | Merges AIBOMs into an SBOM. |

`pkg/aibomgen/*` is the public API: [aibomgen-cli-dashboard](https://github.com/CRA-tools/aibomgen-cli-dashboard) compiles it to WebAssembly, and it follows semantic versioning. `internal/` can change at any time.

## Data flow

`scan` and `generate` differ only in where the model IDs come from.

```mermaid
sequenceDiagram
  participant U as User / CI
  participant C as cmd (scan)
  participant S as scanner
  participant G as generator
  participant F as fetcher
  participant HF as Hugging Face Hub
  participant B as builder + metadata
  participant IO as bomio

  U->>C: aibomgen-cli scan ./repo
  C->>S: Scan(dir)
  S-->>C: discoveries (model ID, file, line, rule)
  C->>G: BuildPerDiscovery(discoveries, options)
  loop each model
    G->>F: model API, README, file tree
    F->>HF: GET /api/models/{id}, /{id}/resolve/{rev}/README.md, /api/models/{id}/tree/{rev}
    HF-->>F: JSON, Markdown
    G->>F: dataset API and README, for each dataset the model card names
    G->>B: build BOM from the registry
  end
  G-->>C: one BOM per model
  C->>IO: WriteOutputFiles(dir, format, spec)
  IO-->>U: dist/<model>.aibom.cdx.json
```

`enrich` reads a BOM, optionally refetches the same Hub data, and applies user values through the same registry. `vuln-scan` reads a BOM and fetches only the file trees. `validate`, `completeness` and `merge` read BOMs and make no network calls.

## Trust boundaries

| Input | Trust | Handling |
| --- | --- | --- |
| Files in the scanned repository | Untrusted | Read only, never executed. Hidden, dependency (`node_modules`), virtual-env and build directories are skipped. Only strings that look like Hugging Face IDs become model references. |
| BOM files given to `validate`, `completeness`, `merge`, `enrich`, `vuln-scan` | Untrusted | Decoded by cyclonedx-go; JSON is checked against the embedded CycloneDX schema. All readers are fuzzed ([testing.md](testing.md#fuzzing)). |
| Hugging Face Hub responses | Untrusted | Values are copied into BOM fields as text, never interpreted. README text is stripped of code, HTML and images and capped in length. Requests have a timeout (`--hf-timeout`, default 10 s). |
| Hugging Face token | Secret | Taken from `HF_TOKEN`, the config file or `--hf-token`. Sent only as an `Authorization` header to the configured endpoint; never logged or written to a BOM. |
| Config file and `AIBOMGEN_*` variables | Trusted (set by the user) | `--hf-base-url` / `HF_ENDPOINT` decides where requests, and the token, go. |

## Build and release

```mermaid
flowchart LR
  PR[Pull request] --> CI
  subgraph CI [Checks on every PR]
    build["build.yml: tidy, vet, golangci-lint,<br/>tests with race detector and coverage floor,<br/>govulncheck, smoke test, zizmor"]
    codeql["codeql.yml: Go and Actions"]
    dep["dependency-review.yml"]
  end
  CI --> main[main]
  main --> scorecard[OpenSSF Scorecard]
  main -- "tag vX.Y.Z" --> rel
  subgraph rel [release.yml]
    t[tests and govulncheck] --> gr["GoReleaser: binaries for 6 platforms,<br/>archives, Syft SBOM per archive, checksums"]
    gr --> sign[cosign keyless signature of checksums.txt]
    sign --> prov[SLSA build provenance]
  end
  rel --> gh["GitHub release<br/>notes from CHANGELOG.md"]
```

See [releasing.md](releasing.md) for how to cut and verify a release, and [testing.md](testing.md) for what each check does.
