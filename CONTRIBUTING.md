# Contributing to Nephele

Nephele treats its Git DAG as a Staff-level engineering showcase. Every commit is a self-contained, bisectable mechanism, and every Pull Request is an empirical proof manifest.

## Local Setup

Configure repository hooks and verify your toolchain before making changes:

```sh
git config core.hooksPath .githooks
make verify
```

## Commit & PR Evidence Contract

Every commit and Pull Request MUST adhere to `docs/spec-graph/ci-cd-and-dag-laws.md`:

- **Signed Identity & DCO:** Commits must be SSH/GPG signed, use a public `noreply` email, and carry a `Signed-off-by:` DCO 1.1 trailer.
- **Five Mandatory Dimensions:** State (1) the exact Problem, (2) the Applied Solution, (3) the Methodology genuinely applied (no decorative citations), (4) Empirical Proofs and artifact locations (logging `UNCERTIFIED: <reason>` for unexecuted remote gates), and (5) the Artifact Delta Inventory.
- **Strict English Substrate:** All code, identifiers, comments, commits, and documentation are authored strictly in English.
- **Security Surface Gate (`Critic != Sec`):** Any change touching `.github/workflows/**`, `.githooks/**`, `scripts/**`, `SECURITY.md`, or expanding $\Delta\Sigma$ in `docs/sec-graph/vulnerability-surfaces.md` requires independent security review before merge.
