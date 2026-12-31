"""Check the saved paired experiment without running inference."""
import json
import unittest
from pathlib import Path

from evaluate import cases

HERE = Path(__file__).parent


class TestPairedAudit(unittest.TestCase):
    def setUp(self):
        self.rows = json.loads((HERE / 'audit.json').read_text())

    def test_stimuli_and_references_are_current(self):
        expected = list(cases())
        self.assertEqual(len(self.rows), 12)
        self.assertEqual(
            [{k: v for k, v in row.items() if k not in ('candidate', 'baseline')}
             for row in self.rows], expected)
        self.assertEqual(len({r['sourceId'] for r in expected}), 6)

    def test_decisions_and_false_approvals(self):
        for key, expected in [('baseline', (10, 0)), ('candidate', (8, 4))]:
            self.assertEqual({r[key] for r in self.rows}, {'Review', 'Supported'})
            correct = sum(r[key] == r['reference'] for r in self.rows)
            false_approvals = sum(r[key] == 'Supported' and r['reference'] == 'Review'
                                  for r in self.rows)
            self.assertEqual((correct, false_approvals), expected)

    def test_browser_responses_match_recording(self):
        text = (HERE / 'docs' / 'policy' / 'data.js').read_text()
        self.assertEqual(json.loads(text.split('const audit=')[1].strip().rstrip(';')), self.rows)

