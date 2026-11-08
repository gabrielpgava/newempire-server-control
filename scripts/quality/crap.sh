#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
POLY_CRAP="$ROOT/.quality/bin/poly-crap-0.8.2"
RUN_ID="$(date -u +%Y%m%dT%H%M%SZ)-$$"
REPORT_DIR="$ROOT/.quality/reports/coverage"
PYTHON_CONFIG="$ROOT/scripts/quality/pyproject.toml"
PYTHON_DATA="$REPORT_DIR/python-$RUN_ID.coverage"
PYTHON_LCOV="$REPORT_DIR/python-$RUN_ID.lcov"
TS_COVERAGE_DIR="$REPORT_DIR/typescript-$RUN_ID"

if [[ ! -x "$POLY_CRAP" ]]; then
  printf 'Missing pinned poly-crap binary. Run scripts/quality/bootstrap-tools.sh first.\n' >&2
  exit 1
fi
if [[ "$($POLY_CRAP --version)" != *"0.8.2"* ]]; then
  printf 'Unexpected poly-crap version.\n' >&2
  exit 1
fi
for command in go uv npm; do
  if ! command -v "$command" >/dev/null 2>&1; then
    printf 'Missing required command: %s\n' "$command" >&2
    exit 1
  fi
done
if [[ ! -x "$ROOT/web/node_modules/.bin/vitest" ]]; then
  printf 'Frontend dependencies are missing. Run npm ci in web/ first.\n' >&2
  exit 1
fi

mkdir -p "$REPORT_DIR"
GO_COVERAGE="$REPORT_DIR/go-$RUN_ID.cover"
go test -race -coverprofile="$GO_COVERAGE" -count=1 -timeout=5m ./...

uv run --project "$ROOT/scripts/quality" --locked --python 3.12.15 -- \
  python -B -m coverage run --rcfile="$PYTHON_CONFIG" --data-file="$PYTHON_DATA" \
  --source=deploy,scripts -m unittest discover -s scripts/tests -p 'test_*.py'
uv run --project "$ROOT/scripts/quality" --locked --python 3.12.15 -- \
  python -B -m coverage run --append --rcfile="$PYTHON_CONFIG" --data-file="$PYTHON_DATA" \
  -m unittest discover -s deploy -p 'test_*.py'
uv run --project "$ROOT/scripts/quality" --locked --python 3.12.15 -- \
  python -B -m coverage lcov --rcfile="$PYTHON_CONFIG" --data-file="$PYTHON_DATA" \
  -o "$PYTHON_LCOV"

npm --prefix "$ROOT/web" run test:coverage -- \
  --coverage.reportsDirectory="$TS_COVERAGE_DIR"

failures=0
run_crap() {
  local language="$1" path="$2" coverage="$3" report="$4"
  if "$POLY_CRAP" --path "$path" --language "$language" --coverage "$coverage" \
    --threshold 9.99 --missing pessimistic --min 0 --fail-above --format json \
    --output "$report"; then
    printf 'CRAP %s: passed (report: %s)\n' "$language" "$report"
  else
    local result=$?
    failures=$((failures + 1))
    printf 'CRAP %s: failed with exit %s (report: %s)\n' "$language" "$result" "$report" >&2
  fi
}

run_crap go "$ROOT" "$GO_COVERAGE" "$REPORT_DIR/crap-go-$RUN_ID.json"
run_crap python "$ROOT/deploy" "$PYTHON_LCOV" "$REPORT_DIR/crap-python-$RUN_ID.json"
run_crap typescript "$ROOT/web" "$TS_COVERAGE_DIR/lcov.info" "$REPORT_DIR/crap-typescript-$RUN_ID.json"

if (( failures > 0 )); then
  exit 1
fi
