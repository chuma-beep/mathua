#!/usr/bin/env python3
"""Academic depth baseline for the corpus.

This is an evidence collector, not a correctness judge. It records which
instructional structures exist for each concept, whether the knowledge-point
shards point at sections that exist, whether the prerequisites resolve and
whether the domain has a generator package. It never decides that a theorem is
true, a proof is valid or an explanation is clear.

Word count and keyword frequency are recorded as descriptive corpus facts and
are deliberately absent from every classification rule, with one documented
exception: a foundations lesson must open with an introduction of at least 30
words, because a bare definition with no orientation is the failure mode that
band exists to catch. A long lesson with no proof is a long lesson with no proof.

Three bands, because a rubric that applies proof criteria to arithmetic is
wrong and a rubric that lets real analysis pass on a summary is worse:

* foundations  arithmetic, fractions, prealgebra, early algebra
* procedural   calculus, linear algebra, discrete, number theory, ODEs,
               probability, optimization, numerical, graph theory, ML
* proof        real analysis, abstract algebra, topology

Concepts in a procedural domain whose id or subdomain marks them as proof
material can be promoted to the proof band with PROOF_OVERRIDES below.
"""

from __future__ import annotations

import argparse
import json
import os
import re
import statistics
import sys
from collections import Counter, defaultdict

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CONCEPTS = os.path.join(ROOT, "data", "concepts")
LESSONS = os.path.join(ROOT, "data", "lessons")
LESSONS_JSON = os.path.join(LESSONS, "lessons.json")
KP_DIR = os.path.join(LESSONS, "kp")
GENERATORS = os.path.join(ROOT, "internal", "generator")
BASELINE = os.path.join(ROOT, "docs", "audit", "academic-depth-baseline.json")

FOUNDATIONS = {
    "arithmetic", "fractions", "prealgebra",
}
PROOF = {
    "real_analysis", "abstract_algebra", "topology",
}
# Procedural concepts whose treatment is proof by nature. Kept explicit rather
# than guessed from a title, so promoting one is a reviewable edit.
PROOF_OVERRIDES: set[str] = set()

# The review sample is stratified over the advanced domains the initiative
# names. Keeping the order fixed rather than deriving it from counts means two
# runs of the same corpus select the same concepts.
SAMPLE_DOMAINS = [
    "real_analysis",
    "abstract_algebra",
    "topology",
    "linear_algebra",
    "discrete_math",
    "number_theory",
    "complex_numbers",
    "differential_equations",
    "probability_theory",
    "optimization",
    "machine_learning",
]

DOMAIN_GENERATOR = {
    "real_analysis": "realanalysis",
    "abstract_algebra": "abstract",
    "linear_algebra": "linalg",
    "number_theory": "numtheory",
    "differential_equations": "odes",
    "complex_numbers": "complex",
    "probability_theory": "probability",
    "graph_theory": "graphtheory",
    "machine_learning": "machinelearning",
    "discrete_math": "discrete",
    "data_structures_algorithms": "dsa",
    "numerical_analysis": "numerical",
    "calc1": "calculus",
    "calc2": "calculus",
    "calc3": "calculus",
}


def read_json(path: str):
    with open(path, encoding="utf-8") as handle:
        return json.load(handle)


def concepts(allowed: set[str]) -> list[dict]:
    """One entry per DAG concept.

    The concept files also carry lightweight rows that are not concepts (they
    have no grading type and no lesson mapping). The DAG is the authority: an
    id counts only when lessons.json maps it, and the richer duplicate wins.
    """
    found: dict[str, dict] = {}
    for name in sorted(os.listdir(CONCEPTS)):
        if not name.endswith(".json"):
            continue
        fallback = name[:-5]
        for item in read_json(os.path.join(CONCEPTS, name)):
            if not isinstance(item, dict) or item.get("id") not in allowed:
                continue
            item = dict(item)
            item.setdefault("domain", fallback)
            current = found.get(item["id"])
            if current is None or len(item) > len(current):
                found[item["id"]] = item
    out = [found[cid] for cid in sorted(found)]
    return out


def lesson_path(source: str) -> str:
    return os.path.join(LESSONS, source)


def headings(text: str) -> list[str]:
    return [m.group(2).strip() for m in re.finditer(r"(?m)^(#{2,4})\s+(.+)$", text)]


def norm(value: str) -> str:
    return re.sub(r"[^a-z0-9]+", " ", value.lower()).strip()


def band_for(concept: dict) -> str:
    if concept["id"] in PROOF_OVERRIDES:
        return "proof"
    domain = concept.get("domain", "")
    if domain in PROOF:
        return "proof"
    if domain in FOUNDATIONS:
        return "foundations"
    return "procedural"


def status(present: bool, band_requires: bool, band_allows: bool = True) -> str:
    if not band_allows:
        return "not_applicable"
    if not present:
        return "missing" if band_requires else "thin"
    return "adequate"


def analyse(text: str, kps: list | None) -> dict:
    heads = headings(text)
    low = text.lower()
    head_text = " | ".join(heads).lower()
    intro = re.split(r"(?m)^#{2,4}\s+", text, maxsplit=1)[0]
    # Lessons label structure in three ways: plain lines ("Proof. ..."), emphasis
    # ("**Proposition.**", "*Proof.*"), and callout directives ("::: example").
    # The start-of-line checks below must see the label itself, not its markup,
    # or a lesson that carries the proof is recorded as having none.
    plain = re.sub(r"(?m)^\s*(?:[*_]{1,3}|:::+)\s*", "", text)
    has = {
        "definition": bool(re.search(r"\bdefinition\b", head_text)) or bool(re.search(r"(?im)^\s*(definition|def\.)\b|\bis defined as\b", plain)),
        "intuition": len(intro.split()) >= 30,
        "notation": ("\\(" in text) or ("$" in text),
        "example": bool(re.search(r"\b(example|worked example|worked)\b", head_text)) or bool(re.search(r"(?im)^\s*(example|worked example)\b|\bfor example\b|\bexample\s*:", plain)),
        "derivation": bool(re.search(r"\b(derivation|derive|deriving)\b", head_text)) or bool(re.search(r"\bderivation\b", low)),
        "theorem": bool(re.search(r"\b(theorem|proposition|lemma|corollary)\b", head_text)) or bool(re.search(r"(?im)^\s*(theorem|proposition|lemma|corollary)\b", plain)),
        "proof": bool(re.search(r"\bproof\b", head_text)) or bool(re.search(r"(?im)^\s*(proof|proof sketch)\b", plain)),
        "counterexample": "counterexample" in low,
        "misconception": bool(re.search(r"\b(misconception|common mistake|pitfall|caution)\b", low)),
        "connections": bool(re.search(r"\b(see also|related|connection)\b", head_text)),
    }
    kp_rows = kps or []
    kp_sections = [kp.get("section", "") for kp in kp_rows if isinstance(kp, dict)]
    head_norm = {norm(h) for h in heads}
    kp_aligned = all(norm(s) in head_norm for s in kp_sections if s)
    subgoals = sum(len(kp.get("subgoals") or []) for kp in kp_rows if isinstance(kp, dict))
    # Practice must also be the lesson's own: a shard whose sections do not
    # resolve is a stale mapping, not evidence that practice exists.
    has["practice"] = kp_aligned and len(kp_rows) == 3 and subgoals >= 6
    return {
        "headings": heads,
        "presence": has,
        "kp_count": len(kp_rows),
        "kp_aligned": kp_aligned and len(kp_rows) == 3,
        "kp_subgoals": subgoals,
    }


def classify(band: str, dims: dict, has_text: bool) -> str:
    """Band-sensitive structural classification.

    "Missing" means no lesson body at all. A lesson that exists but lacks the
    structures its band requires is "thin", never "missing": the distinction is
    the user's, and collapsing the two made the first baseline claim that 68
    percent of concepts had no content when almost all had a lesson.

    No word count and no keyword frequency takes part, except the foundations
    introduction length (see the module docstring). The inputs are the presence
    of named instructional structures, KP integrity and section alignment.
    """
    if not has_text:
        return "missing"
    p = dims
    if band == "proof":
        if not p["theorem"] and not p["proof"]:
            return "thin"
        if not p["proof"]:
            return "thin"
        if not p["example"]:
            return "thin"
        if not p["counterexample"]:
            return "adequate"
        return "strong"
    if band == "foundations":
        if not p["example"]:
            return "thin"
        if not p["intuition"] or not p["practice"]:
            return "thin"
        if not p["misconception"]:
            return "adequate"
        return "strong"
    if not p["example"] and not p["definition"]:
        return "thin"
    if not p["example"] or not p["practice"]:
        return "thin"
    if not (p["derivation"] or p["theorem"]):
        return "adequate"
    return "strong"


def dimension_statuses(band: str, dims: dict) -> dict:
    proof_band = band == "proof"
    rows = {
        "definition": status(dims["definition"], True),
        "intuition": status(dims["intuition"], True),
        "notation": status(dims["notation"], True),
        "worked_examples": status(dims["example"], True),
        "derivations": status(dims["derivation"], proof_band or band == "procedural"),
        "theorems": status(dims["theorem"], proof_band, proof_band),
        "proofs": status(dims["proof"], proof_band, proof_band),
        "counterexamples": status(dims["counterexample"], proof_band, proof_band),
        "misconceptions": status(dims["misconception"], False),
        "practice": status(dims["practice"], True),
        "prerequisites": "adequate",
        "connections": status(dims["connections"], False),
    }
    return rows


def generator_available(domain: str, packages: set[str]) -> str:
    name = DOMAIN_GENERATOR.get(domain, domain.replace("_", ""))
    return name if name in packages else ""


def stratified_sample(records: list[dict], size: int) -> dict:
    """Select a deterministic review sample across the advanced domains.

    Quotas are proportional to domain size with at least one concept each, and
    ties break on the domain name. Inside a domain the weakest structural
    verdict comes first, then the concept id, so two runs on the same corpus
    select the same concepts. The sample is a review worksheet, not a verdict.
    """
    rank = {"missing": 0, "thin": 1, "adequate": 2, "strong": 3}
    by_domain: dict[str, list[dict]] = defaultdict(list)
    for record in records:
        if record["domain"] in SAMPLE_DOMAINS:
            by_domain[record["domain"]].append(record)
    total = sum(len(rows) for rows in by_domain.values())
    if size <= 0 or total == 0:
        return {"schema": 1, "size": 0, "domains": [], "entries": []}

    quotas: dict[str, int] = {}
    remainders: list[tuple[float, str]] = []
    for domain in SAMPLE_DOMAINS:
        count = len(by_domain.get(domain, []))
        if count == 0:
            continue
        exact = size * count / total
        base = max(1, int(exact))
        quotas[domain] = base
        remainders.append((exact - base, domain))

    assigned = sum(quotas.values())
    if assigned < size:
        for _, domain in sorted(remainders, key=lambda item: (-item[0], item[1])):
            if assigned == size:
                break
            quotas[domain] += 1
            assigned += 1
    while assigned > size:
        trimmed = False
        for domain in sorted(quotas, key=lambda name: (quotas[name], name), reverse=True):
            if quotas[domain] > 1:
                quotas[domain] -= 1
                assigned -= 1
                trimmed = True
                break
        if not trimmed:
            break

    entries: list[dict] = []
    for domain in SAMPLE_DOMAINS:
        rows = by_domain.get(domain, [])
        rows.sort(key=lambda row: (rank.get(row["verdict"], 9), row["concept"]))
        entries.extend(rows[: quotas.get(domain, 0)])

    return {
        "schema": 1,
        "size": len(entries),
        "domains": [{"domain": domain, "quota": quotas[domain]} for domain in SAMPLE_DOMAINS if domain in quotas],
        "entries": entries,
        "note": "Review each entry against the lesson before recording a verdict; see docs/academic-depth.md.",
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="fail when the committed baseline is stale")
    parser.add_argument("--out", default=BASELINE, help="baseline path")
    parser.add_argument("--sample", type=int, default=0, metavar="N",
                        help="write a deterministic stratified review sample of N concepts instead")
    parser.add_argument("--sample-out", default=os.path.join(ROOT, "docs", "audit", "academic-depth-sample.json"),
                        help="review sample path")
    parser.add_argument("--quiet", action="store_true")
    args = parser.parse_args()

    mappings = {row["concept_id"]: row["source"] for row in read_json(LESSONS_JSON)}
    corpus = concepts(set(mappings))
    by_id = {c["id"]: c for c in corpus}
    packages = {name for name in os.listdir(GENERATORS) if os.path.isdir(os.path.join(GENERATORS, name))}

    domains = defaultdict(lambda: {
        "concepts": 0, "words": [], "kps": 0, "aligned": 0,
        "status": Counter(), "proof_gap": 0, "weak_example": 0,
    })
    status_totals = Counter()
    proof_gaps: list[dict] = []
    weak_examples: list[dict] = []
    records: list[dict] = []
    dangling: list[dict] = []
    misaligned: list[dict] = []
    unmapped_domains: set[str] = set()
    dimension_totals = defaultdict(Counter)

    for concept in corpus:
        cid = concept["id"]
        domain = concept.get("domain", "?")
        band = band_for(concept)
        source = mappings.get(cid, "")
        text = ""
        if source and os.path.exists(lesson_path(source)):
            with open(lesson_path(source), encoding="utf-8", errors="ignore") as handle:
                text = handle.read()
        kp_file = os.path.join(KP_DIR, cid + ".json")
        kps = read_json(kp_file) if os.path.exists(kp_file) else None
        dims = analyse(text, kps)

        missing_prereqs = [p for p in concept.get("prerequisites") or [] if p not in by_id]
        if missing_prereqs:
            dangling.append({"concept": cid, "missing": sorted(missing_prereqs)})
        dims["prerequisites"] = not missing_prereqs

        if not dims["kp_aligned"]:
            misaligned.append({"concept": cid, "kp_count": dims["kp_count"], "aligned": dims["kp_aligned"]})

        gen = generator_available(domain, packages)
        if not gen:
            unmapped_domains.add(domain)

        verdict = classify(band, dims["presence"], bool(text.strip()))
        status_totals[verdict] += 1
        records.append({
            "concept": cid,
            "domain": domain,
            "band": band,
            "verdict": verdict,
            "lesson": source,
            "dimensions": dimension_statuses(band, dims["presence"]),
            "kp_count": dims["kp_count"],
            "kp_aligned": dims["kp_aligned"],
            "prerequisites": len(concept.get("prerequisites") or []),
        })
        row = domains[domain]
        row["concepts"] += 1
        row["words"].append(len(text.split()))
        row["kps"] += dims["kp_count"]
        row["aligned"] += 1 if dims["kp_aligned"] else 0
        row["status"][verdict] += 1

        if band == "proof" and not (dims["presence"]["theorem"] and dims["presence"]["proof"]):
            proof_gaps.append({"concept": cid, "domain": domain, "lesson": source,
                               "theorem": dims["presence"]["theorem"], "proof": dims["presence"]["proof"]})
            row["proof_gap"] += 1
        if not dims["presence"]["example"]:
            weak_examples.append({"concept": cid, "domain": domain, "lesson": source})
            row["weak_example"] += 1

        for name, value in dimension_statuses(band, dims["presence"]).items():
            dimension_totals[name][value] += 1

    by_domain = []
    for domain in sorted(domains):
        row = domains[domain]
        words = row["words"]
        by_domain.append({
            "domain": domain,
            "concepts": row["concepts"],
            "verdicts": dict(sorted(row["status"].items())),
            "proof_gap": row["proof_gap"],
            "weak_example": row["weak_example"],
            "kps": row["kps"],
            "kps_aligned": row["aligned"],
            "generator": generator_available(domain, packages),
            # Descriptive only. Not an input to any verdict.
            "median_words": int(statistics.median(words)) if words else 0,
        })

    report = {
        "generated_by": "scripts/audit_depth.py",
        "schema": 1,
        "rubric": "docs/academic-depth.md",
        "corpus": {
            "concepts": len(corpus),
            "domains": len(domains),
            "lessons_mapped": sum(1 for c in corpus if c["id"] in mappings),
            "knowledge_points": sum(row["kps"] for row in domains.values()),
        },
        "status_counts": dict(sorted(status_totals.items())),
        "dimension_status": {k: dict(sorted(v.items())) for k, v in sorted(dimension_totals.items())},
        "by_domain": by_domain,
        "proof_gaps": proof_gaps,
        "weak_examples": weak_examples,
        "dangling_prerequisites": dangling,
        "kp_misaligned": misaligned,
        "practice_unmapped_domains": sorted(unmapped_domains),
        "notes": [
            "Verdicts are structural. They record which named instructional parts exist.",
            "No verdict claims a theorem is true or a proof is valid.",
            "Word count is descriptive only and never enters a verdict, except the foundations introduction length.",
            "A human review entry overrides an automated verdict when one is recorded.",
        ],
    }

    if args.sample:
        sample = stratified_sample(records, args.sample)
        sample_payload = json.dumps(sample, indent=2, sort_keys=True) + "\n"
        os.makedirs(os.path.dirname(args.sample_out), exist_ok=True)
        with open(args.sample_out, "w", encoding="utf-8") as handle:
            handle.write(sample_payload)
        if not args.quiet:
            print(f"wrote {os.path.relpath(args.sample_out, ROOT)} size={sample['size']}")
        return 0

    payload = json.dumps(report, indent=2, sort_keys=True) + "\n"
    if args.check:
        if not os.path.exists(args.out):
            print(f"academic depth baseline missing: {os.path.relpath(args.out, ROOT)}", file=sys.stderr)
            return 1
        with open(args.out, encoding="utf-8") as handle:
            if handle.read() != payload:
                print("academic depth baseline is stale; run scripts/audit_depth.py", file=sys.stderr)
                return 1
        if not args.quiet:
            print("academic depth baseline is current")
        return 0

    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    with open(args.out, "w", encoding="utf-8") as handle:
        handle.write(payload)

    if not args.quiet:
        print(f"wrote {os.path.relpath(args.out, ROOT)}")
        print(f"concepts={len(corpus)} verdicts={dict(sorted(status_totals.items()))}")
        print(f"proof-band gaps={len(proof_gaps)} weak-example concepts={len(weak_examples)}")
        print(f"dangling prerequisites={len(dangling)} kp misaligned={len(misaligned)}")
        if unmapped_domains:
            print("practice domains without a generator package: " + ", ".join(sorted(unmapped_domains)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
