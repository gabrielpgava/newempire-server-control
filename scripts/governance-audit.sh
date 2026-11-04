#!/usr/bin/env bash
# Audits repository governance (AGENTS.md, docs/adr, intent/, .agents/skills).
# Usage: scripts/governance-audit.sh [--template]
# Exits with non-zero code if any inconsistency is found.

set -euo pipefail
cd "$(dirname "$0")/.."

usage() {
  echo 'Usage: scripts/governance-audit.sh [--template]'
  echo 'Default: requires bootstrap done. --template: validates the generic harness while still pending.'
  echo 'Template mode does not authorize developing an application without bootstrap.'
}

mode=project
if [ "$#" -gt 1 ]; then
  usage >&2
  exit 2
fi
case "${1:-}" in
  '') ;;
  --template) mode=template ;;
  --help|-h) usage; exit 0 ;;
  *) usage >&2; exit 2 ;;
esac

fail=0

# Accepts canonical declaration or Markdown section value, without reading the enumeration.
# Multiple declarations remain on separate lines and do not match a valid state.
bootstrap_status=''
if [ -r .ai/context/project-status.md ]; then
  bootstrap_status=$(awk '
    /^bootstrap:[[:space:]]*/ {
      sub(/^bootstrap:[[:space:]]*/, "")
      sub(/[[:space:]]*$/, "")
      print "status:" $0
      in_bootstrap = 0
      next
    }
    /^##[[:space:]]+bootstrap[[:space:]]*$/ { in_bootstrap = 1; next }
    /^##[[:space:]]/ { in_bootstrap = 0 }
    in_bootstrap && NF {
      if ($0 ~ /^[[:space:]]*`[^`]+`[[:space:]]*$/) {
        sub(/^[[:space:]]*`/, "")
        sub(/`[[:space:]]*$/, "")
      }
      print "status:" $0
      in_bootstrap = 0
    }
  ' .ai/context/project-status.md)
fi

echo "== 0. Bootstrap (mode: $mode) =="
case "$bootstrap_status" in
  status:done) echo 'OK: bootstrap completed.' ;;
  status:pending)
    if [ "$mode" = template ]; then
      echo 'OK: template with bootstrap pending; does not permit application development.'
    else
      echo 'FAIL: bootstrap pending. Run $bootstrap-project before delivering an application.'
      fail=1
    fi
    ;;
  *)
    echo 'FAIL: bootstrap missing, invalid, ambiguous, or in_progress.'
    fail=1
    ;;
esac

echo
echo "== 1. Duplicate ADR numbers =="
if [ -d docs/adr ] && ls docs/adr/ADR-*.md >/dev/null 2>&1; then
  dupes=$(ls docs/adr | grep -E '^ADR-[0-9]+-' | grep -oE '^ADR-[0-9]+' | sort | uniq -d)
  if [ -n "$dupes" ]; then
    echo "FAIL: duplicate ADR number(s):"
    for d in $dupes; do
      ls docs/adr/"${d}"-*.md
    done
    fail=1
  else
    echo "OK: no duplicate ADR numbers."
  fi
else
  echo "OK: no ADRs created yet."
fi

echo
echo "== 2. ADRs missing from index docs/adr/README.md =="
missing_from_index=0
if ls docs/adr/ADR-*.md >/dev/null 2>&1; then
  for f in docs/adr/ADR-*.md; do
    num=$(basename "$f" | grep -oE '^ADR-[0-9]+')
    if ! grep -q "| $num |" docs/adr/README.md 2>/dev/null; then
      echo "FAIL: $f is not listed in docs/adr/README.md"
      missing_from_index=1
    fi
  done
fi
if [ "$missing_from_index" -eq 0 ]; then
  echo "OK: all ADRs are in index."
else
  fail=1
fi

echo
echo "== 3. Inconsistent suffixes in intent/ (underscore instead of hyphen) =="
bad_suffix=$(ls intent/ 2>/dev/null | grep -E '_(architecture|implementation|business|security|observability)_review\.md$|_impact-analysis\.md$|_impact_analysis\.md$' || true)
if [ -n "$bad_suffix" ]; then
  echo "FAIL: files with non-standard suffix (should use hyphen and '_impact.md'):"
  echo "$bad_suffix"
  fail=1
else
  echo "OK: no divergent suffixes found."
fi

echo
echo "== 4. Skills in .agents/skills/ missing from list in AGENTS.md =="
actual_skills=$(ls .agents/skills | sort)
listed_skills=$(grep -oE '\$[a-z0-9-]+' AGENTS.md | sed 's/^\$//' | sort -u)
missing_skills=$(comm -23 <(echo "$actual_skills") <(echo "$listed_skills"))
if [ -n "$missing_skills" ]; then
  echo "FAIL: skill(s) present in .agents/skills/ but not listed in AGENTS.md:"
  echo "$missing_skills"
  fail=1
else
  echo "OK: every skill in .agents/skills/ is listed in AGENTS.md."
fi

echo
echo
if [ "$fail" -eq 0 ]; then
  echo "Governance audit: ALL OK."
else
  echo "Governance audit: FAILED. Fix the items above before approving delivery."
fi
exit "$fail"
