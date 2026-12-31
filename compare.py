"""Check whether two Chilean target statements support a point difference."""

from itertools import combinations
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
CHECKS = {
    "category": "The sources count different kinds of energy.",
    "denominator": "The shares use different totals.",
    "year": "The target years differ.",
    "operator": "A minimum, a strict threshold and a stated target have different meanings.",
}


def validate(claim):
    for key in ("id", "source", "url", "locator", "category", "denominator", "en", "es"):
        if not isinstance(claim.get(key), str) or not claim[key].strip():
            raise ValueError(f"Missing field: {key}")
    if not claim["url"].startswith("https://www.energia.gob.cl/"):
        raise ValueError("This pilot uses only the Chilean energy ministry corpus.")
    if claim.get("operator") not in ("≥", ">", "="):
        raise ValueError("Unknown target qualifier")
    for field in ("year", "sourceYear"):
        if type(claim.get(field)) is not int or not 1900 <= claim[field] < 2200:
            raise ValueError(f"Invalid year: {field}")
    if type(claim.get("pct")) not in (float, int) or not 0 <= claim["pct"] <= 100:
        raise ValueError("Expected a percentage between 0 and 100")


def compare(left, right):
    validate(left)
    validate(right)
    if left["id"] == right["id"]:
        raise ValueError("Select distinct records")
    reasons = [message for key, message in CHECKS.items() if left[key] != right[key]]
    return {
        "left": left["id"],
        "right": right["id"],
        "comparable": not reasons,
        "differencePP": None if reasons else right["pct"] - left["pct"],
        "reasons": reasons,
    }


def report():
    raw = json.loads((HERE / "evidence.json").read_text(encoding="utf-8"))
    claims = []
    seen = set()
    for row in raw["claims"]:
        claim = {**row, **raw["documents"][row["document"]]}
        validate(claim)
        if claim["id"] in seen:
            raise ValueError(f"Duplicate ID: {claim['id']}")
        seen.add(claim["id"])
        claims.append(claim)
    return {"claims": claims, "pairs": [compare(a, b) for a, b in combinations(claims, 2)]}


if __name__ == "__main__":
    print(json.dumps(report(), ensure_ascii=False, allow_nan=False, indent=2))
