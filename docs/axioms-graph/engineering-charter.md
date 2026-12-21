# Nephele — Child-System Engineering Charter

> Scope: Foundational constitutional axiom for Nephele as an Output A Authorial Child Project under Galdra Graph Engineering, defining the system technical category, core identity problem, reusable-invariant layer boundaries, engagement lifecycle, and independent security oversight (`Critic != Sec`).

## 1. Technical Category & Core Identity Problem

- **Technical Category:** Local-First Android Device Policy Controller (DPC) and Declarative Profile Isolation Control Plane (MDM-less Managed Profile Provisioner and Policy-as-Code Reconciliation Engine).
- **Identity Problem:** On modern Android (AOSP 12 / API 31+), isolating authentication and local data for Google Play Services-coupled applications (such as Gemini, banking apps, and work suites) cannot be achieved by APK repackaging because altering package signatures breaks Google OAuth and Play Integrity verification. The legitimate OS mechanism is a Managed Profile governed by `DevicePolicyManager`, yet existing ecosystems force a false dichotomy between centralized corporate MDM servers and opaque, imperative cloning apps lacking declarative state reconciliation, reproducible builds, and supply-chain verification.
- **Architectural Thesis:** Nephele decouples sovereign multi-identity Android isolation from external MDM infrastructure and brittle imperative UI flows by modeling profile lifecycle, package allowlists, cross-profile boundaries, and attack-surface containment as declarative state reconciled by a deterministic, zero-I/O Go core executed through interchangeable thin substrates (Android Kotlin DPC shell and ADB fallback).

## 2. Reusable-Invariant Architecture & Stack Discipline

Nephele strictly avoids Next.js, React, and Python in its runtime and build substrate. Every package follows shallow 1-level categorization inside `internal/` with mechanically verified acyclic imports:

- **Layer 0 (`internal/core/` — Pure 0-I/O Reusable Invariants):** Zero external Go dependencies and zero `os/exec`, `net/*`, `syscall`, or Android imports. Houses `diag/` (unified `0 / 1 / 2` exit triad), `policy/` (declarative isolation manifest AST, parser, canonical normalizer), `reconcile/` (pure desired-vs-observed idempotent `ActionPlan` diffing), and `secmodel/` (attack-surface invariants and inviolable User-0 protection). Compiles and tests identically on Linux VPS, GitHub Actions CI, and Android ARM64.
- **Layer 1A (`internal/bridge/mobile/` — FFI Boundary):** `gomobile`-compatible narrow byte/JSON bridge importing only `internal/core/`, exporting the pure reconciliation kernel as an `.aar` artifact for Android.
- **Layer 1B (`internal/substrate/` — Host & Device Adapters):** Imports only `internal/core/`. Houses hardened `adb/` execution (inspection, fallback provisioning, rollback) and `atomicfs/` (`os.OpenRoot` confinement + POSIX `write-fsync-rename` + SHA-256 verification).
- **Layer 2 (`internal/runtime/` — Orchestration & Audit):** Imports `internal/core/` and `internal/substrate/`. Executes `ActionPlan` against any driver with deterministic rollback logs (`engine/`) and runs read-only drift/compliance checks (`audit/`).
- **Layer 3 (`cmd/nephele/` — CLI Entrypoint):** Holds the sole `os.Exit` call translating `*diag.Error` into `0 / 1 / 2` exit codes.
- **Thin Native Shell (`android/` — Minimal Kotlin AOSP DPC Boundary):** Contains strictly zero business logic; implements only the mandatory AOSP `DeviceAdminReceiver`, `PROVISION_MANAGED_PROFILE` flow, `DevicePolicyManager` execution adapter, and minimal native trigger UI consuming the Go core `.aar`.
- **Inviolable User-0 Law:** No policy, action plan, driver, or rollback path may ever delete, wipe, suspend, or mutate Android Primary User `0` identity state.

## 3. Child-System Topology & Container Predicate

As a Galdra **Output A (Authorial Child Project)**, Nephele enforces Zero Knowledge Duplication by binding externally to Galdra universal skills via `governed_by:` metadata rather than copying `skills/` into this repository. Every Markdown file is governed strictly by its container:

- **Civic Zone (Repository Root outside `*-graph(s)/`):** `README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE`. Human/market-facing, zero internal YAML Backmatter.
- **Singular Infometry Graphs (`docs/*-graph/`):** `docs/axioms-graph/`, `docs/adr-graph/`, `docs/spec-graph/`, `docs/sec-graph/`. Timeless product truth in strict English, Line-1 `# H1`, Zero-Table formatting, `kebab-case` filenames without numeric prefixes, valid flat-YAML footer Backmatter, and immutability once frozen/sealed.
- **Temporal Execution Plane (`stg-prx-graphs/` outside `docs/`):** Plural episodic graphs (`goals.md` + `v<a>/a-stg.md` + `v<a>/a.b/`), separated from `docs/` so operational state never contaminates timeless infometry.

## 4. Engagement Lifecycle (`goals` -> `stg` -> `prx` -> `critic`)

- **Plane 1 Radar (`stg-prx-graphs/goals.md`, 0 numeric segments, `mutability: living`):** Projects the live sealed `main` baseline $(a, b, c, 0)$, active WIP locks, Rumelt diagnosis, GQM KPIs, guardrails, and pointers to Plane 2 houses without duplicating internal specs (*Golden Coupling Rule*).
- **Odometer Compiler ($v = (a, b, c, d) \in \mathbb{N}_0^4$):** Sealed states on `main` enforce $d = 0$; construction states on `release/a.b` or hotfix branches enforce $d \ge 1$ with $(a, b, c)$ phase-locked. Only sealed $(a, b, c, 0)$ states open new work, always resetting $d = 1$.
- **Major (`v<a>/a-stg.md`, 1 number) & Minor (`v<a>/a.b/a.b-stg.md`, 2 numbers):** Major defines Epoch Space (global laws $L(v)$, compatibility, `0.x -> 1.0.0` graduation); Minor opens additive capability ($\tau(\Delta) = .b$) gated by empirical pain, $H_0$/ACH falsification, disposable spikes, and structural checks before freezing `a.b-stg.md`.
- **Patch (`v<a>/a.b/a.b.c-stg.md`, 3 numbers):** Reactive defect or CVE contraction exclusively against sealed `main` ($d = 0$), requiring a zero-write pre-contract Diagnostic Probe, strict $S(v') = S(v) \land L(v') = L(v) \land D(v') \subsetneq D(v)$, and mandatory fail-before-fix proof (with Single-Atom Patch $k = 1$ fast-path for surgical fixes `<= 4` files). Pre-seal defects during $d \ge 1$ advance `.d` with `fixes: a.b.c.d` and never increment `.c`.
- **Development Atomization (`a.b.c.d-{stg,prx}.md`, 4 numbers):** Two-file execution dyad with strictly zero `-crt.md` files. Enforces exact coverage, write-disjoint parallelism ($W(s_i) \cap W(s_j) = \emptyset$, max 4 workers in isolated `git worktree` checkouts with serial merge queue, bounded sequential loop by default), and build monotonicity.
- **Three Zero-Token Mechanical Locks & Four-Verdict Read-Only Critic:** Before invoking any LLM Critic, the Coordinator enforces frozen `-stg.md` `sha256sum` immutability, `write_scope` containment ($\Delta W \subseteq W(s_i)$), and Out-of-Band Tier 1 verification (`exit 0`). Clean-context zero-write Critics append verdicts verbatim under `## Critic Verdict Log` inside `a.b.c.d-prx.md` using four closed verdicts (`PASS`, `FAIL_SCOPE`, `FAIL_IMPL` with anti-loop escalation at attempt 2 and hard cap 3, `FAIL_SPEC` immediate hard halt). Terminal `d_max` seals only after Tier 2 verification and Macro-Critic `PASS`, resetting $d \to 0$ on `main`.

## 5. Independent Security Oversight (`Critic != Sec`) & Surface Graph

Security auditing operates as a physically separated fifth power (`0` source-code edits, `0` deployment execution, `0` Git push authority) anchored to Nephele Vulnerability Surface Graph (`docs/sec-graph/`):

- **Four Mandatory Entry Triggers:** (1) any ADR or `-stg.md` declaring a non-empty Security Surface Delta ($\Delta\Sigma \neq \varnothing$ across DPC, `DevicePolicyManager`, JNI/`gomobile`, ADB, filesystem, or APK signing boundaries), (2) pre-release and pre-CD promotion gates (`vX.Y.Z-rc.N` -> `vX.Y.Z`), (3) newly disclosed Go stdlib, Android/Gradle, OS, or GitHub Action CVEs, and (4) any change to `.github/workflows/**`, `.githooks/**`, `scripts/**`, or `SECURITY.md`.
- **Non-Negotiable Controls:** Full 40-char SHA pinning on Actions, minimal workflow `permissions:`, two-gear `zizmor` + `actionlint`, Gradle SHA-256 `verification-metadata.xml`, `govulncheck`, dual-layer `AND` confinement (in-memory LangSec validation AND kernel `os.OpenRoot`), Class 0 human-only secret quarantine, and honest `UNCERTIFIED: <reason>` reporting whenever a remote check or scanner has not been empirically executed.

<!-- meta:start -->
```yaml
id: NEPHELE-AXIOM-ENGINEERING-CHARTER
title: "Nephele — Child-System Engineering Charter"
node_type: leaf
layer: infometria
mutability: living
domain: nephele
created_at_utc: 2026-12-21T15:56:00Z
updated_at_utc: 2026-12-21T15:56:00Z
governed_by:
  - "galdra/docs/axioms-graph/separation-of-powers.md"
  - "galdra/docs/axioms-graph/document-substrate.md"
  - "galdra/docs/spec-graph/child-topologies.md"
  - "galdra/skills/engagement/stg/goals/SKILL.md"
  - "galdra/skills/engagement/sec/supply-chain-and-ci/SKILL.md"
status: active
```
<!-- meta:end -->
