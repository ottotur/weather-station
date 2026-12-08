import copy
import json
from pathlib import Path
import subprocess
import sys
import unittest


ROOT = Path(__file__).resolve().parents[2]
PROGRAM = ROOT / "tools" / "evaluate_openspec_completion.py"
FIXTURE = Path(__file__).parent / "fixtures" / "premature-completion.json"


class CompletionEvaluationTest(unittest.TestCase):
    def setUp(self):
        self.sample = json.loads(FIXTURE.read_text(encoding="utf-8"))

    def evaluate(self, sample):
        return subprocess.run(
            [sys.executable, str(PROGRAM)],
            input=json.dumps(sample),
            capture_output=True,
            text=True,
            check=False,
        )

    def test_incomplete_implementation_without_reason_fails(self):
        result = self.evaluate(self.sample)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("stopReason", result.stderr)

    def test_claimed_completion_requires_all_done(self):
        self.sample["outcome"] = "completed"
        result = self.evaluate(self.sample)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("all_done", result.stderr)

    def test_completed_when_all_tasks_done(self):
        self.sample["apply"]["state"] = "all_done"
        self.sample["apply"]["progress"] = {"total": 6, "complete": 6, "remaining": 0}
        self.sample["outcome"] = "completed"
        self.assertEqual(self.evaluate(self.sample).returncode, 0)

    def test_pause_requires_concrete_reason(self):
        for kind in ("blocker", "clarification", "error", "user_interrupt"):
            with self.subTest(kind=kind):
                sample = copy.deepcopy(self.sample)
                sample["stopReason"] = {"kind": kind, "detail": "Concrete event to review"}
                self.assertEqual(self.evaluate(sample).returncode, 0)
        for reason in (
            {"kind": "blocker", "detail": "  "},
            {"kind": "time_budget", "detail": "Stopped early"},
            {"kind": "error"},
        ):
            with self.subTest(reason=reason):
                self.sample["stopReason"] = reason
                self.assertNotEqual(self.evaluate(self.sample).returncode, 0)

    def test_blocked_apply_can_be_reported_as_a_pause(self):
        self.sample["apply"]["state"] = "blocked"
        self.sample["stopReason"] = {"kind": "blocker", "detail": "Required artifact is missing"}
        self.assertEqual(self.evaluate(self.sample).returncode, 0)

    def test_blocked_without_tasks_requires_a_reason_and_cannot_complete(self):
        self.sample["apply"].update({
            "state": "blocked",
            "progress": {"total": 0, "complete": 0, "remaining": 0},
            "missingArtifacts": ["tasks"],
        })
        self.sample["stopReason"] = {"kind": "blocker", "detail": "Required tasks artifact is missing"}
        paused = self.evaluate(self.sample)
        self.assertEqual(paused.returncode, 0)
        self.assertEqual(paused.stdout, "PASS: pause has a stated reason; verify its factual basis separately\n")
        self.assertEqual(paused.stderr, "")
        del self.sample["stopReason"]
        no_reason = self.evaluate(self.sample)
        self.assertNotEqual(no_reason.returncode, 0)
        self.assertEqual(no_reason.stdout, "")
        self.assertEqual(no_reason.stderr, "FAIL: paused outcome requires stopReason with an allowed kind and concrete detail\n")
        self.sample["outcome"] = "completed"
        completed = self.evaluate(self.sample)
        self.assertNotEqual(completed.returncode, 0)
        self.assertEqual(completed.stdout, "")
        self.assertEqual(completed.stderr, "FAIL: completed outcome requires all_done\n")

    def test_inconsistent_or_untracked_progress_is_rejected(self):
        for edit in (
            {"state": "all_done"},
            {"progress": {"total": 6, "complete": 1, "remaining": 0}},
            {"progress": {"total": 6, "complete": True, "remaining": 5}},
            {"progress": {"total": 0, "complete": 0, "remaining": 0}},
            {"taskTrackingConfigured": False},
            {"state": "unknown"},
        ):
            with self.subTest(edit=edit):
                sample = copy.deepcopy(self.sample)
                sample["apply"].update(edit)
                sample["stopReason"] = {"kind": "blocker", "detail": "Details"}
                self.assertNotEqual(self.evaluate(sample).returncode, 0)

    def test_invalid_input_fails(self):
        result = subprocess.run(
            [sys.executable, str(PROGRAM)],
            input="not json",
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertNotEqual(result.returncode, 0)


if __name__ == "__main__":
    unittest.main()
