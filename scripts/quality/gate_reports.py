#!/usr/bin/env python3
"""Fail-closed normalizers for quality-tool reports."""

from __future__ import annotations

import argparse
import json
import re
import sys
from collections import Counter
from pathlib import Path
from typing import Any


MUTATION_THRESHOLD = 80.0
DRYER_THRESHOLD = 0.8
DUPLICATE_LINE = re.compile(r"^\s*DUPLICATE\s+score=([0-9]+(?:\.[0-9]+)?)\b")


class GateReportError(ValueError):
    """A report is missing, inconsistent, or contains an unknown status."""


def parse_dryer_candidates(output: str) -> list[float]:
    candidates = []
    for line in output.splitlines():
        if not line.lstrip().startswith("DUPLICATE"):
            continue
        match = DUPLICATE_LINE.match(line)
        if match is None:
            raise GateReportError(f"malformed Dryer candidate: {line.strip()}")
        score = float(match.group(1))
        if not 0 <= score <= 1:
            raise GateReportError(f"Dryer similarity is outside [0, 1]: {score}")
        if score >= DRYER_THRESHOLD:
            candidates.append(score)
    return candidates


def _mutation_statuses(report: dict[str, Any], file_key: str, mutation_key: str) -> list[str]:
    files = report.get(file_key)
    if isinstance(files, dict):
        file_results = files.values()
    elif isinstance(files, list):
        file_results = files
    else:
        raise GateReportError(f"report field {file_key!r} must be an object or array")

    statuses = []
    for file_result in file_results:
        if not isinstance(file_result, dict):
            raise GateReportError("file result must be an object")
        mutations = file_result.get(mutation_key)
        if not isinstance(mutations, list):
            raise GateReportError(f"file result field {mutation_key!r} must be an array")
        for mutant in mutations:
            if not isinstance(mutant, dict) or not isinstance(mutant.get("status"), str):
                raise GateReportError("mutant status must be a string")
            statuses.append(mutant["status"])
    if not statuses:
        raise GateReportError("mutation report contains no mutants")
    return statuses


def _summary(killed: int, total: int, statuses: Counter[str], *, incomplete: bool = False) -> dict[str, Any]:
    if total <= 0 or killed < 0 or killed > total:
        raise GateReportError(f"invalid mutation counts: killed={killed}, total={total}")
    score = killed * 100 / total
    passed = score >= MUTATION_THRESHOLD and not incomplete
    return {
        "threshold_percent": MUTATION_THRESHOLD,
        "killed": killed,
        "total": total,
        "non_killed": total - killed,
        "score_percent": round(score, 2),
        "statuses": dict(sorted(statuses.items())),
        "state": "PASSED" if passed else "FAILED",
    }


def _canonical_gremlins(value: str) -> str:
    return " ".join(value.upper().replace("_", " ").replace("-", " ").split())


GREMLINS_STATUSES = {
    "KILLED",
    "LIVED",
    "NOT COVERED",
    "NOT VIABLE",
    "RUNNABLE",
    "SKIPPED",
    "TIMED OUT",
}


def _gremlins_counts(report: dict[str, Any]) -> Counter[str]:
    raw_statuses = _mutation_statuses(report, "files", "mutations")
    statuses = Counter(_canonical_gremlins(status) for status in raw_statuses)
    unknown = sorted(set(statuses) - GREMLINS_STATUSES)
    if unknown:
        raise GateReportError(f"unknown Gremlins status(es): {', '.join(unknown)}")
    return statuses


def summarize_gremlins_dry_run(report: dict[str, Any]) -> dict[str, Any]:
    statuses = _gremlins_counts(report)
    runnable = statuses["RUNNABLE"]
    total = sum(statuses.values())
    maximum = runnable * 100 / total
    return {
        "threshold_percent": MUTATION_THRESHOLD,
        "runnable": runnable,
        "total": total,
        "not_covered": statuses["NOT COVERED"],
        "statuses": dict(sorted(statuses.items())),
        "max_possible_percent": round(maximum, 2),
        "state": "READY_FOR_MUTATION" if maximum >= MUTATION_THRESHOLD else "FAILED",
    }


def summarize_gremlins(report: dict[str, Any]) -> dict[str, Any]:
    statuses = _gremlins_counts(report)
    incomplete = statuses["RUNNABLE"] > 0
    summary = _summary(statuses["KILLED"], sum(statuses.values()), statuses, incomplete=incomplete)
    if incomplete:
        summary["reason"] = "report still contains RUNNABLE mutants"
    return summary


def summarize_mutmut(report: dict[str, Any]) -> dict[str, Any]:
    counter_fields = (
        "killed",
        "survived",
        "no_tests",
        "skipped",
        "suspicious",
        "timeout",
        "segfault",
    )
    statuses: Counter[str] = Counter()
    for field in counter_fields:
        value = report.get(field)
        if not isinstance(value, int) or isinstance(value, bool) or value < 0:
            raise GateReportError(f"Mutmut field {field!r} must be a non-negative integer")
        statuses[field.upper()] = value
    caught_by_type_check = report.get("caught_by_type_check", 0)
    if not isinstance(caught_by_type_check, int) or isinstance(caught_by_type_check, bool) or caught_by_type_check < 0:
        raise GateReportError("Mutmut field 'caught_by_type_check' must be a non-negative integer")
    if caught_by_type_check:
        statuses["CAUGHT BY TYPE CHECK"] = caught_by_type_check
    total = report.get("total")
    if not isinstance(total, int) or isinstance(total, bool) or total <= 0:
        raise GateReportError("Mutmut total must be a positive integer")
    unclassified = total - sum(statuses.values())
    if unclassified < 0:
        raise GateReportError("Mutmut status counts exceed total")
    if unclassified:
        statuses["UNCLASSIFIED"] = unclassified
    interrupted = report.get("check_was_interrupted_by_user")
    if isinstance(interrupted, bool):
        interrupted_count = int(interrupted)
    elif isinstance(interrupted, int) and interrupted >= 0:
        interrupted_count = interrupted
    else:
        raise GateReportError("Mutmut interruption count must be a non-negative integer or boolean")
    summary = _summary(
        statuses["KILLED"], total, statuses, incomplete=interrupted_count > 0 or unclassified > 0
    )
    summary["unclassified"] = unclassified
    summary["interrupted"] = interrupted_count
    if interrupted_count:
        summary["reason"] = "Mutmut run was interrupted"
    elif unclassified:
        summary["reason"] = "Mutmut report contains unclassified outcomes"
    return summary


STRYKER_STATUSES = {
    "Killed",
    "Survived",
    "NoCoverage",
    "CompileError",
    "RuntimeError",
    "Timeout",
    "Ignored",
    "Pending",
}


def summarize_stryker(report: dict[str, Any]) -> dict[str, Any]:
    raw_statuses = _mutation_statuses(report, "files", "mutants")
    unknown = sorted(set(raw_statuses) - STRYKER_STATUSES)
    if unknown:
        raise GateReportError(f"unknown Stryker status(es): {', '.join(unknown)}")
    statuses = Counter(raw_statuses)
    return _summary(statuses["Killed"], sum(statuses.values()), statuses, incomplete=statuses["Pending"] > 0)


def _read_report(path: Path) -> dict[str, Any]:
    try:
        report = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise GateReportError(f"cannot read JSON report {path}: {error}") from error
    if not isinstance(report, dict):
        raise GateReportError("JSON report root must be an object")
    return report


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tool", choices=("gremlins-dry-run", "gremlins", "mutmut", "stryker"))
    parser.add_argument("report", type=Path)
    args = parser.parse_args(argv)
    try:
        report = _read_report(args.report)
        summarizers = {
            "gremlins-dry-run": summarize_gremlins_dry_run,
            "gremlins": summarize_gremlins,
            "mutmut": summarize_mutmut,
            "stryker": summarize_stryker,
        }
        summary = summarizers[args.tool](report)
    except GateReportError as error:
        print(json.dumps({"state": "FAILED", "error": str(error)}))
        return 2
    print(json.dumps(summary, sort_keys=True))
    return 0 if summary["state"] in {"PASSED", "READY_FOR_MUTATION"} else 1


if __name__ == "__main__":
    sys.exit(main())
