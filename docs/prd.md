# Nephele — Product Requirements Document

> Date: 2026-12-21 | Status: Active | Scope: Foundational product thesis framing the problem world, falsifiable value proposition, fixed appetite, SVPG risks, KAOS assumptions, paired guardrails, and kill criteria prior to freezing ADRs and SRS.

## 1. Problem World & Epistemic Ledger

- **Affected Role:** Technical power users and independent engineers operating personal Android 12+ devices who must run multiple isolated identities of Google Play Services-coupled applications (such as AI assistants, work suites, and banking apps) on a single handset without surrendering device control to a corporate server.
- **Current Workarounds & Measurable Cost:**
  - *In-app account switching:* Forces all Google accounts into the same OS account manager, leaking cross-app identity across Gmail, Drive, and YouTube (`[OBSERVED]`).
  - *APK repackaging / third-party cloners:* Modifying package signatures breaks Google Play Services OAuth and Play Integrity verification, causing immediate login failure on signed Google apps (`[OBSERVED]`).
  - *Raw ADB profile creation:* Requires Wi-Fi debugging unavailable on mobile data and leaves managed profiles without an official Profile Owner, frequently breaking Play Store provisioning (`[OBSERVED]`).
  - *Imperative open-source cloners (e.g., Shelter/Island):* Successfully provision a single managed profile, but configuration is manual, non-reproducible, opaque to audit, and lacks declarative state verification or supply-chain provenance (`[OBSERVED]`).
- **Epistemic Ledger:**
  - `[OBSERVED]` Modern Android enforces cryptographic signature verification for Play Services OAuth and restricts managed profiles to one per primary user under official system provisioning.
  - `[OBSERVED]` Operators lack a declarative, reproducible, local-first way to define, verify, freeze, and roll back isolated profile state without a centralized MDM server.
  - `[AUTHORIAL]` Modeling personal Android profile isolation as verifiable declarative state with zero-trust supply-chain provenance will eliminate configuration drift and make multi-identity isolation auditable and repeatable across devices.

## 2. Value Thesis, Operator Job Stories & Press Release

- **Future-State Press Release:** Today, independent Android engineers can isolate secondary Google and high-trust application identities on a single Android 12+ handset without corporate MDM lock-in or manual, error-prone profile clicking. By expressing desired profile state in a single human-readable policy and applying it through a minimal, verifiable local controller, operators gain repeatable multi-identity isolation, one-tap freeze/unfreeze containment, and guaranteed protection of their primary user profile — backed by reproducible builds and auditable provenance.
- **Operator Job Stories:**
  - *When* I need a second isolated account for a Play-Services-coupled app on mobile data without Wi-Fi, *I want* to provision and populate an isolated managed profile deterministically, *so I can* keep credentials and history strictly separated from my primary identity.
  - *When* I switch devices or audit my phone's security posture, *I want* to verify that only explicitly declared packages exist in my isolated profile and that my primary user is untouched, *so I can* detect drift without manual inspection.
  - *When* an isolated experiment or account is no longer needed, *I want* a single reversible rollback path that leaves zero residue on my primary user, *so I can* test safely without risking personal data.
- **Strategic Intent:** Establish a sovereign, MDM-less, policy-as-code reference product for Android profile isolation that serves both real daily operator utility and Staff-level systems engineering provenance.

## 3. Macro Scope, Appetite, Rabbit Holes & Non-Goals

- **Design Regime:** `normal_design` for AOSP managed profile provisioning paired with `radical_design` for declarative local-first policy reconciliation (capping v1 scope strictly to core isolation proof).
- **Fixed Appetite:** Three bounded Minor delivery waves (`v0.1.0` core policy/reconciliation proof, `v0.2.0` host/device driver & rollback proof, `v0.3.0` minimal native Android provisioning boundary) before evaluating `v1.0.0` graduation.
- **High-Level Capabilities:** Declarative isolation policy validation, deterministic desired-vs-observed plan generation, strict primary-user protection, managed profile provisioning and package allowlisting, freeze/unfreeze lifecycle control, read-only drift audit, and clean rollback.
- **Pre-Patched Rabbit Holes:**
  - *Multi-work-profile illusion:* Android 12+ caps managed profiles at one per primary user; v1 embraces one managed profile for side-by-side isolation and delegates 3+ accounts to standard secondary Android users rather than fighting AOSP limits.
  - *APK repackaging temptation:* Explicitly prohibited; isolation relies strictly on official OS user/profile boundaries preserving original Google signatures.
  - *Keystore leakage in public CI:* Signing credentials are strictly excluded from repository history and PR workflows, isolated to human-approved release environments.
- **Explicit Non-Goals (with Reconsideration Triggers):**
  - *Centralized remote MDM fleet management* — reconsider only if multi-device enterprise synchronization becomes a validated operator demand post-`v1.0.0`.
  - *Root-only or custom-ROM kernel hacks* — reconsider only if AOSP deprecates `ACTION_PROVISION_MANAGED_PROFILE` for local DPCs.
  - *Web dashboard or cross-platform iOS support* — reconsider only after Android 12+ core isolation passes field validation.

## 4. Four Risks, KAOS Assumptions & Obstacle Matrix

- **Dominant Unanswered SVPG Risk:** `usability` paired with `feasibility` on real Android 12+ hardware (proving that a minimal native controller + declarative plan delivers faster, cleaner day-to-day isolation than imperative Shelter/Island workflows without friction). *Discovery Proof Required:* End-to-end provisioning, Play Store login, freeze/unfreeze, and zero-residue rollback verified on physical Android 12+ hardware.
- **Residual SVPG Risk Status:** `value` (partially retired via observed operator pain on multi-account Gemini isolation); `business_viability` (open-source MIT portfolio and personal utility — zero monetization dependency, governed strictly by security/OPSEC reputation).
- **Unenforceable KAOS Environmental Assumptions:**
  - The target device runs stock or AOSP-compatible Android 12+ (API 31+) with Managed Profile support enabled by the OEM.
  - The operator does not already have an employer-enforced Work Profile occupying the single AOSP managed-profile slot.
  - The operator manually approves the OS system provisioning consent screen and maintains custody of their own release signing key.
- **Critical Obstacles & Mitigations:**
  - *Obstacle 1 — OEM blocks or hides managed profile provisioning:* Detect availability before mutation and fail closed with a clear fallback path to standard secondary users.
  - *Obstacle 2 — Accidental destructive action targeting Primary User 0:* Enforce an unconditional, mechanically tested hard-deny invariant blocking any mutation to User 0 across all layers.
  - *Obstacle 3 — Supply-chain tampering in public repository:* Enforce SHA-40 pinned CI actions, reproducible builds, and human-gated releases.

## 5. Falsifiable Success Criteria, Guardrails & Reversibility

- **Primary GQM Success Metrics (Baseline: 2026-12-21, zero automated declarative isolation):**
  - *M1 (Isolation Reliability):* 100% of declared allowlisted packages (including Play-Services-coupled apps) authenticate independently in the isolated profile on physical Android 12+ hardware without touching Primary User 0.
  - *M2 (Reproducibility & Auditability):* 100% deterministic plan generation and byte-identical reproducible core builds across local and CI runs, with zero unpinned CI dependencies.
  - *M3 (Clean Reversibility):* 100% zero-residue teardown on rollback leaving Primary User 0 accounts, apps, and data unchanged.
- **Paired Guardrail Counter-Indicators:**
  - *Guardrail for M1:* Zero regressions in Primary User 0 stability or unintended cross-profile data leakage.
  - *Guardrail for M2:* Local verification runtime stays under 30 seconds so contributors never bypass pre-commit checks.
- **Governance & Reversibility:** Named Decider: Repository Maintainer (`einstenchagasdev`). Review Window: End of each Minor wave (`v0.1.0`, `v0.2.0`, `v0.3.0`). Pivot/Rollback Threshold: If physical Android 12+ provisioning fails to authenticate Play-Services-coupled apps cleanly in `v0.3.0`, halt `v1.0.0` graduation and pivot to pure ADB/secondary-user orchestration.

## 6. Adversarial Internal FAQs & Kill Criteria

- **Why build this when Shelter and Island already exist?** Shelter and Island solve imperative manual cloning, not declarative policy-as-code reconciliation, reproducible builds, automated drift auditing, or verifiable supply-chain provenance.
- **Why not just use raw ADB scripts?** Raw ADB requires Wi-Fi debugging unavailable on mobile data and creates orphan managed profiles without an official Profile Owner, frequently breaking Play Store authentication.
- **What if Google deprecates local DPC-first provisioning in future Android releases?** The declarative core is decoupled from Android; if AOSP closes DPC-first managed profiles, the same reconciliation core can target Private Space (Android 15+) or secondary users.
- **Top 3 Reasons This Product Fails:** (1) Native Android provisioning UX proves too brittle across OEMs; (2) Declarative overhead exceeds the friction of manual cloning for daily use; (3) Maintenance burden of Android SDK/Gradle updates stalls delivery.
- **Measurable Kill Criteria:** Archive or pivot the Android DPC track if after two bounded spikes on physical Android 12+ hardware (a) Play Services OAuth fails inside the provisioned profile, or (b) rollback leaves measurable residue on Primary User 0.

## 7. Infometria Bridge

- **Constitutional Charter:** `docs/axioms-graph/engineering-charter.md`
- **CI/CD & DAG Evidence Laws:** `docs/spec-graph/ci-cd-and-dag-laws.md`
- **Vulnerability Surface Graph:** `docs/sec-graph/vulnerability-surfaces.md`
- **Architectural Decisions:** `docs/adr-graph/` (next: Go core + thin Kotlin DPC ADR)
- **System Requirements:** `docs/srs.md` (next in 1-file-per-commit documentation wave)
- **Live Execution Radar:** `stg-prx-graphs/goals.md`

<!-- meta:start -->
```yaml
id: NEPHELE-INF-PRD
title: "Nephele — Product Requirements Document"
node_type: leaf
layer: infometria
mutability: living
domain: nephele
created_at_utc: 2026-12-21T16:41:00Z
updated_at_utc: 2026-12-21T16:41:00Z
governed_by:
  - "docs/axioms-graph/engineering-charter.md"
  - "galdra/skills/infometry/prd/SKILL.md"
status: active
```
<!-- meta:end -->
