# Nephele — Agent Entrypoint

Mandatory operational entrypoint for AI coding agents and human contributors working on **Nephele** (Local-First Android DPC & Declarative Profile Isolation Control Plane).

## 1. Mandatory Reading Order

Before planning, editing, or auditing any artifact in this repository, read these anchors in order:

1. **Child-System Charter:** `docs/axioms-graph/engineering-charter.md` — technical category, identity problem, reusable-invariant layer rules, full `goals -> stg -> prx -> critic` lifecycle, and `Critic != Sec` triggers.
2. **CI/CD & DAG Evidence Laws:** `docs/spec-graph/ci-cd-and-dag-laws.md` — mandatory commit/PR problem-solution-methodology-proof structure, Tier 1/2/3 verification parity, and GitHub Actions supply-chain controls.
3. **Security Surface Graph:** `docs/sec-graph/vulnerability-surfaces.md` — threat model and $\Delta\Sigma$ trust boundaries (DPC, `DevicePolicyManager`, JNI/`gomobile`, ADB, filesystem confinement, APK signing).
4. **Live Radar:** `stg-prx-graphs/goals.md` — current sealed baseline $(a, b, c, 0)$, active WIP lock, and next objective.
5. **Architecture Map:** `ARCHITECTURE.md` — civic overview of modules and boundaries.

## 2. Non-Negotiable Repository Invariants

- **Strict English-Only Substrate:** Author 100% of code, identifiers, comments, commits, PRs, schemas, and documentation strictly in English regardless of prompt language.
- **Deterministic Container Predicate:**
  - Root civic files (`README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE`) MUST contain **zero** internal YAML Backmatter.
  - `docs/*-graph/` and `stg-prx-graphs/` files MUST start on Line 1 with `# <Title>`, contain zero Markdown tables outside fenced code blocks, and terminate with valid flat-YAML Backmatter (`meta:start` .. `meta:end`) matching the Line-1 H1 title.
- **Stack & Layer Acyclicity:** Zero Next.js, zero React, zero Python. Maintain shallow 1-level categorization inside `internal/` with strictly acyclic imports, zero external Go dependencies and zero I/O inside `internal/core/`, sole `os.Exit` inside `cmd/nephele/`, and zero business logic inside the thin Kotlin `android/` DPC shell.
- **Inviolable User-0 Law:** Never emit or execute any operation that deletes, wipes, suspends, or mutates Android Primary User `0`.
- **DAG Immutability & Separation of Powers:** Never silently modify `mutability: frozen` or `mutability: sealed` documents, never expand declared `write_scope` ($W(s_i)$), never emit `-crt.md` files (append Critic verdicts under `## Critic Verdict Log` in `a.b.c.d-prx.md`), and never self-certify without Out-of-Band mechanical verification.
- **Security Trigger Discipline (`Critic != Sec`):** Any $\Delta\Sigma \neq \varnothing$, CVE, pre-release gate, or mutation under `.github/workflows/**`, `.githooks/**`, `scripts/**`, or `SECURITY.md` triggers independent `sec` auditing.

## 3. Mandatory 5-Dimension Reporting Contract (Commits, PRs & Agent Handoffs)

Every commit message (enforced mechanically by `.githooks/commit-msg`), every Pull Request (guided by `.github/PULL_REQUEST_TEMPLATE.md`), AND every agent handoff summary to the user MUST explicitly report these five dimensions:

1. **Problem:** Exact technical problem, architectural gap, or defect being solved.
2. **Applied Solution:** Exact mechanism implemented or modified and invariants preserved.
3. **Methodology Used & Concrete Grounding:** Only methodologies/standards genuinely executed (zero decorative citations), explaining *how* each methodology shaped the artifact and which anti-pattern or failure mode it concretely blocked (never a bare list of acronyms).
4. **Empirical Proof & Locations:** Exact commands, exit codes, test/log file paths, or CI runs proving efficacy (`UNCERTIFIED: <reason>` for any unexecuted remote or scanner check).
5. **Artifact Delta Inventory:** Explicit list of every file created, added, modified, or removed.

- **Strict Methodology Lock & Behavior-First Reporting:** Never deviate from explicitly declared methodologies unless authorized verbatim by the human operator. Frame commits, PRs, approvals, and test proofs around observable behavior, risk reduction, efficiency gains, and pragmatic formal invariants (e.g., finite state machines) rather than raw code jargon.

## 4. Verification & Human Sovereign Signatory

Run local mechanical verification before handoff:

```sh
make verify
```

Never claim unexecuted remote CI runs, scanners, or on-device checks as passed; record them verbatim as `UNCERTIFIED: <reason>`. No agent may push signed public tags, open external PRs, or publish releases without explicit Human Sovereign Signatory approval.
