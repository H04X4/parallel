import datetime as dt
import json
from pathlib import Path
import shutil
from tempfile import TemporaryDirectory
import unittest
import uuid

from grechka import collect


def usage(input_tokens, cached, output):
    return dict(input_tokens=input_tokens, cached_input_tokens=cached,
                output_tokens=output, total_tokens=input_tokens+output,
                reasoning_output_tokens=5, cache_write_input_tokens=50)


class ContestUsage(unittest.TestCase):
    def setUp(self):
        temporary = TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.home = Path(temporary.name)
        self.project = self.home / "project"
        self.project.mkdir()
        self.session = str(uuid.uuid4())
        self.path = self.home / "sessions" / f"rollout-test-{self.session}.jsonl"
        self.path.parent.mkdir()
        self.write("session_meta", dict(id=self.session, cwd=str(self.project), model_provider="openai"))

    def write(self, kind, payload, when="2026-11-24T12:00:00Z"):
        with self.path.open("a") as log:
            log.write(json.dumps(dict(type=kind, payload=payload, timestamp=when))+"\n")

    def event(self, total, last, when="2026-11-24T12:00:00Z"):
        self.write("event_msg", dict(type="token_count", info=dict(
            total_token_usage=total, last_token_usage=last)), when)

    def report(self, day=None):
        return collect(self.project, {self.session}, self.home, day)

    def test_cache_treatment_duplicates_and_carry(self):
        first = usage(1500, 600, 150)
        self.event(first, first)
        self.event(first, first)
        self.event(usage(2700, 1600, 250), usage(1200, 1000, 100))
        report = self.report()
        self.assertEqual(report["counted_tokens"], 1350)
        self.assertEqual(report["packs"], 1)
        self.assertEqual(report["remainder_tokens"], 350)
        self.assertEqual(report["recorded_requests"], 2)

    def test_unmatched_outside_project_or_window(self):
        first = usage(2000, 1200, 800)
        self.event(first, first, "2026-11-23T10:45:24.999Z")
        self.event(usage(4000, 2500, 1200), usage(100, 10, 20))
        self.write("turn_context", dict(cwd=str(self.home)))
        self.event(usage(4000, 2500, 1300), usage(0, 0, 100))
        self.write("turn_context", dict(cwd=str(self.project)))
        self.event(usage(5000, 2900, 1500), usage(1000, 400, 200))
        self.event(usage(5000, 2900, 2000), usage(0, 0, 500), "2026-12-07T21:00:00Z")
        self.assertEqual(self.report()["counted_tokens"], 800)
        self.assertEqual(self.report()["skipped_records"], 1)
        self.assertEqual(self.report(dt.date(2026, 11, 29))["counted_tokens"], 0)

    def test_duplicate_rollout_excluded(self):
        first = usage(2000, 500, 300)
        self.event(first, first)
        archive = self.home / "archived_sessions"
        archive.mkdir()
        shutil.copy(self.path, archive / self.path.name)
        report = self.report()
        self.assertEqual(report["counted_tokens"], 0)
        self.assertEqual(report["unavailable_sessions"], [self.session])

    def test_reset_invalidates_session(self):
        first = usage(2000, 500, 300)
        self.event(first, first)
        reset = usage(140, 2, 20)
        self.event(reset, reset)
        self.assertEqual(self.report()["counted_tokens"], 0)
        self.assertEqual(self.report()["skipped_records"], 1)


if __name__ == "__main__":
    unittest.main()
