# Pure 0-I/O Go Reconciliation Core with Thin Kotlin Android DPC Shell

> Date: 2026-12-21 | Status: Accepted | Scope: Foundational Type 1 architectural decision (`node_type: adr`) governing Nephele's core-vs-substrate split between a portable zero-I/O Go control plane and a minimal Kotlin Android Device Policy Controller shell.

## 1. Y-Statement Executive Summary

In the context of building a sovereign, verifiable Android 12+ profile isolation control plane without external MDM servers, facing AOSP's mandatory JVM/ART `DeviceAdminReceiver` requirement alongside the need for fast, deterministic, emulator-free verification of policy and security invariants on a Linux VPS and in GitHub Actions, we decided for a pure 0-I/O Go reconciliation core paired with a minimal Kotlin Android DPC shell (via `gomobile` `.aar`) and an interchangeable ADB host driver, and neglected a pure Kotlin monolith, a raw ADB-only CLI, and APK repackaging, to achieve portable reusable invariants, millisecond `go test -race` verification, and dual-substrate execution, accepting that the build pipeline must maintain a `gomobile`/JNI boundary and a two-language CI toolchain.

## 2. Context & Drivers

- **Active Forces:**
  - `[OBSERVED]` Android 12+ (API 31+) requires an installed APK declaring a `DeviceAdminReceiver` (`BIND_DEVICE_ADMIN`) to act as Profile Owner via `ACTION_PROVISION_MANAGED_PROFILE`; shell scripts or standalone native binaries cannot claim Profile Owner status.
  - `[OBSERVED]` Google Play Services OAuth and Play Integrity verify vendor APK signatures; repackaging or re-signing target apps breaks authentication immediately.
  - `[OBSERVED]` Primary development executes on a headless Linux VPS while authoritative Android builds execute in GitHub Actions, requiring rapid local verification without an Android emulator.
  - `[AUTHORIAL]` Keeping policy parsing, diff reconciliation, and User-0 security invariants decoupled from Android APIs enables reuse across Android DPC, ADB fallback, and future host-level isolation targets.
- **Ranked Decision Drivers:** (1) Mechanical verifiability and reuse of core invariants without Android runtime overhead; (2) Native offline mobile-data provisioning on Android 12+ via official AOSP `DevicePolicyManager`; (3) Zero-dependency supply-chain minimalism in Layer 0; (4) Strict containment of Android-specific complexity to a thin, auditable shell.
- **Decision Class:** `type_1_irreversible` (high reversal cost once Go core packages, FFI bridge contracts, and Gradle/GitHub Actions pipelines are established).
- **Named Decision Maker:** Repository Maintainer (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **$H_0$ — Status Quo (Rely on Imperative Cloners like Shelter/Island or Manual OS Users):**
  - *Good, because:* Zero engineering or maintenance effort; Shelter and Island already provision a single Managed Profile reliably.
  - *Bad, because:* Configuration remains manual, imperative, non-reproducible, and lacks declarative drift auditing, policy-as-code history, or verifiable build provenance.
- **Option 1 — Pure Kotlin Android Application (All Logic Inside Android JVM/ART):**
  - *Good, because:* Single language and single Gradle build with zero FFI/JNI bridge overhead and direct access to `DevicePolicyManager` types.
  - *Bad, because:* Couples policy mathematics and security invariants to the Android/Gradle ecosystem, prevents native zero-dependency Linux CLI and ADB host execution from the same codebase, and slows VPS-side verification loops.
- **Option 2 — Pure Go CLI Using Raw ADB Only (No Android APK):**
  - *Good, because:* Single-language Go binary with zero Android SDK or Gradle build complexity.
  - *Bad, because:* Fails completely on mobile data without Wi-Fi debugging (`adb pair` requires Wi-Fi on Android 12) and creates orphan managed profiles lacking a real Profile Owner, breaking Play Store provisioning.
- **Option 3 — Pure 0-I/O Go Core + Minimal Kotlin Android DPC Shell (`gomobile` `.aar`) + ADB Host Driver:**
  - *Good, because:* Isolates 100% of policy, reconciliation, and User-0 security invariants in zero-dependency pure Go (`go test -race` in seconds on VPS/CI) while satisfying AOSP's mandatory `DeviceAdminReceiver` contract offline via a minimal Kotlin shell and supporting ADB fallback through the same `ActionPlan` contract.
  - *Bad, because:* Introduces a narrow `gomobile`/FFI serialization boundary and requires GitHub Actions to coordinate both Go and Android Gradle toolchains.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **Option 3** and place 100% of declarative policy parsing, idempotent desired-vs-observed reconciliation, diagnostic triad mapping, and User-0 security invariants inside pure 0-I/O Go (`internal/core/`), expose a narrow byte/JSON bridge (`internal/bridge/mobile/`) compiled as an `.aar` in GitHub Actions, and restrict `android/` to a thin Kotlin DPC shell with zero business logic. The tie-breaking driver is Driver #1 paired with Driver #2: only Option 3 simultaneously delivers emulator-free pure-Go invariant verification and legitimate offline Android 12+ Managed Profile ownership.

```text
internal/core/          # Layer 0: pure 0-I/O Go invariants (policy, reconcile, secmodel, diag)
  ├── internal/bridge/  # Layer 1A: gomobile narrow byte/JSON FFI boundary -> Android .aar
  └── internal/substrate/ # Layer 1B: hardened ADB + atomicfs host adapters
android/                # Thin Kotlin shell: DeviceAdminReceiver + DPM executor (0 business logic)
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive Consequences:** Core invariants compile and pass race-checked tests in ~1 second on VPS and CI with zero third-party Go dependencies; both Android DPC and ADB drivers share one deterministic `ActionPlan` engine; Layer 0 remains portable beyond Android.
- **Negative Consequences & Operational Limits (Anti-Sunny-Day):** Maintainers must manage `gomobile` version compatibility alongside Go toolchain upgrades; crossing the Go-to-Kotlin boundary requires explicit JSON/byte serialization rather than direct object sharing; and end-to-end Android DPC behavior still requires Tier 3 verification on physical API 31+ hardware because unit tests cannot emulate OEM `ManagedProvisioning` quirks.
- **Security Surface Delta ($\Delta\Sigma$):** **Non-empty ($\Delta\Sigma \neq \varnothing$)** — introduces $\Sigma_4$ (`android/` DPC receiver + `internal/bridge/mobile/` FFI boundary) alongside $\Sigma_2$ (pure Go core) and $\Sigma_3$ (ADB substrate) in `docs/sec-graph/vulnerability-surfaces.md`. Triggers mandatory `sec` oversight: `android:exported="false"` on internal components, `BIND_DEVICE_ADMIN` guard, Gradle SHA-256 `verification-metadata.xml`, and release-only isolated APK signing.

## 6. Confirmation, Reversal Path & Review Trigger

- **Automated Confirmation (Fitness Functions):** `scripts/check-invariants.sh` (`make verify`) mechanically proves zero third-party dependencies in `go.mod`, zero I/O or sibling imports inside `internal/core/...` via `go list`, and zero `os.Exit` calls under `internal/` on every commit and PR; `make double-build` verifies deterministic Go builds; `v0.3.0` CI adds Gradle SHA-256 dependency verification and `.aar`/`.apk` build checks.
- **Reversal Path:** If `gomobile` proves brittle or incompatible with target Go/Android NDK releases, keep `internal/core/` intact for the CLI/ADB control plane and replace only the FFI bridge with either a clean C-ABI/JNI wrapper or a direct Kotlin port of the frozen `ActionPlan` JSON contract (preserving 100% of `docs/srs.md` black-box tests).
- **Review Trigger:** Re-evaluate immediately if (a) `gomobile bind` fails to build against a Go minor upgrade or Android API 35+ NDK for more than one release cycle, or (b) AOSP deprecates `ACTION_PROVISION_MANAGED_PROFILE` for local DPCs.

## 7. Causal Graph Links

- **Supersedes / Superseded By:** `none` (foundational ADR #1).
- **Governed By & Traces To:** `docs/axioms-graph/engineering-charter.md`, `docs/prd.md`, `docs/srs.md`, `docs/sec-graph/vulnerability-surfaces.md`, `ARCHITECTURE.md`.

<!-- meta:start -->
```yaml
id: NEPHELE-ADR-GO-CORE-THIN-KOTLIN-DPC
title: "Pure 0-I/O Go Reconciliation Core with Thin Kotlin Android DPC Shell"
node_type: adr
layer: infometria
mutability: living
domain: nephele
created_at_utc: 2026-12-21T16:57:00Z
updated_at_utc: 2026-12-21T16:57:00Z
governed_by:
  - "docs/axioms-graph/engineering-charter.md"
  - "docs/prd.md"
  - "docs/srs.md"
  - "galdra/skills/infometry/adr/SKILL.md"
depends_on:
  - "docs/sec-graph/vulnerability-surfaces.md"
status: active
```
<!-- meta:end -->
