import json
from pathlib import Path
import unittest

from compare import CHECKS, compare, report


class TestTargetPairs(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.data = report()
        cls.rows = {c["id"]: c for c in cls.data["claims"]}

    def test_consistent_restatement(self):
        result = compare(self.rows["pen50"], self.rows["plan50"])
        self.assertTrue(result["comparable"])
        self.assertEqual(result["differencePP"], 0)
        self.assertEqual(result["reasons"], [])

    def test_new_category_blocks_apparent_thirty_point_gain(self):
        result = compare(self.rows["pen50"], self.rows["update50"])
        self.assertIsNone(result["differencePP"])
        self.assertIn(CHECKS["category"], result["reasons"])

    def test_fuel_mix_uses_another_denominator(self):
        result = compare(self.rows["pen50"], self.rows["fuel50"])
        self.assertIn(CHECKS["denominator"], result["reasons"])
        self.assertIsNone(result["differencePP"])

    def test_target_year_applies_independently_from_publication_year(self):
        first = self.rows["update30"]
        second = dict(first, id="fixture", year=2050)
        self.assertEqual(compare(first, second)["reasons"], [CHECKS["year"]])

    def test_strict_and_inclusive_thresholds_differ(self):
        first = self.rows["plan35"]
        second = dict(first, id="fixture", operator="≥")
        self.assertEqual(compare(first, second)["reasons"], [CHECKS["operator"]])

    def test_difference_is_right_minus_left(self):
        first = self.rows["plan50"]
        second = dict(first, id="fixture", pct=71.5)
        self.assertEqual(compare(first, second)["differencePP"], 1.5)
        self.assertEqual(compare(second, first)["differencePP"], -1.5)

    def test_bad_or_incomplete_records_fail(self):
        for key, value in [("pct", 101), ("pct", True), ("pct", float("nan")),
                           ("year", None), ("url", ""), ("category", " "),
                           ("operator", "?"), ("id", "pen50")]:
            with self.subTest(key=key, value=value), self.assertRaises(ValueError):
                compare(self.rows["pen50"], {**self.rows["plan50"], key: value})

    def test_report_matches_source_and_enumerates_unique_pairs(self):
        saved = json.loads(Path(__file__).with_name("report.json").read_text(encoding="utf-8"))
        self.assertEqual(saved, self.data)
        self.assertEqual(len(self.rows), 6)
        pairs = self.data["pairs"]
        self.assertEqual(len(pairs), 15)
        self.assertEqual(len({frozenset((p["left"], p["right"])) for p in pairs}), 15)
        self.assertEqual(sum(p["comparable"] for p in pairs), 1)


if __name__ == "__main__":
    unittest.main()
