## Problem

Describe the exact technical defect, architectural gap, or initial problem addressed by this PR.

## Applied Solution

Describe the exact mechanism introduced or modified and which repository invariants it preserves.

## Methodology Used

List only methodologies and standards genuinely executed in this change (no decorative citations):

- [ ] Galdra Graph Engineering (`goals` / `stg` / `prx` / `critic` / `sec`)
- [ ] Other (specify):

## Empirical Proof & Verification Locations

List exact commands, observed exit codes, test files, and artifact paths proving effectiveness (log `UNCERTIFIED: <reason>` for any unexecuted remote or hardware check):

- `make verify`:
- `make zizmor-pedantic`:
- `make double-build`:

## Artifact Delta Inventory

- Created:
- Modified:
- Removed:

## Security Surface Check (`Critic != Sec`)

- [ ] Evaluated against `docs/sec-graph/vulnerability-surfaces.md` ($\Sigma_1 \dots \Sigma_4$).
- [ ] Security Surface Delta ($\Delta\Sigma$): `none` or specify affected surface(s).
- [ ] Zero secrets, private emails, local host paths, or User-0 mutations introduced.
