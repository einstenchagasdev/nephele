# Nephele — Agent Entrypoint

Mandatory operational entrypoint for AI coding agents and human contributors working on **Nephele** (Local-First Android DPC & Declarative Profile Isolation Control Plane).

## 1. Mandatory Reading Order

Before planning, editing, or auditing any artifact in this repository, read these anchors in order:

1. **Child-System Charter:** `docs/axioms-graph/engineering-charter.md` — technical category, identity problem, reusable-invariant layer rules, full `goals -> stg -> prx -> critic` lifecycle, and `Critic != Sec` triggers.
2. **CI/CD & DAG Evidence Laws:** `docs/spec-graph/ci-cd-and-dag-laws.md` — mandatory commit/PR problem-solution-methodology-proof structure, Tier 1/2/3 verification parity, and GitHub Actions supply-chain controls.
3. **Security Surface Graph:** `docs/sec-graph/` — threat model and $\Delta\Sigma$ trust boundaries (DPC, `DevicePolicyManager`, JNI/`gomobile`, ADB, filesystem confinement, APK signing).
4. **Live Radar:** `stg-prx-graphs/goals.md` — current sealed baseline $(a, b, c, 0)$, active WIP lock, and next objective.
5. **Architecture Map:** `ARCHITECTURE.md` (once materialized) — civic overview of modules and boundaries.

## 2. Non-Negotiable Repository Invariants

- **Strict English-Only Substrate:** Author 100% of code, identifiers, comments, commits, PRs, schemas, and documentation strictly in English regardless of prompt language.
- **Deterministic Container Predicate:**
  - Root civic files (`README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE`) MUST contain **zero** internal YAML Backmatter.
  - `docs/*-graph/` and `stg-prx-graphs/` files MUST start on Line 1 with `# <Title>`, contain zero Markdown tables outside fenced code blocks, and terminate with valid flat-YAML Backmatter (`meta:start` .. `meta:end`) matching the Line-1 H1 title.
- **Stack & Layer Acyclicity:** Zero Next.js, zero React, zero Python. Maintain shallow 1-level categorization inside `internal/` with strictly acyclic imports, zero external Go dependencies and zero I/O inside `internal/core/`, sole `os.Exit` inside `cmd/nephele/`, and zero business logic inside the thin Kotlin `android/` DPC shell.
- **Inviolable User-0 Law:** Never emit or execute any operation that deletes, wipes, suspends, or mutates Android Primary User `0`.
- **DAG Immutability & Separation of Powers:** Never silently modify `mutability: frozen` or `mutability: sealed` documents, never expand declared `write_scope` ($W(s_i)$), never emit `-crt.md` files (append Critic verdicts under `## Critic Verdict Log` in `a.b.c.d-prx.md`), and never self-certify without Out-of-Band mechanical verification.
- **Security Trigger Discipline (`Critic != Sec`):** Any $\Delta\Sigma \neq \varnothing$, CVE, pre-release gate, or mutation under `.github/workflows/**`, `.githooks/**`, `scripts/**`, or `SECURITY.md` triggers independent `sec` auditing.

## 3. Verification & Human Sovereign Signatory

Run local mechanical verification before handoff once CI scaffolding is active:

```sh
make verify
```

Never claim unexecuted remote CI runs, scanners, or on-device checks as passed; record them verbatim as `UNCERTIFIED: <reason>`. No agent may push signed public tags, open external PRs, or publish releases without explicit Human Sovereign Signatory approval.
