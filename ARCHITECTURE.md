# Nephele — System Architecture Overview

Nephele separates portable isolation policy mathematics from OS-specific execution drivers using shallow 1-level categorization inside `internal/` and mechanically verified acyclic imports.

## Layer Topology (Strictly Acyclic)

```text
cmd/nephele/                [Layer 3] Sole os.Exit translating *diag.Error -> exit 0/1/2
  ├── internal/runtime/     [Layer 2] ActionPlan executor (engine/) & drift audit (audit/)
  ├── internal/substrate/   [Layer 1B] Hardened ADB (adb/) & confined FS (atomicfs/)
  ├── internal/bridge/      [Layer 1A] gomobile FFI boundary (mobile/) for Android AAR
  └── internal/core/        [Layer 0] Pure 0-I/O invariants (diag/, policy/, reconcile/, secmodel/)

android/                    [Thin Shell] Minimal Kotlin AOSP DPC (DeviceAdminReceiver + DPM)
```

## Non-Negotiable Structural Boundaries

- **Layer 0 Purity (`internal/core/`):** May import only pure Go standard library packages (strictly forbidding `os/exec`, `net/*`, `syscall`, and any sibling layer).
- **Zero External Go Dependencies in Core:** `go.mod` contains zero third-party `require` or `replace` entries for the Go core and CLI.
- **Single Exit Point:** Only `cmd/nephele/` may invoke `os.Exit`; all internal packages return structured `*diag.Error` values mapped deterministically to exit `0` (success), `1` (runtime/OS error), or `2` (contract/policy violation).
- **Anti-Dead-Folders Discipline:** Planned packages (`policy`, `reconcile`, `bridge/mobile`, `substrate/*`, `runtime/*`, `android/*`) are materialized with source files and tests strictly in the Minor milestone that introduces their real consumer.

## Normative References

- `docs/axioms-graph/engineering-charter.md` — Child-system constitutional charter.
- `docs/spec-graph/ci-cd-and-dag-laws.md` — CI/CD parity and Git DAG showcase specification.
- `docs/sec-graph/vulnerability-surfaces.md` — Trust boundaries ($\Sigma_1 \dots \Sigma_4$).
- `stg-prx-graphs/goals.md` — Active epoch radar and milestone sequence.
