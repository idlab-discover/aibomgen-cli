# Requirements

aibomgen-cli finds the Hugging Face models and datasets that a software project uses and describes them in a CycloneDX AI Bill of Materials (AIBOM). Its users are developers and compliance staff who must document the AI components of a product, for example under the Cyber Resilience Act, and CI pipelines that do this on every build. [aibomgen-cli-action](https://github.com/CRA-tools/aibomgen-cli-action) runs it in GitHub Actions, and [aibomgen-cli-dashboard](https://github.com/CRA-tools/aibomgen-cli-dashboard) runs its library in the browser.

The [README](../README.md#commands) documents every command and flag. [docs/mapping/](mapping/README.md) is the detailed specification: it lists, for every AIBOM field, where its value comes from.

## Functional requirements

| ID | Requirement | Command and main flags | Verified by |
| --- | --- | --- | --- |
| F1 | Detect Hugging Face model and dataset references in a source tree: Python and notebooks, YAML, JSON, Markdown front matter, shell scripts, Dockerfiles and JavaScript/TypeScript. Record where each was found and the requested revision. | `scan [dir]` | `pkg/aibomgen/scanner` tests (`scanner_test.go`, `occurrence_test.go`, `revision_test.go`) on `targets/` |
| F2 | For each detected model, fetch its metadata from the Hugging Face Hub (API, model card, security scan) and write one CycloneDX AIBOM, with linked dataset components, as JSON or XML, in CycloneDX 1.0 to 1.7 (default 1.7; ML-BOM fields need 1.5 or later). | `scan`, `generate [model-id...]`, `-o`, `-f json\|xml`, `--spec`, `--no-security-scan`, `--hf-*` | `internal/fetcher`, `internal/builder`, `internal/metadata`, `pkg/aibomgen/generator` and `pkg/aibomgen/bomio` tests; CI smoke test |
| F3 | Let the user pick models interactively from a Hub search. | `generate --interactive` | `internal/fetcher/model_search_test.go`; manual |
| F4 | Score the completeness of an AIBOM, for the model and each dataset, and list missing required and optional fields. | `completeness [file]`, `--json` | `pkg/aibomgen/completeness` tests, `FuzzCheck`; CI smoke test |
| F5 | Validate an AIBOM: CycloneDX JSON schema, unique and resolvable bom-refs, a minimum completeness score, required fields and vulnerabilities in strict mode. Exit `0` valid, `1` error, `2` invalid. | `validate [file]`, `--strict`, `--min-score`, `--fail-severity`, `--json` | `pkg/aibomgen/validator` tests, `FuzzValidateData`; `cmd/aibomgen-cli/root_test.go`; CI smoke test |
| F6 | Fill missing fields of an existing AIBOM, interactively or from a YAML file, after refetching the Hub metadata. | `enrich [file]`, `--file`, `--required-only`, `--min-weight`, `--refetch`, `-y` | `internal/enricher` golden tests; `internal/metadata/apply_test.go` |
| F7 | Look up the Hub security scan of every model and dataset in an AIBOM, report it, and optionally write the findings into the BOM as CycloneDX vulnerabilities. | `vuln-scan [file]`, `--enrich`, `-y`, `--json` | `pkg/aibomgen/vulnscan` tests, `internal/builder/security_builder_test.go` |
| F8 | Merge one or more AIBOMs into an SBOM from another tool (Syft, Trivy), keeping the SBOM's application as the main component. | `merge [aibom...] --sbom -o`, `--no-deduplicate` | `pkg/aibomgen/merger` tests, `FuzzMerge` |
| F9 | Read every command's flags from a config file and `AIBOMGEN_*` environment variables, with command-line flags taking precedence. | `--config`, global `-q`, `-v`, `--no-input` | `cmd/aibomgen-cli/root_test.go` |
| F10 | Offer the core logic as a Go library, so other tools can generate, read, validate, score and merge AIBOMs. | `pkg/aibomgen/*` | Package tests and runnable examples on [pkg.go.dev](https://pkg.go.dev/github.com/idlab-discover/aibomgen-cli) |

## Non-functional requirements

| ID | Requirement | How it is met |
| --- | --- | --- |
| N1 | **Network.** The tool only contacts the configured Hugging Face endpoint (default `https://huggingface.co`). `validate`, `completeness` and `merge` make no network calls; the CycloneDX schemas are embedded. | [architecture.md](architecture.md#trust-boundaries) |
| N2 | **Offline mode.** `--hf-mode dummy` (hidden) builds a fully populated AIBOM without network access, for demos and tests. | CI smoke test |
| N3 | **Secrets.** The Hugging Face token is read from `HF_TOKEN`, config or a flag, sent only as an `Authorization` header to the HF endpoint, and never logged or written into a BOM. | `internal/fetcher/client.go` |
| N4 | **Standards.** Output is CycloneDX JSON or XML in the requested spec version (default 1.7) and passes the official schema for that version. | `validate` schema check; `bomio` tests per spec version |
| N5 | **Reproducible output.** Scanning the same tree gives the same BOM, apart from serial number and timestamp. | Sorted scan output; scanner tests |
| N6 | **Stable API.** `pkg/aibomgen/*` follows semantic versioning; `internal/` is not a public API. Before 1.0.0, breaking changes are possible in minor versions and are listed in the [release notes](https://github.com/idlab-discover/aibomgen-cli/releases). | Go module rules |
| N7 | **Platforms.** Release binaries for Linux, macOS and Windows on amd64 and arm64; `go install` with Go 1.27 or later. | [.goreleaser.yaml](../.goreleaser.yaml) |
| N8 | **Scriptable.** Results on stdout, logs and prompts on stderr, `--json` output, meaningful exit codes, no prompts without a terminal. | [README](../README.md#global-flags) |
| N9 | **Robust input.** Any file passed as a BOM is rejected with an error or reported as invalid, never a crash or hang. | Fuzz tests, see [testing.md](testing.md#fuzzing) |
| N10 | **Supply chain.** Releases are built in CI, signed with cosign and carry SBOMs and build provenance. | [releasing.md](releasing.md) |
| N11 | **Quality gates.** Every change passes lint, tests with a coverage floor, vulnerability scans and workflow checks before merge. | [testing.md](testing.md) |

## Out of scope

- Model weights and files are not downloaded or analysed; the security status comes from the Hugging Face Hub's own scanners.
- Model hubs other than Hugging Face.
- Signing or attesting the generated AIBOMs: do that in the pipeline that publishes them.
