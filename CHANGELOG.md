# Changelog

All notable changes to Nephele are documented in this file following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html) (strict 3-part SemVer in public releases).

## [Unreleased]

### Added

- Initial child-system constitutional charter (`docs/axioms-graph/engineering-charter.md`) and CI/CD + Git DAG evidence laws (`docs/spec-graph/ci-cd-and-dag-laws.md`).
- Day-0 Vulnerability Surface Graph (`docs/sec-graph/vulnerability-surfaces.md`), `SECURITY.md`, and civic governance root (`README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `CONTRIBUTING.md`, `LICENSE`).
- Pure 0-I/O Go walking skeleton (`internal/core/diag/`, `internal/core/secmodel/`, `cmd/nephele/`) enforcing the `0 / 1 / 2` exit triad and inviolable User-0 protection.
- Local == CI verification pipeline (`Makefile`, `scripts/check-invariants.sh`, `.githooks/pre-commit`, `.github/workflows/ci.yml`) with OPSEC leak scanning, layer acyclicity proofs, SHA-40 pinned actions, `actionlint`, and two-gear `zizmor`.
