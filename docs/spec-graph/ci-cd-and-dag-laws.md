# Nephele — CI/CD, Supply-Chain & Git DAG Evidence Laws

> Scope: Concrete operational specification governing Nephele Git DAG commit and PR evidence contracts, Staff-level problem/solution/methodology/proof reporting, Local == CI three-tier verification parity, GitHub Actions supply-chain hardening, reproducible Go AAR and Android APK builds, and automated DAG Forest Ranger invariants.

## 1. Git DAG as a Staff-Level Engineering Showcase

Every commit (`Commit as Self-Contained Bisectable Mechanism`) and every Pull Request or milestone DAG snapshot (`PR + CI/CD as Problem, Algorithm & Proof Manifest`) MUST document five mandatory dimensions so any external Staff/Principal reviewer can audit cause, method, and empirical efficacy directly from the Git history:

- **Problem Statement:** Precise description of the initial problem, architectural gap, defect, or threat boundary being solved — zero vague labels or unanchored cleanup claims.
- **Applied Solution:** Exact mechanism designed or modified, naming the invariants preserved and why this mechanism resolves the stated problem rather than masking symptoms.
- **Methodology Grounding (Anti-Decoration Rule):** Explicit citation of the engineering methodology or standard **genuinely applied** to produce the change (for example: Galdra Graph Engineering Odometer and `stg/prx/critic/sec`, LangSec lexical validation, AOSP Managed Provisioning contracts, SLSA v1.2, SemVer 2.0, DCO 1.1). Citing frameworks that were not actually executed in the workflow is strictly prohibited.
- **Empirical Proof & Verification Locations:** Exact commands executed, observed exit codes, test suites, log artifacts, file/line coordinates, or CI workflow run identifiers proving that the solution empirically resolved the target problem. Any remote CI, hardware, or scanner gate not yet executed MUST be recorded verbatim as `UNCERTIFIED: <reason>` — never claimed as passed.
- **Artifact Delta Inventory:** Explicit inventory of every artifact created, added, modified, or removed, bounded strictly within the declared `write_scope` ($W(s_i)$).

## 2. Git Identity, OPSEC & Signing Contract

- **Canonical Public Identity:** Local repository Git config MUST enforce the `noreply` GitHub email, SSH Ed25519 commit and tag signing (`gpg.format=ssh`, `commit.gpgsign=true`), and DCO 1.1 `Signed-off-by:` trailers.
- **Zero Metadata Leakage:** Zero personal private emails, zero local host paths or credentials in commit messages, zero committed ELF/APK binaries, and zero `.env` or secret material (Class 0 human-only quarantine on exposure).
- **Strict 3-Part Public SemVer:** Public tags (`vX.Y.Z` or `vX.Y.Z-rc.N`), `CHANGELOG.md`, and binary version outputs emit strictly 3-part SemVer; 4-part `.d` staging counters remain internal to `stg-prx-graphs/`.

## 3. Three-Tier Verification Pipeline (`Local == CI`)

Development occurs on the Linux VPS while authoritative release and Android builds run in GitHub Actions, enforcing strict Local == CI parity across three verification tiers:

- **Tier 1 — Mechanical Zero-Token Oracle (Pre-Commit, Every Commit & PR via `make verify`):**
  - Go formatting (`gofmt -l .` empty) and static analysis (`go vet ./...`).
  - Race-checked Go test suite (`go test -race -count=1 ./...`) covering `internal/core/` positive and negative invariants, `0 / 1 / 2` exit codes, and User-0 protection tests.
  - Mechanical repository invariant guard (`scripts/check-invariants.sh`) proving `internal/` layer acyclicity via `go list`, zero I/O imports inside `internal/core/`, zero third-party deps in core `go.mod`, zero `os.Exit` outside `cmd/nephele/`, container-aware Markdown/Backmatter compliance, and frozen/sealed DAG immutability.
  - Workflow and security linting (`actionlint`, `zizmor --offline --persona=regular`, `govulncheck ./...`; logged `UNCERTIFIED` locally if a binary is absent, mandatory green in CI).
- **Tier 2 — Reproducible Build & Clean-Room Closure (PR Merge / Release Candidate):**
  - Deterministic Go CLI static build (`CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid="`) verified by double-build SHA-256 equality.
  - Android native boundary build in GitHub Actions: Go core `.aar` via `gomobile bind` + Gradle build of `android/` verified against SHA-256 pinned `android/gradle/verification-metadata.xml` + Kotlin lint/unit checks.
  - Pre-release `zizmor --persona=pedantic --no-ignores` against online advisories and clean-room container verification with zero host state leakage.
- **Tier 3 — On-Device Empirical Proof (Post-Closure / Release Validation):**
  - Empirical validation on physical Android 12+ hardware (e.g., physical Android 12+ / API 31+ hardware) confirming clean `PROVISION_MANAGED_PROFILE` ownership, declarative package isolation (including Google Play Services / Gemini isolation), freeze/unfreeze idempotency, and zero-residue rollback preserving User `0`.

## 4. GitHub Actions Supply-Chain Hardening (`sec` Mandatory Gate)

Every file under `.github/workflows/` and `scripts/` MUST satisfy:

- **40-Character SHA Action Pinning:** Every `uses:` reference MUST pin an immutable 40-hex commit SHA (mutable tags like `@v4` or `@main` are blocking failures).
- **Least-Privilege Permissions:** Top-level `permissions: contents: read` by default; elevated permissions (`id-token: write`, `attestations: write`) isolated strictly to the single release signing job.
- **Zero Expression Injection & Anti-Deadlock:** Never interpolate untrusted GitHub event fields directly into `run:` blocks (always bind via sanitized `env:`); never attach root `on.pull_request.paths:` filters to branch-protection-required workflows.
- **Cryptographic Release Provenance:** Signed annotated tags, deterministic APK signing in isolated release job, `SHA256SUMS`, SPDX SBOM, and SLSA v1.2 build provenance attestations.

<!-- meta:start -->
```yaml
id: NEPHELE-SPEC-CICD-DAG-LAWS
title: "Nephele — CI/CD, Supply-Chain & Git DAG Evidence Laws"
node_type: spec
layer: infometria
mutability: living
domain: nephele
created_at_utc: 2026-12-21T15:56:00Z
updated_at_utc: 2026-12-21T15:56:00Z
governed_by:
  - "docs/axioms-graph/engineering-charter.md"
  - "galdra/docs/spec-graph/distribution-and-ci.md"
  - "galdra/skills/engagement/sec/supply-chain-and-ci/SKILL.md"
status: active
```
<!-- meta:end -->
