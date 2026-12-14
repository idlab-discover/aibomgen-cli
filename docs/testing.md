# Testing and quality checks

Every pull request to `main` runs the checks below; `main` only accepts changes through pull requests that pass the required `build` check. Results are public: [Actions](https://github.com/idlab-discover/aibomgen-cli/actions), [code scanning](https://github.com/idlab-discover/aibomgen-cli/security/code-scanning), [OpenSSF Scorecard](https://scorecard.dev/viewer/?uri=github.com/idlab-discover/aibomgen-cli) and [releases](https://github.com/idlab-discover/aibomgen-cli/releases).

## Running the tests

```bash
go test -race ./...                       # unit tests, examples, fuzz seed corpus
go test -race -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1
golangci-lint run                         # see .golangci.yml
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

The tests need no network: Hugging Face responses come from `httptest` servers and fixed dummy fetchers.

## Unit tests

| Area | Tests |
| --- | --- |
| Detection | `pkg/aibomgen/scanner`: every detection rule, positional and keyword forms, revisions, occurrences with line numbers, on the sample repositories in `targets/`. |
| Hub client | `internal/fetcher`: API, README and tree fetchers against `httptest` servers, error handling (401, 404, timeouts), README section extraction. |
| BOM assembly | `internal/builder` and `internal/metadata`: each field's sources and presence check, licences, pedigree, evidence, dataset links, security findings. `mapping_docs_test.go` fails when [docs/mapping/](mapping/README.md) and the registry disagree. |
| Reading and writing | `pkg/aibomgen/bomio`: JSON and XML round trips, downgrades to every spec version, file naming. |
| Checks | `pkg/aibomgen/completeness`, `validator` (schema, refs, vulnerabilities), `vulnscan`, `merger`. |
| Commands | `cmd/aibomgen-cli`: config loading, verbosity, input arguments, JSON output. `internal/enricher`: golden files of the interactive forms. |
| Examples | Each `pkg/aibomgen/*` package has `Example` functions. They run as tests and appear on [pkg.go.dev](https://pkg.go.dev/github.com/idlab-discover/aibomgen-cli). |

## Fuzzing

Everything that reads input a user controls has a native Go fuzz test:

| Fuzz test | Package | Input |
| --- | --- | --- |
| `FuzzReadBOM` | `pkg/aibomgen/bomio` | arbitrary bytes as a BOM file, JSON or XML |
| `FuzzValidateData` | `pkg/aibomgen/validator` | arbitrary bytes, strict mode |
| `FuzzCheck` | `pkg/aibomgen/completeness` | any decodable BOM |
| `FuzzMerge` | `pkg/aibomgen/merger` | any decodable BOM, merged into itself |
| `FuzzParseModelRef` | `pkg/aibomgen/generator` | model references such as `org/name@rev` |

Seeds are the dummy AIBOM (JSON and XML), a minimal BOM of each format and an empty input. CI runs the seeds as part of `go test`. Before a release, or after changing one of these packages, fuzz locally; [CONTRIBUTING](../.github/CONTRIBUTING.md#fuzzing) has the command. Each target has run for 5 minutes without failures.

## Smoke test

CI builds the binary, runs `scan --hf-mode dummy` (no network), and runs `validate --strict` and `completeness` on the result.

## Checks on every pull request

| Check | Workflow | What it does | Blocks merge |
| --- | --- | --- | --- |
| `go mod tidy -diff`, `go vet` | `build.yml` | Module files are tidy; vet finds no issues. | yes (`build`) |
| golangci-lint | `build.yml` | Linters in [.golangci.yml](../.golangci.yml), errcheck, govet, staticcheck, unused, ineffassign, bodyclose, noctx and godot. | yes (`build`) |
| Tests | `build.yml` | `go test -race` with a coverage floor of 60% (about 63% today). | yes (`build`) |
| govulncheck | `build.yml`, `release.yml` | No known vulnerability in a reachable dependency or standard library function. | yes (`build`) |
| Smoke test | `build.yml` | See above. | yes (`build`) |
| zizmor | `build.yml` | Security audit of the workflows; findings go to code scanning. | yes (`build`) |
| CodeQL | `codeql.yml` | Static analysis of the Go code and the workflows, weekly and on every PR. | via code scanning rules |
| Dependency review | `dependency-review.yml` | Fails when a PR adds a dependency with a known high or critical vulnerability. | when required |
| OpenSSF Scorecard | `scorecard.yml` | Weekly supply chain assessment, published on scorecard.dev. | no |
| Dependabot | `dependabot.yml` | Grouped weekly updates for Go modules and actions, after a 7-day cooldown. | no |

All actions are pinned to a commit SHA, and every workflow starts with read-only permissions.
