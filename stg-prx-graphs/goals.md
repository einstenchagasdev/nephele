# Nephele — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Nephele odometer state $(a, b, c, d)$, WIP locks, Rumelt diagnosis, GQM KPIs, guardrails, and handoff pointers to Plane 2 houses without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Main Baseline:** `0.0.0` (Genesis sealed on `main` at `adbb4e3`, live GitHub Actions Run `50844114310` PASS in 31s)
- **Active Branch / WIP Lock:** `main` documentation materialization phase (`WIP = 1`, strictly 1 file per atomic signed commit)
- **Active Security Posture:** Day-1 Public-Safe verified (`docs/sec-graph/vulnerability-surfaces.md`, SSH Ed25519 `verified: true`)
- **Genesis Elapsed Time Benchmark:** `41m 57s` from directory skeleton creation (`2026-12-21T15:36:35Z`) to live public GitHub Actions `Verify` green (`2026-12-21T16:18:32Z`); `49m 09s` from Staff-level architectural pivot (`2026-12-21T15:29:23Z`).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Android 12+ multi-identity isolation for Play-Services-coupled apps (such as Gemini) requires a legitimate `DevicePolicyManager` DPC, yet existing options force either corporate MDM lock-in or opaque imperative cloners lacking declarative reconciliation and supply-chain verification.
- **Guiding Policy:** Prove CI/CD, OPSEC, and pure 0-I/O Go invariant foundations first (`v0.0.0`, now sealed), materialize core infometry documentation one file per commit (`docs/prd.md`, `docs/srs.md`, foundational ADRs, `v0/0-stg.md`), then build the declarative policy/reconciliation kernel (`v0.1.0`), host/ADB substrate (`v0.2.0`), and minimal Kotlin AOSP DPC shell built in GitHub Actions (`v0.3.0`) before `v1.0.0` graduation.
- **Coherent Action:** Enforce Local == CI mechanical parity (`make verify`), strict User-0 inviolability, SHA-40 pinned Actions, and Staff-level 5-dimension Git DAG evidence on every commit via `.githooks/commit-msg`.

## 3. Active Objectives (`G-01` to `G-04`) — GQM KPIs, Guardrails & Appetite

```text
- G-01: Seal v0.0.0 Genesis Walking Skeleton, Day-0 Sec & Local == CI Parity
  house: .b -> 0.0.0 (Genesis Baseline)
  gqm_question: Do charter, CI/CD laws, sec-graph, pure Go core walking skeleton, and hardened Local == CI guards pass 100% locally and on GitHub Actions?
  baseline: 2026-12-21T15:36:35Z — fresh repository skeleton under Galdra Rev 12 Output A child topology
  kpi: 100% pass on make verify (gofmt, go vet, go test -race, scripts/check-invariants.sh, actionlint, zizmor Gear 1/2), double-build SHA-256 identity, and live GitHub Actions Verify green on signed commits
  guardrail: 0 third-party Go deps, 0 I/O imports in internal/core/, 0 os.Exit outside cmd/nephele/, 0 unpinned Actions, 0 OPSEC leaks; breach blocks genesis seal
  appetite: 1 bounded genesis cycle (completed in 41m 57s from skeleton to live CI green)
  state: sealed
  open: none
  d_pulse: 3/3 genesis commits sealed on main (ceab4eb, 24e359e, adbb4e3); live GitHub Actions Run 50844114310 (Job 156923701583) PASS in 31s; GitHub commit signature verified: true
  path: stg-prx-graphs/v0/

- G-02: Materialize Core Infometry Docs & Deliver Pure 0-I/O Policy/Reconcile Kernel (v0.1.0)
  house: .b -> 0.1.0 (Core Kernel Minor)
  gqm_question: Are docs/prd.md, docs/srs.md, foundational ADRs, and v0/0-stg.md materialized 1-file-per-commit, and do internal/core/policy and internal/core/reconcile emit deterministic idempotent ActionPlans while mathematically blocking User-0 mutations?
  baseline: 2026-12-21T16:18:32Z — v0.0.0 sealed on main; infometry docs queued 1 file per commit
  kpi: 100% pass on conformance and adversarial negative tests, go test -race, fuzzing with 0 panics, and 1-file-per-commit signed DAG documentation trail
  guardrail: 0 OS/net/exec imports in internal/core/ and 0 User-0 guard regressions
  appetite: 1 closed Minor cycle (docs 1-file-per-commit + 2-3 write-disjoint .d slices)
  state: active
  depends: 0.0.0
  open: materialize docs/prd.md (Commit 1 of docs wave), then docs/srs.md, foundational ADR, and stg-prx-graphs/v0/0-stg.md
  d_pulse: 0/0 code slices started (documentation materialization active)
  path: stg-prx-graphs/v0/0.1/

- G-03: Deliver Hardened ADB & AtomicFS Substrates + Runtime Engine (v0.2.0)
  house: .b -> 0.2.0 (Substrate & Engine Minor)
  gqm_question: Do internal/substrate/{adb,atomicfs} and internal/runtime/{engine,audit} execute ActionPlans with AND confinement, command-injection resistance, and deterministic rollback?
  baseline: 2026-12-21 — substrate/ and runtime/ empty awaiting 0.2-stg.md
  kpi: 100% pass on mock ADB driver tests, os.OpenRoot escape negative tests, and rollback idempotency proofs
  guardrail: 0 sh -c invocations, 0 unvalidated package IDs, and 0 partial writes on exit 2
  appetite: 1 closed Minor cycle (2-3 .d slices)
  state: candidate
  depends: 0.1.0
  open: complete G-02 and freeze 0.2-stg.md
  d_pulse: 0/0 slices started
  path: stg-prx-graphs/v0/0.2/

- G-04: Deliver Thin Kotlin Android DPC Shell & Reproducible GitHub Actions APK Build (v0.3.0)
  house: .b -> 0.3.0 (Android DPC Boundary Minor)
  gqm_question: Does GitHub Actions compile internal/bridge/mobile AAR and a minimal Kotlin DeviceAdminReceiver APK with SHA-256 Gradle verification and Tier 3 on-device managed profile isolation?
  baseline: 2026-12-21 — android/ shell directories scaffolded awaiting 0.3-stg.md
  kpi: Green GitHub Actions AAR + APK build with verification-metadata.xml, zizmor pedantic clean, and physical Android 12+ Tier 3 proof
  guardrail: 0 business logic in Kotlin shell, 0 signing keys in PR workflows, and 0 User-0 mutations
  appetite: 1 closed Minor cycle + Tier 3 hardware proof
  state: candidate
  depends: 0.2.0
  open: complete G-03 and freeze 0.3-stg.md
  d_pulse: 0/0 slices started
  path: stg-prx-graphs/v0/0.3/
```

<!-- meta:start -->
```yaml
id: NEPHELE-STG-GOALS-RADAR
title: "Nephele — Strategic Goals Radar"
node_type: hub
layer: estratografia
mutability: living
domain: nephele
created_at_utc: 2026-12-21T16:04:00Z
updated_at_utc: 2026-12-21T16:30:00Z
governed_by:
  - "docs/axioms-graph/engineering-charter.md"
  - "galdra/skills/engagement/stg/goals/SKILL.md"
status: active
```
<!-- meta:end -->
