#!/usr/bin/env python3
"""Run the pinned Dryer report without touching repository metrics files."""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
from datetime import datetime, timezone
from pathlib import Path

from gate_reports import DRYER_THRESHOLD, parse_dryer_candidates

ROOT = Path(__file__).resolve().parents[2]
SOURCE_ROOTS = ("cmd", "internal", "deploy", "web/src")


def main() -> int:
    uv = shutil.which("uv")
    if not uv:
        print("uv is required; install the locked quality project first", file=sys.stderr)
        return 2

    report_dir = ROOT / ".quality/reports/duplication"
    report_dir.mkdir(parents=True, exist_ok=True)
    run_id = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ") + f"-{os.getpid()}"
    summary_path = report_dir / f"summary-{run_id}.json"
    output_path = report_dir / f"dryer-{run_id}.txt"
    edn_path = report_dir / f"dry-{run_id}.edn"

    try:
        with tempfile.TemporaryDirectory(prefix="dryer-root-", dir=report_dir) as temp_root:
            command = [
                uv,
                "run",
                "--project",
                str(ROOT / "scripts/quality"),
                "--locked",
                "--python",
                "3.12.15",
                "--",
                "dryer",
                "--root",
                temp_root,
                "--threshold",
                str(DRYER_THRESHOLD),
                "--format",
                "text",
            ]
            for source_root in SOURCE_ROOTS:
                command.extend(("--source-root", str(ROOT / source_root)))

            result = subprocess.run(
                command,
                cwd=ROOT,
                check=False,
                capture_output=True,
                text=True,
                timeout=600,
                env={**os.environ, "NO_COLOR": "1"},
            )
            output_path.write_text(result.stdout + result.stderr, encoding="utf-8")
            if result.stdout:
                print(result.stdout, end="")
            if result.stderr:
                print(result.stderr, end="", file=sys.stderr)
            if result.returncode != 0:
                payload = {
                    "status": "FAILED",
                    "reason": f"Dryer exited with status {result.returncode}",
                    "scope": list(SOURCE_ROOTS),
                    "threshold": DRYER_THRESHOLD,
                    "output": str(output_path.relative_to(ROOT)),
                }
                summary_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
                print(payload["reason"], file=sys.stderr)
                return 1

            candidates = parse_dryer_candidates(result.stdout)
            dryer_edn = Path(temp_root) / ".metrics/dry.edn"
            if not dryer_edn.is_file():
                raise ValueError("Dryer did not produce .metrics/dry.edn")
            edn_path.write_bytes(dryer_edn.read_bytes())

        payload = {
            "status": "FAILED" if candidates else "PASSED",
            "scope": list(SOURCE_ROOTS),
            "threshold": DRYER_THRESHOLD,
            "candidate_count": len(candidates),
            "candidate_scores": candidates,
            "output": str(output_path.relative_to(ROOT)),
            "metrics": str(edn_path.relative_to(ROOT)),
        }
        summary_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
        print(json.dumps(payload, indent=2))
        return 1 if candidates else 0
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        payload = {
            "status": "FAILED",
            "reason": str(error),
            "scope": list(SOURCE_ROOTS),
            "threshold": DRYER_THRESHOLD,
        }
        summary_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
        print(json.dumps(payload, indent=2), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
