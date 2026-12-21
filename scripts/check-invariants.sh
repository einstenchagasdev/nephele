#!/usr/bin/env bash
# Nephele Tier-1 mechanical repository invariant & OPSEC guard (0 Python).
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

FAIL=0
fail() {
  echo "[FAIL] $*" >&2
  FAIL=1
}
ok() {
  echo "[OK]   $*"
}

echo "=== Nephele Invariants & OPSEC Guard ==="

# 1. Zero external Go dependencies in go.mod
if grep -Eq '^[[:space:]]*(require|replace)[[:space:]]' go.mod; then
  fail "go.mod contains forbidden external require/replace directives"
else
  ok "go.mod has zero external Go dependencies"
fi

# 2. Layer-0 pure 0-I/O guard on internal/core/...
if [ -d internal/core ]; then
  CORE_IMPORTS="$(go list -f '{{.ImportPath}} {{join .Imports " "}}' ./internal/core/... 2>/dev/null || true)"
  if echo "${CORE_IMPORTS}" | grep -Eq '(^| )(os|os/exec|net|net/.*|syscall|io/fs|github\.com/einstenchagasdev/nephele/internal/(substrate|bridge|runtime)(/.*)?)( |$)'; then
    fail "internal/core/ violates pure 0-I/O boundary: ${CORE_IMPORTS}"
  else
    ok "internal/core/ imports are strictly pure 0-I/O"
  fi
fi

# 3. Zero os.Exit calls inside internal/
if grep -rn 'os\.Exit(' internal/ 2>/dev/null; then
  fail "os.Exit() is strictly forbidden under internal/ (sole entrypoint: cmd/nephele/)"
else
  ok "zero os.Exit() calls under internal/"
fi

# 4. Container-Predicate Markdown checks
CIVIC_FILES=(README.md ARCHITECTURE.md AGENTS.md CONTRIBUTING.md SECURITY.md CHANGELOG.md)
CIVIC_BAD=0
for f in "${CIVIC_FILES[@]}"; do
  [ -f "${f}" ] || continue
  if grep -q '<!-- meta:start -->' "${f}"; then
    fail "Civic root file ${f} must not contain internal YAML Backmatter"
    CIVIC_BAD=1
  fi
done
[ "${CIVIC_BAD}" -eq 0 ] && ok "Civic root files contain zero internal YAML Backmatter"

GRAPH_IDS_FILE="$(mktemp)"
trap 'rm -f "${GRAPH_IDS_FILE}"' EXIT
GRAPH_BAD=0
while IFS= read -r md; do
  [ -f "${md}" ] || continue
  first_line="$(head -n 1 "${md}")"
  if [[ "${first_line}" != "# "* ]]; then
    fail "${md}: Line 1 must start with '# <Title>'"
    GRAPH_BAD=1
  fi
  h1_title="${first_line#\# }"

  # Zero-Table check outside fenced code blocks
  if awk '
    /^```/ { in_fence = !in_fence; next }
    !in_fence && /^[[:space:]]*\|.*\|[[:space:]]*$/ { print NR ": " $0; found=1 }
    END { exit (found ? 0 : 1) }
  ' "${md}"; then
    fail "${md}: Markdown table forbidden inside graph container"
    GRAPH_BAD=1
  fi

  # Flat-YAML footer Backmatter check
  if ! grep -q '^<!-- meta:start -->$' "${md}" || ! grep -q '^<!-- meta:end -->$' "${md}"; then
    fail "${md}: missing required <!-- meta:start --> .. <!-- meta:end --> Backmatter"
    GRAPH_BAD=1
    continue
  fi

  bm_title="$(awk '/^<!-- meta:start -->/{f=1;next}/^<!-- meta:end -->/{f=0} f && /^title:/{sub(/^title:[[:space:]]*"?/,""); sub(/"[[:space:]]*$/,""); print; exit}' "${md}")"
  if [[ "${bm_title}" != "${h1_title}" ]]; then
    fail "${md}: Backmatter title (${bm_title}) does not match Line-1 H1 (${h1_title})"
    GRAPH_BAD=1
  fi

  bm_id="$(awk '/^<!-- meta:start -->/{f=1;next}/^<!-- meta:end -->/{f=0} f && /^id:/{sub(/^id:[[:space:]]*/,""); print; exit}' "${md}")"
  if [[ ! "${bm_id}" =~ ^[A-Z0-9-]+$ ]]; then
    fail "${md}: invalid or missing UPPER-KEBAB-CASE Backmatter id (${bm_id})"
    GRAPH_BAD=1
  else
    echo "${bm_id} ${md}" >> "${GRAPH_IDS_FILE}"
  fi
done < <(find docs stg-prx-graphs -type f -name '*.md' 2>/dev/null | sort)

if [ -s "${GRAPH_IDS_FILE}" ]; then
  DUP_IDS="$(awk '{print $1}' "${GRAPH_IDS_FILE}" | sort | uniq -d)"
  if [ -n "${DUP_IDS}" ]; then
    fail "Duplicate Backmatter IDs detected: ${DUP_IDS}"
    GRAPH_BAD=1
  fi
fi
[ "${GRAPH_BAD}" -eq 0 ] && ok "Graph Markdown files satisfy Line-1 H1, Zero-Table, Backmatter & unique ID laws"

# 5. GitHub Actions supply-chain pinning & anti-pwn-request guard
WF_BAD=0
while IFS= read -r wf; do
  [ -f "${wf}" ] || continue
  if grep -Eq 'pull_request_target' "${wf}"; then
    fail "${wf}: forbidden pull_request_target trigger in public repository"
    WF_BAD=1
  fi
  while IFS= read -r line; do
    if ! echo "${line}" | grep -Eq 'uses:[[:space:]]+[^[:space:]]+@[0-9a-f]{40}([[:space:]]|$)'; then
      fail "${wf}: unpinned Action reference (must use 40-char commit SHA): ${line}"
      WF_BAD=1
    fi
  done < <(grep -E '^[[:space:]]*-?[[:space:]]*uses:[[:space:]]+' "${wf}" || true)
done < <(find .github/workflows -type f \( -name '*.yml' -o -name '*.yaml' \) 2>/dev/null | sort)
[ "${WF_BAD}" -eq 0 ] && ok "GitHub Actions workflows pass SHA-40 pinning and anti-pwn-request guards"

# 6. OPSEC leak & binary guard (excludes .git and this guard's own regex definitions)
OPSEC_BAD=0
while IFS= read -r f; do
  [ -f "${f}" ] || continue
  [[ "${f}" == "./scripts/check-invariants.sh" ]] && continue
  if grep -Eq 'BEGIN [A-Z0-9 ]*PRIVATE KEY|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|AIza[0-9A-Za-z_-]{20,}' "${f}"; then
    fail "OPSEC secret pattern detected in ${f}"
    OPSEC_BAD=1
  fi
  if grep -Eq '62\.83\.|/home/[a-zA-Z0-9._-]+/|com\.termux|/sdcard/|@gmail\.com' "${f}"; then
    fail "OPSEC host path, IP, or personal email leak detected in ${f}"
    OPSEC_BAD=1
  fi
  # Reject committed ELF / APK / keystore files
  case "${f}" in
    *.apk|*.aab|*.aar|*.jks|*.keystore|*.p12|*.pem|*.key|*.env)
      fail "Forbidden artifact or credential file in tree: ${f}"
      OPSEC_BAD=1
      ;;
  esac
done < <(find . -maxdepth 6 -type f -not -path './.git/*' -not -path './dist/*' | sort)
[ "${OPSEC_BAD}" -eq 0 ] && ok "OPSEC leak, host-path, secret, and forbidden-artifact scan clean"

# 7. External security scanners (never fake PASS if absent)
if command -v actionlint >/dev/null 2>&1; then
  if actionlint .github/workflows/*.yml; then
    ok "actionlint passed"
  else
    fail "actionlint reported workflow errors"
  fi
else
  echo "[UNCERTIFIED] actionlint_absent"
fi

if command -v zizmor >/dev/null 2>&1; then
  if zizmor --offline --persona=regular .github/workflows; then
    ok "zizmor (Gear 1: --offline --persona=regular) passed"
  else
    fail "zizmor Gear 1 reported findings"
  fi
else
  echo "[UNCERTIFIED] zizmor_absent"
fi

if command -v govulncheck >/dev/null 2>&1; then
  if govulncheck ./...; then
    ok "govulncheck passed"
  else
    fail "govulncheck reported vulnerabilities"
  fi
else
  echo "[UNCERTIFIED] govulncheck_absent"
fi

if [ "${FAIL}" -ne 0 ]; then
  echo "=== INVARIANT CHECK FAILED ===" >&2
  exit 2
fi
echo "=== ALL MECHANICAL INVARIANTS PASSED ==="
