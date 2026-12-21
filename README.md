# Nephele

**Local-First Android Device Policy Controller (DPC) & Declarative Profile Isolation Control Plane.**

Nephele decouples sovereign multi-identity Android isolation (AOSP 12 / API 31+) from centralized corporate MDM servers and opaque imperative app cloners. A deterministic, zero-I/O Go reconciliation core compiles and verifies declarative isolation manifests into idempotent `ActionPlan` operations, executed through interchangeable thin substrates: a minimal Kotlin AOSP DPC shell (`DeviceAdminReceiver` + `DevicePolicyManager`) and a hardened ADB fallback driver.

## Core Design Principles

- **Pure 0-I/O Reusable Invariants (`internal/core/`):** Zero external Go dependencies and zero OS/network/Android imports in Layer 0; identical verification on Linux VPS, GitHub Actions CI, and Android ARM64.
- **Inviolable User-0 Law:** Every policy, plan, driver, and rollback path mechanically blocks any mutation, wipe, suspension, or deletion targeting Android Primary User `0`.
- **Thin Native Shell (`android/`):** Minimal Kotlin boundary implementing only AOSP-mandated `DeviceAdminReceiver`, `PROVISION_MANAGED_PROFILE`, and `DevicePolicyManager` execution.
- **Supply-Chain & OPSEC Hardening:** Full 40-char SHA pinned GitHub Actions, `actionlint` + two-gear `zizmor`, SSH-signed commits + DCO 1.1, and reproducible static builds.

## Repository Map

- `ARCHITECTURE.md` — Living layer topology and dependency boundaries.
- `SECURITY.md` — Vulnerability reporting, threat boundaries, and Class 0 secret quarantine.
- `CONTRIBUTING.md` — Daily developer workflow and Staff-level Git DAG commit/PR evidence contract.
- `docs/axioms-graph/engineering-charter.md` — Foundational charter and Galdra child-system governance.
- `docs/spec-graph/ci-cd-and-dag-laws.md` — CI/CD parity, supply-chain rules, and DAG evidence laws.
- `docs/sec-graph/vulnerability-surfaces.md` — Vulnerability Surface Graph ($\Sigma_1 \dots \Sigma_4$) and $\Delta\Sigma$ triggers.
- `stg-prx-graphs/goals.md` — Plane 1 live strategic radar.

## Verification

```sh
make verify
```
