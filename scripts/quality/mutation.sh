#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
QUALITY_DIR="$ROOT/.quality"
REPORT_DIR="$QUALITY_DIR/reports/mutation"
GREMLINS="$QUALITY_DIR/bin/gremlins-0.6.0"
RUN_ID="$(date -u +%Y%m%dT%H%M%SZ)-$$"
PYTHON_RUN=(uv run --project "$ROOT/scripts/quality" --locked --python 3.12.15 --)

fail() {
  printf 'mutation gate: %s\n' "$*" >&2
  exit 2
}

if [[ $# -ne 1 || ! "$1" =~ ^(go|python|typescript)$ ]]; then
  fail 'usage: scripts/quality/mutation.sh {go|python|typescript}'
fi
language="$1"
mkdir -p "$REPORT_DIR"

summarize() {
  local tool="$1" raw="$2" summary="$3" result=0
  if "${PYTHON_RUN[@]}" python "$ROOT/scripts/quality/gate_reports.py" "$tool" "$raw" >"$summary"; then
    cat "$summary"
  else
    result=$?
    cat "$summary"
    return "$result"
  fi
}

case "$language" in
  go)
    [[ -x "$GREMLINS" ]] || fail 'missing pinned Gremlins binary; run scripts/quality/bootstrap-tools.sh'
    [[ "$($GREMLINS --version)" == *'0.6.0'* ]] || fail 'unexpected Gremlins version'

    workspace="$(mktemp -d "${TMPDIR:-/tmp}/newempire-gremlins.XXXXXX")"
    trap 'rm -rf -- "$workspace"' EXIT
    go_root="$workspace/project"
    "${PYTHON_RUN[@]}" python -c \
      'from pathlib import Path; import sys; sys.path.insert(0, str(Path(sys.argv[1]) / "scripts/quality")); from mutmut_runner import GO_COPY_PATHS, copy_project_tree; copy_project_tree(Path(sys.argv[1]), Path(sys.argv[2]), GO_COPY_PATHS)' \
      "$ROOT" "$go_root"

    dry_raw="$REPORT_DIR/gremlins-go-dry-$RUN_ID.json"
    dry_log="$REPORT_DIR/gremlins-go-dry-$RUN_ID.log"
    if ! "$GREMLINS" unleash "$go_root" --dry-run --workers 1 --output "$dry_raw" >"$dry_log" 2>&1; then
      cat "$dry_log" >&2
      fail "Gremlins dry-run failed; evidence: $dry_log"
    fi
    printf 'Gremlins dry-run log: %s\n' "$dry_log"
    if ! summarize gremlins-dry-run "$dry_raw" "$REPORT_DIR/gremlins-go-dry-summary-$RUN_ID.json"; then
      fail "Go mutation preflight is below 80% or invalid; evidence: $dry_raw"
    fi

    actual_raw="$REPORT_DIR/gremlins-go-$RUN_ID.json"
    actual_log="$REPORT_DIR/gremlins-go-$RUN_ID.log"
    if ! "$GREMLINS" unleash "$go_root" --workers 1 --output "$actual_raw" >"$actual_log" 2>&1; then
      cat "$actual_log" >&2
      fail "Gremlins mutation run failed; evidence: $actual_log"
    fi
    printf 'Gremlins mutation log: %s\n' "$actual_log"
    summarize gremlins "$actual_raw" "$REPORT_DIR/gremlins-go-summary-$RUN_ID.json"
    ;;
  python)
    command -v uv >/dev/null 2>&1 || fail 'uv is required'
    [[ "$("${PYTHON_RUN[@]}" mutmut --version)" == *'3.8.0'* ]] || fail 'unexpected Mutmut version'

    workspace="$(mktemp -d "${TMPDIR:-/tmp}/newempire-mutmut.XXXXXX")"
    trap 'rm -rf -- "$workspace"' EXIT
    "${PYTHON_RUN[@]}" python -c \
      'from pathlib import Path; import sys; sys.path.insert(0, str(Path(sys.argv[1]) / "scripts/quality")); from mutmut_runner import copy_project_tree; copy_project_tree(Path(sys.argv[1]), Path(sys.argv[2]))' \
      "$ROOT" "$workspace"

    run_log="$REPORT_DIR/mutmut-python-$RUN_ID.log"
    if ! (cd "$workspace" && PYTHONPATH="$ROOT/scripts/quality${PYTHONPATH:+:$PYTHONPATH}" uv run --project "$ROOT/scripts/quality" --locked --python 3.12.15 -- \
      mutmut run --max-children 1) >"$run_log" 2>&1; then
      cat "$run_log" >&2
      fail "Mutmut run failed; evidence: $run_log"
    fi
    cat "$run_log"
    if ! (cd "$workspace" && uv run --project "$ROOT/scripts/quality" --locked --python 3.12.15 -- \
      mutmut export-cicd-stats) >>"$run_log" 2>&1; then
      cat "$run_log" >&2
      fail "Mutmut report export failed; evidence: $run_log"
    fi
    raw="$REPORT_DIR/mutmut-python-$RUN_ID.json"
    cp "$workspace/mutants/mutmut-cicd-stats.json" "$raw"
    summarize mutmut "$raw" "$REPORT_DIR/mutmut-python-summary-$RUN_ID.json"
    ;;
  typescript)
    command -v npm >/dev/null 2>&1 || fail 'npm is required'
    [[ -x "$ROOT/web/node_modules/.bin/stryker" ]] || fail 'frontend dependencies are missing; run npm ci in web/'
    [[ "$(cd "$ROOT/web" && node -p 'require("./node_modules/@stryker-mutator/core/package.json").version')" == '10.1.1' ]] \
      || fail 'unexpected Stryker core version'
    [[ "$(cd "$ROOT/web" && node -p 'require("./node_modules/@stryker-mutator/vitest-runner/package.json").version')" == '10.1.1' ]] \
      || fail 'unexpected Stryker Vitest runner version'

    raw="$REPORT_DIR/stryker-typescript-$RUN_ID.json"
    run_log="$REPORT_DIR/stryker-typescript-$RUN_ID.log"
    if NEC_STRYKER_REPORT="$raw" npm --prefix "$ROOT/web" run test:mutation >"$run_log" 2>&1; then
      stryker_status=0
    else
      stryker_status=$?
    fi
    if [[ ! -s "$raw" ]]; then
      cat "$run_log" >&2
      fail "Stryker exited $stryker_status without a report; evidence: $run_log"
    fi
    if summarize stryker "$raw" "$REPORT_DIR/stryker-typescript-summary-$RUN_ID.json"; then
      summary_status=0
    else
      summary_status=$?
    fi
    cat "$run_log"
    if ((stryker_status != 0 || summary_status != 0)); then
      fail "Stryker exited $stryker_status; normalized gate status $summary_status; evidence: $raw"
    fi
    ;;
esac
