#!/usr/bin/env python3
"""Coverage report for the corpus solution schemas.

`go test ./internal/generator/ -run LearnerDomains` is the gate: it fails on a
concept in the six learner domains that has neither a schema nor a reasoned
exemption. This script is the human-facing version, it prints the coverage so
`make validate` shows where the content wave has got to, and cross-checks that
the directory and the Go gate agree about what is authored.

It never fails on missing content by itself. The Go test owns that decision;
this owns the count.
"""
import json
import os
import sys

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CONCEPTS = os.path.join(ROOT, "data", "concepts")
SOLUTIONS = os.path.join(ROOT, "data", "lessons", "solutions")
COVERAGE_TEST = os.path.join(ROOT, "internal", "generator", "solutions_coverage_test.go")
LEARNER_DOMAINS = {
    "arithmetic", "fractions", "prealgebra",
    "algebra", "geometry", "trigonometry",
}


def authored() -> set[str]:
    return {
        name[:-5]
        for name in os.listdir(SOLUTIONS)
        if name.endswith(".json")
    }


def generator_explained() -> set[str]:
    """Concept ids the coverage gate accepts without a JSON schema.

    The Go test owns the reasons. This reads the same map so the human report
    counts an explicit exemption instead of calling it missing. A schema and an
    exemption are different states; neither is silently treated as the other.
    """
    text = open(COVERAGE_TEST, encoding="utf-8").read()
    start = text.find("var generatorExplained = map[string]string{")
    if start == -1:
        return set()
    end = text.find("\n}", start)
    block = text[start:end]
    return set(__import__("re").findall(r'^\s*"([^"]+)":\s*"', block, __import__("re").M))


def main() -> int:
    have = authored()
    explained = generator_explained()
    by_domain: dict[str, list[str]] = {}
    known: set[str] = set()
    for name in sorted(os.listdir(CONCEPTS)):
        if not name.endswith(".json"):
            continue
        with open(os.path.join(CONCEPTS, name)) as fh:
            raw = json.load(fh)
        items = raw if isinstance(raw, list) else raw.get("concepts", raw.get("items", []))
        for item in items:
            if not isinstance(item, dict):
                continue
            cid, dom = item.get("id"), item.get("domain")
            if not cid:
                continue
            known.add(cid)
            if dom in LEARNER_DOMAINS:
                by_domain.setdefault(dom, []).append(cid)

    total = sum(len(v) for v in by_domain.values())
    done = sum(1 for v in by_domain.values() for c in v if c in have)
    exempt = sum(1 for v in by_domain.values() for c in v if c in explained and c not in have)
    for dom in sorted(by_domain):
        cs = by_domain[dom]
        n = sum(1 for c in cs if c in have)
        e = sum(1 for c in cs if c in explained and c not in have)
        print(f"note: solutions: {dom:14} {n:3}/{len(cs):<3} authored, {e:3} generator-explained")

    # Every shipped schema must name a concept that exists, or it is dead
    # content that will never be served. "Exists" is the corpus, not the six
    # learner domains: `topo.dimension` computes from parameters and answers with
    # an authored schema, and the engine serves it exactly as it serves a
    # learner-domain concept. Restricting this set to the learner domains
    # reported that schema as dead, so `make validate` failed on it while CI --
    # which does not run this script -- stayed green.
    orphans = sorted(have - known)
    if orphans:
        print(f"error: {len(orphans)} schema(s) name no concept in the six learner domains:",
              file=sys.stderr)
        for c in orphans:
            print(f"  {c}", file=sys.stderr)
        return 1

    unaccounted = total - done - exempt
    if unaccounted:
        print(f"error: {unaccounted} learner-domain concepts have no schema and no reasoned exemption", file=sys.stderr)
        return 1
    print(
        f"OK: {done} of {total} learner-domain concepts have an authored schema, "
        f"{exempt} have a reasoned generator-explained exemption, 0 unaccounted"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
