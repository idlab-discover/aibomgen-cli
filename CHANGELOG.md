# Changelog

All notable changes to aibomgen-cli are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/). Before 1.0.0, a minor version may contain breaking changes; they are marked **Breaking**.

The release workflow publishes the section of a version as its GitHub release notes (see [docs/releasing.md](docs/releasing.md)).

## [Unreleased]

## [0.3.1] - 2026-12-14

### Security

- Build with Go 1.27.5. v0.3.0 was built with Go 1.27.1, whose standard library has reachable vulnerabilities in `net/http` and `encoding/json`: GO-2026-6859, GO-2026-7038, GO-2026-7049, GO-2026-7051 and GO-2026-7052. Upgrade if you use the v0.3.0 binaries.

### Fixed

- `validate` no longer recompiles the CycloneDX JSON schema for every BOM: validation takes 0.4 ms per BOM instead of 17 ms.

### Added

- Fuzz tests for every reader of user-supplied BOMs: `FuzzReadBOM`, `FuzzValidateData`, `FuzzCheck` and `FuzzMerge`.
- Runnable examples for each `pkg/aibomgen/*` package on pkg.go.dev.
- Release assets include the build provenance as `aibomgen-cli_<version>.intoto.jsonl`.
- Project documentation: [requirements](docs/requirements.md), [architecture](docs/architecture.md), [testing](docs/testing.md), [releasing and verifying releases](docs/releasing.md), [MAINTAINERS.md](MAINTAINERS.md) and this changelog.

### Changed

- Dependency updates, among them bubbletea v2.3.0, lipgloss v2.1.1, fang v2.1.0 and golang.org/x/text v0.45.0.
- CI: CodeQL also analyses the workflows, pull requests get a dependency review, and the coverage floor is 60%.

## [0.3.0] - 2026-10-08

### Added

- `validate` checks JSON BOMs against the official CycloneDX schema (1.2 to 1.7, embedded, no network), reports duplicate bom-refs as errors and dangling references as warnings, and reports vulnerabilities; `--fail-severity` sets the lowest severity that fails `--strict` (#64, #66).
- `validate` exit codes: `0` valid, `1` error, `2` invalid BOM (#66).
- Global `-q/--quiet`, `-v/-vv` and `--no-input`; `--json` on `validate`, `completeness` and `vuln-scan`; a `version` command (#71).
- Richer AIBOMs: model card considerations and descriptions from README sections, inputs and outputs from the pipeline tag, base models as `pedigree.ancestors`, standard CycloneDX `evidence`, license URLs, all `model-index` metrics, dataset tags and lifecycles (#49, #58).
- Signed releases: per-archive CycloneDX SBOMs, a cosign-signed `checksums.txt` and build provenance attestations (#62).

### Changed

- **Breaking:** output files are named `<model-ref>.aibom.cdx.json` (or `.xml`), and `generate`/`scan -o` is a directory. Input format is detected from the content (#63).
- **Breaking:** commands take their input as a positional argument; `--log-level`, `--strategy`, `--no-preview`, input `--format`, `--output-format` and `validate --check-model-card` are removed; `-y/--yes` confirms `enrich` and `vuln-scan --enrich` (#71).
- **Breaking:** the `aibomgen.type`, `aibomgen.evidence` and `aibomgen.path` properties are replaced by the standard `evidence` block, and completeness scores shift because of the new scored fields (#58).
- The generator takes its dependencies through an injectable interface (#72).
- Built with Go 1.27.

### Fixed

- `AIBOMGEN_*` environment overrides apply regardless of `--config` (#13).
- Models not found on Hugging Face no longer produce an empty BOM (#31).
- `--spec 1.5` output validates against the 1.5 schema; queued Hugging Face scans are not reported as vulnerabilities; the release runs the tests first (#59).
- `config/defaults.yaml` no longer contains developer-specific input paths; config errors are reported cleanly (#70).

## [0.2.1] - 2026-04-23

### Changed

- README installation and uninstallation instructions, and package documentation for pkg.go.dev.

## [0.2.0] - 2026-04-23

### Changed

- **Breaking:** the Go module is renamed to `github.com/idlab-discover/aibomgen-cli`.

## [0.1.4] - 2026-04-21

### Added

- Hugging Face security scan results for models and datasets, as CycloneDX vulnerabilities.
- A CycloneDX SBOM in the release.

### Fixed

- `merge` converts the legacy `metadata.tools` representation to components.
- Built with Go 1.25.8 and the stable charm v2 libraries.

## [0.1.3] - 2026-03-18

### Fixed

- The tool version in generated BOMs is read from the module build info.

[Unreleased]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.1.4...v0.2.0
[0.1.4]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/idlab-discover/aibomgen-cli/compare/v0.1.2...v0.1.3
