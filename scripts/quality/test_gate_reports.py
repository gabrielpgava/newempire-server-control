import unittest

from gate_reports import (
    GateReportError,
    parse_dryer_candidates,
    summarize_gremlins,
    summarize_gremlins_dry_run,
    summarize_mutmut,
    summarize_stryker,
)


class GateReportTests(unittest.TestCase):
    def test_dryer_threshold_is_inclusive_and_rejects_malformed_candidates(self):
        self.assertEqual(parse_dryer_candidates(""), [])
        self.assertEqual(parse_dryer_candidates("DUPLICATE score=0.7999"), [])
        self.assertEqual(parse_dryer_candidates("DUPLICATE score=0.8"), [0.8])
        with self.assertRaises(GateReportError):
            parse_dryer_candidates("DUPLICATE without a score")

    def test_gremlins_dry_run_reports_upper_bound_without_claiming_a_score(self):
        report = {
            "files": [
                {"file_name": "a.go", "mutations": [{"status": "RUNNABLE"}] * 4},
                {"file_name": "b.go", "mutations": [{"status": "NOT COVERED"}]},
            ]
        }
        summary = summarize_gremlins_dry_run(report)
        self.assertEqual(summary["runnable"], 4)
        self.assertEqual(summary["not_covered"], 1)
        self.assertEqual(summary["max_possible_percent"], 80.0)
        self.assertEqual(summary["state"], "READY_FOR_MUTATION")

    def test_gremlins_dry_run_blocks_below_80_percent_ceiling(self):
        report = {
            "files": [
                {"file_name": "a.go", "mutations": [{"status": "RUNNABLE"}] * 4},
                {"file_name": "b.go", "mutations": [{"status": "NOT COVERED"}] * 2},
            ]
        }
        summary = summarize_gremlins_dry_run(report)
        self.assertEqual(summary["state"], "FAILED")
        self.assertEqual(summary["max_possible_percent"], 66.67)

    def test_gremlins_unknown_or_empty_dry_run_fails_closed(self):
        with self.assertRaises(GateReportError):
            summarize_gremlins_dry_run({"files": []})
        with self.assertRaises(GateReportError):
            summarize_gremlins_dry_run(
                {"files": [{"file_name": "a.go", "mutations": [{"status": "NEW"}]}]}
            )

    def test_mutmut_uses_killed_over_all_outcomes_and_reports_unclassified(self):
        passing = summarize_mutmut(
            {
                "killed": 4,
                "survived": 0,
                "total": 5,
                "no_tests": 0,
                "skipped": 0,
                "suspicious": 0,
                "timeout": 1,
                "check_was_interrupted_by_user": 0,
                "segfault": 0,
            }
        )
        self.assertEqual(passing["score_percent"], 80.0)
        self.assertEqual(passing["state"], "PASSED")

        unclassified = summarize_mutmut(
            {
                "killed": 4,
                "survived": 0,
                "total": 5,
                "no_tests": 0,
                "skipped": 0,
                "suspicious": 0,
                "timeout": 0,
                "check_was_interrupted_by_user": False,
                "segfault": 0,
            }
        )
        self.assertEqual(unclassified["unclassified"], 1)
        self.assertEqual(unclassified["state"], "FAILED")

    def test_mutmut_rejects_inconsistent_or_interrupted_reports(self):
        with self.assertRaises(GateReportError):
            summarize_mutmut(
                {
                    "killed": 2,
                    "survived": 1,
                    "total": 2,
                    "no_tests": 0,
                    "skipped": 0,
                    "suspicious": 0,
                    "timeout": 0,
                    "check_was_interrupted_by_user": 0,
                    "segfault": 0,
                }
            )
        report = {
            "killed": 4,
            "survived": 1,
            "total": 5,
            "no_tests": 0,
            "skipped": 0,
            "suspicious": 0,
            "timeout": 0,
            "check_was_interrupted_by_user": 1,
            "segfault": 0,
        }
        self.assertEqual(summarize_mutmut(report)["state"], "FAILED")

    def test_stryker_counts_only_killed_as_kills(self):
        report = {
            "files": {
                "src/app.ts": {
                    "mutants": [
                        {"status": "Killed"},
                        {"status": "Killed"},
                        {"status": "Killed"},
                        {"status": "Killed"},
                        {"status": "Timeout"},
                    ]
                }
            }
        }
        summary = summarize_stryker(report)
        self.assertEqual(summary["score_percent"], 80.0)
        self.assertEqual(summary["statuses"]["Timeout"], 1)
        self.assertEqual(summary["state"], "PASSED")

    def test_stryker_pending_mutants_make_an_incomplete_report_fail(self):
        summary = summarize_stryker(
            {
                "files": {
                    "src/app.ts": {
                        "mutants": [{"status": "Killed"}] * 4 + [{"status": "Pending"}]
                    }
                }
            }
        )
        self.assertEqual(summary["score_percent"], 80.0)
        self.assertEqual(summary["state"], "FAILED")

    def test_gremlins_actual_report_counts_uncovered_and_timeouts_as_non_kills(self):
        report = {
            "files": [
                {
                    "file_name": "a.go",
                    "mutations": [
                        {"status": "KILLED"},
                        {"status": "KILLED"},
                        {"status": "KILLED"},
                        {"status": "KILLED"},
                        {"status": "TIMED OUT"},
                    ],
                }
            ]
        }
        summary = summarize_gremlins(report)
        self.assertEqual(summary["score_percent"], 80.0)
        self.assertEqual(summary["statuses"]["TIMED OUT"], 1)
        self.assertEqual(summary["state"], "PASSED")


if __name__ == "__main__":
    unittest.main()
