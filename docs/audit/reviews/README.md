# Depth review records

One JSON file per concept selected by `python3 scripts/audit_depth.py --sample 110`.
The file name is `<concept_id>.json` and the record is written only after the
lesson, its three knowledge points and its prerequisite context have been read.

The record is evidence, not a score. A dimension is `not_applicable` when the
band makes it irrelevant, for example proofs in arithmetic. Word count and
keyword frequency are never evidence on their own.

```json
{
  "concept_id": "real.limit.definition",
  "domain": "real_analysis",
  "lesson": "teaching/real.limit.definition.md",
  "band": "proof",
  "automated_verdict": "thin",
  "human_verdict": "thin",
  "reviewer": "depth-review",
  "reviewed_at": "2026-11-25",
  "dimensions": {
    "definition": "adequate",
    "intuition": "thin",
    "notation": "adequate",
    "worked_examples": "thin",
    "derivations": "thin",
    "theorems": "adequate",
    "proofs": "missing",
    "counterexamples": "missing",
    "misconceptions": "missing",
    "practice": "thin",
    "prerequisites": "adequate",
    "connections": "thin"
  },
  "evidence": [
    {
      "section": "## Definition",
      "note": "States the epsilon definition but never names the quantifier order as the content."
    }
  ],
  "deficiencies": [
    "No proof that the limit is unique, although uniqueness is used later."
  ],
  "mathematical_issues": [],
  "remediation": [
    "Add a proof of uniqueness from the definition, with the triangle inequality shown."
  ],
  "prepares_for_practice": "partly",
  "confidence": "high"
}
```

Allowed values: dimension statuses and `human_verdict` use
`missing | thin | adequate | strong` or `not_applicable` for dimensions.
`prepares_for_practice` uses `yes | partly | no`. `confidence` uses
`high | medium | low`.

`section` names a heading from the lesson, or `KP: <label>` when the evidence is
the knowledge-point shard itself. `mathematical_issues` lists only claims that
are wrong, unsupported where support is required or missing an assumption, with
the section that carries them.
