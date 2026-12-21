# Nephele — Software Requirements Specification

> Date: 2026-12-21 | Status: Active | Scope: Implementation-agnostic black-box behavioral, security, and quality requirements (`Class C — Spatial-Exempt`) traceable to `docs/prd.md`. Normative keywords `MUST`, `MUST NOT`, and `SHALL` are interpreted strictly per BCP 14 (RFC 2119 / RFC 8174).

## 1. System Scope, Black-Box Context & Traceability Anchors

Nephele is a local-first Android profile isolation control plane that validates declarative isolation policies, computes idempotent reconciliation plans against observed Android user/profile state, executes approved profile operations through either a native Android Device Policy Controller (DPC) boundary or an ADB host boundary, and verifies drift without an external MDM server (`[AUTHORIAL]`). Its black-box boundary accepts declarative policy manifests, CLI commands, and native Android provisioning callbacks, and emits deterministic action plans, structured JSON or text diagnostics, exit codes, and OS profile state transitions (`[OBSERVED]` for CLI walking skeleton; `[AUTHORIAL]` for full reconciliation and Android DPC boundary). Structural module decomposition is intentionally omitted here and delegated to `ARCHITECTURE.md`; product intent is anchored in `docs/prd.md`.

## 2. External Interfaces

- **REQ-INT-01** (`P0` | Source: `docs/prd.md` §2): WHEN an operator invokes the CLI with `--json`, the system SHALL emit a single valid UTF-8 JSON object to `stdout` with zero interleaved non-JSON prose. *Fit Criterion:* 100% of `--json` invocations parse cleanly with a strict JSON parser. *Verification:* `Test`.
- **REQ-INT-02** (`P0` | Source: `docs/spec-graph/ci-cd-and-dag-laws.md` §3): The system SHALL map every CLI termination deterministically onto exit code `0` (success), `1` (unexpected runtime or OS failure), or `2` (contract, input, or security-invariant violation). *Fit Criterion:* Automated positive and negative CLI tests observe exact exit codes `0`, `1`, and `2` across 100% of error classes. *Verification:* `Test`.
- **REQ-INT-03** (`P0` | Source: `docs/prd.md` §3): WHEN invoked on an Android 12+ (API 31+) device to create an isolated profile, the native controller SHALL initiate the official OS managed-profile provisioning flow (`ACTION_PROVISION_MANAGED_PROFILE`) after confirming `isProvisioningAllowed` returns `true`. *Fit Criterion:* Provisioning intent resolves to system `ManagedProvisioning` and completes with `RESULT_OK` on physical API 31+ hardware. *Verification:* `Demonstration`.
- **REQ-INT-04** (`P1` | Source: `docs/prd.md` §2): WHEN an operator runs read-only status or drift inspection, the system SHALL report observed profile IDs, allowlisted packages, and policy drift without mutating device or filesystem state. *Fit Criterion:* Pre- and post-inspection state digests remain 100% byte-identical. *Verification:* `Test`.

## 3. Functional Requirements

- **REQ-FUNC-01** (`P0` | Source: `docs/prd.md` §2): WHEN given a declarative isolation policy manifest and an observed profile state snapshot, the system SHALL compute a deterministic, ordered reconciliation plan containing only the minimal operations required to converge observed state to desired state. *Fit Criterion:* Identical inputs produce byte-identical serialized plans across 100 consecutive runs. *Verification:* `Test`.
- **REQ-FUNC-02** (`P0` | Source: `docs/prd.md` §2): WHILE observed profile state already satisfies the declared isolation policy, the system SHALL emit an empty no-op plan (`T(T(x)) == T(x)`). *Fit Criterion:* Re-running reconciliation immediately after convergence produces zero mutation actions. *Verification:* `Test`.
- **REQ-FUNC-03** (`P0` | Source: `docs/prd.md` §3): WHEN an operator activates package isolation for an allowlisted Android application in a provisioned secondary or managed profile, the system SHALL enable the existing signed package inside that target profile without modifying or re-signing the APK binary. *Fit Criterion:* Target package launches inside the isolated profile and authenticates with Google Play Services while retaining its original OEM/vendor signature. *Verification:* `Demonstration`.
- **REQ-FUNC-04** (`P1` | Source: `docs/prd.md` §3): WHEN an operator triggers freeze or unfreeze on an isolated profile or allowlisted package, the system SHALL toggle execution availability strictly within the target profile while leaving Primary User 0 unaffected. *Fit Criterion:* Frozen app background execution halts in the target profile and resumes cleanly upon unfreeze with zero Primary User 0 side effects. *Verification:* `Demonstration`.
- **REQ-FUNC-05** (`P0` | Source: `docs/prd.md` §5): WHEN an operator executes rollback on a Nephele-managed profile ID (`> 0`), the system SHALL remove the target profile and its recorded state cleanly with zero residual artifacts on Primary User 0. *Fit Criterion:* Target profile ID disappears from OS user listing and Primary User 0 accounts, apps, and storage digests remain 100% unchanged. *Verification:* `Demonstration`.

## 4. Unwanted Behavior & Security Requirements

- **REQ-SEC-01** (`P0` | Source: `docs/sec-graph/vulnerability-surfaces.md` §1): IF any policy manifest, CLI argument, reconciliation plan, or rollback request targets Android Primary User `0` or any user ID `<= 0`, THEN the system SHALL reject the operation fail-closed with contract exit code `2` and perform zero mutations. *Fit Criterion:* 100% of adversarial tests targeting user IDs `0`, `-1`, and `-10` fail closed with exit code `2` and zero side effects. *Verification:* `Test`.
- **REQ-SEC-02** (`P0` | Source: `docs/sec-graph/vulnerability-surfaces.md` §1): IF an Android package identifier is empty, exceeds `255` characters, starts with `-`, has fewer than two dot-separated segments, or contains any character outside ASCII letters, digits, underscore, and dot, THEN the system SHALL reject it fail-closed with exit code `2` prior to any OS or ADB dispatch. *Fit Criterion:* 100% of command-injection, traversal, and malformed package test vectors return exit code `2`. *Verification:* `Test`.
- **REQ-SEC-03** (`P0` | Source: `docs/sec-graph/vulnerability-surfaces.md` §1): IF a host-side execution driver dispatches device commands, THEN the system SHALL pass arguments strictly via non-shell `argv` arrays and MUST NOT invoke a subshell (`sh -c`). *Fit Criterion:* Static inspection and adversarial argument tests confirm zero shell interpretation. *Verification:* `Inspection`.
- **REQ-SEC-04** (`P0` | Source: `docs/sec-graph/vulnerability-surfaces.md` §1): IF a filesystem persistence operation receives a relative traversal (`..`), absolute escape, or symlink escaping the confined state root, THEN the system SHALL reject the write fail-closed and leave prior persisted state intact via atomic replacement. *Fit Criterion:* 100% of path-traversal and symlink-escape tests fail closed with zero partial writes. *Verification:* `Test`.
- **REQ-SEC-05** (`P0` | Source: `docs/sec-graph/vulnerability-surfaces.md` §1): IF an Android component inside the native controller is not explicitly required to receive system DPC broadcasts, THEN the manifest SHALL declare it non-exported (`android:exported="false"`) and guard the admin receiver with `BIND_DEVICE_ADMIN`. *Fit Criterion:* Manifest static inspection confirms zero unguarded exported internal components. *Verification:* `Inspection`.
- **REQ-SEC-06** (`P0` | Source: `docs/sec-graph/vulnerability-surfaces.md` §3): IF a repository commit or CI workflow introduces an unpinned GitHub Action, `pull_request_target`, external Go dependency in core, or secret/host-path leak, THEN the mechanical invariant guard SHALL fail closed with exit code `2`. *Fit Criterion:* Automated invariant suite passes with exit `0` on compliant trees and exit `2` on injected violations. *Verification:* `Test`.

## 5. Non-Functional Quality Requirements

- **REQ-NFR-01** (`P0` | ISO 25010: Performance Efficiency | Source: `docs/prd.md` §5): The local Tier-1 verification suite SHALL complete in `<= 30` seconds on a standard Linux VPS host. *Fit Criterion:* Measured wall-clock execution time of `make verify` is `<= 30s` across 3 consecutive runs. *Verification:* `Test`.
- **REQ-NFR-02** (`P0` | ISO 25010: Reliability & Integrity | Source: `docs/spec-graph/ci-cd-and-dag-laws.md` §3): Two independent clean static builds of the CLI binary from the same commit SHALL produce byte-identical SHA-256 digests. *Fit Criterion:* `make double-build` exits `0` with identical 64-hex SHA-256 hashes. *Verification:* `Test`.
- **REQ-NFR-03** (`P0` | ISO 25010: Maintainability & Safety | Source: `docs/axioms-graph/engineering-charter.md` §2): The core policy and reconciliation logic SHALL compile and pass race-checked tests (`go test -race`) with zero OS, network, or Android runtime dependencies. *Fit Criterion:* Import-graph inspection confirms zero forbidden imports and `go test -race` passes with 0 data races. *Verification:* `Test`.
- **REQ-NFR-04** (`P1` | ISO 25010: Flexibility & Compatibility | Source: `docs/prd.md` §3): Public release version outputs and tags SHALL conform strictly to 3-part SemVer (`^\d+\.\d+\.\d+(-rc\.\d+)?$`) with zero 4-part internal staging counters exposed. *Fit Criterion:* Regex validation against `version --json` and release tags passes 100%. *Verification:* `Test`.

## 6. Environment Assumptions & Domain Constraints

- **ASM-01** (`Source: docs/prd.md` §4): Target Android devices run stock or AOSP-compatible Android 12+ (API 31+) with Managed Profile provisioning enabled by the device manufacturer.
- **ASM-02** (`Source: docs/prd.md` §4): Android 12+ restricts Managed Profiles to at most one per Primary User; devices already hosting a corporate Work Profile cannot provision a second Managed Profile and must fall back to standard Secondary Users.
- **ASM-03** (`Source: docs/prd.md` §4): The human operator explicitly reviews and approves the Android OS provisioning consent screen and maintains exclusive custody of release APK signing keys outside the repository.
- **ASM-04** (`Source: docs/spec-graph/ci-cd-and-dag-laws.md` §3): ADB-based fallback operations require an active authorized ADB transport (USB or Wi-Fi debugging); offline mobile-data operation relies exclusively on the native Android DPC controller.

## 7. Verification Matrix & Orthogonal Spec Map

- **Automated Tier-1 Oracle (`P0` CLI, Security & Invariants):** `make verify` (`go test -race ./...`, `scripts/check-invariants.sh`, `actionlint`, `zizmor` Gear 1) and `make double-build` verify `REQ-INT-01`, `REQ-INT-02`, `REQ-SEC-01`, `REQ-SEC-02`, `REQ-SEC-06`, `REQ-NFR-01`, `REQ-NFR-02`, and `REQ-NFR-03`.
- **Orthogonal Technical Specifications:** CI/CD, supply-chain, and Git DAG evidence contracts live in `docs/spec-graph/ci-cd-and-dag-laws.md`; threat surfaces ($\Sigma_1 \dots \Sigma_4$) live in `docs/sec-graph/vulnerability-surfaces.md`; structural module boundaries live in `ARCHITECTURE.md`; product thesis lives in `docs/prd.md`.
- **Deferred Verification (`v0.1.0`–`v0.3.0`):** `REQ-FUNC-01`, `REQ-FUNC-02`, `REQ-SEC-03`, and `REQ-SEC-04` are verified by unit/mock suites in `v0.1.0`–`v0.2.0`; `REQ-INT-03`, `REQ-FUNC-03`, `REQ-FUNC-04`, `REQ-FUNC-05`, and `REQ-SEC-05` are verified on physical Android 12+ hardware in `v0.3.0`.

<!-- meta:start -->
```yaml
id: NEPHELE-INF-SRS
title: "Nephele — Software Requirements Specification"
node_type: leaf
layer: infometria
mutability: living
domain: nephele
created_at_utc: 2026-12-21T16:47:00Z
updated_at_utc: 2026-12-21T16:47:00Z
governed_by:
  - "docs/axioms-graph/engineering-charter.md"
  - "docs/prd.md"
  - "galdra/skills/infometry/srs/SKILL.md"
status: active
```
<!-- meta:end -->
