# Security Policy

Nephele operates in a high-trust security domain (Android `DevicePolicyManager` / Managed Profile provisioning and declarative isolation enforcement). Security controls are treated as first-class architectural invariants.

## Reporting a Vulnerability

Please report suspected vulnerabilities privately via **GitHub Security Advisories** (Private Vulnerability Reporting) on this repository. Do **not** open public GitHub issues for undisclosed vulnerabilities.

When reporting, include:

- The affected surface ($\Sigma_1$ CI/Supply-Chain, $\Sigma_2$ Go Core, $\Sigma_3$ ADB/FS Substrates, or $\Sigma_4$ Android DPC/Bridge).
- Deterministic reproduction steps or proof-of-concept input.
- Observed impact against Nephele security invariants (especially User-0 inviolability, confinement bypass, privilege escalation, or supply-chain tampering).

## Core Security Guarantees

- **Inviolable User-0 Boundary:** Nephele never issues destructive, suspension, or wipe operations against Android Primary User `0`.
- **Zero Secrets in Repository (Class 0 Quarantine):** Keystores, signing keys, tokens, `.env` files, and private host metadata are strictly forbidden from commits and PR workflows. Any accidentally exposed credential triggers immediate human-only revocation.
- **Supply-Chain Hardening:** All GitHub Actions are pinned to 40-character commit SHAs, PR workflows execute with zero secrets and minimal read-only permissions, and release artifacts require reproducible builds with cryptographic provenance.
- **Threat Model Anchor:** See `docs/sec-graph/vulnerability-surfaces.md` for the living Vulnerability Surface Graph ($\Sigma_1 \dots \Sigma_4$).
