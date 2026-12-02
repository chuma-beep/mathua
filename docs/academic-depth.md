# Academic depth

Mathua covers 3,030 concepts across 25 domains. Coverage is not the gap. Depth is.
This document defines how depth is judged, what automation may and may not decide, and
how the review that follows is recorded.

The audit is evidence, not a score. A number that says a lesson is "72% rigorous" would
be invented precision: mathematical quality is not a weighted sum of headings. The
script therefore reports **statuses with reasons**, and a human review decides whether
a status is deserved.

## Statuses

| Status | Meaning |
| --- | --- |
| Missing | The content the dimension requires is absent. An empty lesson, a theorem with no statement, a prerequisite that does not exist. |
| Thin | Content exists but is not sufficient for the concept's mathematical purpose. A definition with no example, a proof-band lesson with no proof, three KPs pointing at one generic paragraph. |
| Adequate | Meets the standard expected for that concept at that level. Not maximal, but complete enough to learn from. |
| Strong | Thorough treatment with meaningful practice: the learner can reconstruct the idea, not only repeat it. |
| Not applicable | The dimension does not belong to this concept. Arithmetic is not asked for a proof; a definition is not asked for a derivation. |

Not applicable is a decision, not a failure to assess. A rubric that demands proofs from
multiplication tables produces theatre.

## Bands

Which dimensions apply depends on the band:

- **Foundations**: arithmetic, fractions, prealgebra. Fluency, representation, worked
  examples, common mistakes. Proofs and theorem statements are not applicable.
- **Procedural**: calculus, linear algebra, differential equations, probability,
  optimization and the applied domains. Definitions, derivations, worked examples,
  conditions of use, practice. Formal proofs apply only where the concept is a theorem.
- **Proof**: real analysis, abstract algebra, topology. Definitions, theorem statements,
  proofs or proof sketches, counterexamples, assumptions, and exercises that ask for
  reasoning rather than a number.

A concept can be promoted to the proof band without changing its domain. The override
list exists for that, and every entry needs a reason.

## Dimensions

1. Definition and terminology.
2. Conceptual explanation and intuition.
3. Mathematical notation and precision.
4. Worked examples.
5. Derivations.
6. Theorem statements.
7. Proofs or proof sketches.
8. Counterexamples.
9. Common misconceptions and failure cases.
10. Practice depth and assessment variety.
11. Prerequisite completeness.
12. Connections to related concepts.

The audit records each as a status. It does not average them.

## What the script decides, and what it does not

`scripts/audit_depth.py` reads the corpus read-only and writes
`docs/audit/academic-depth-baseline.json`.

It decides:

- whether a lesson body is empty, and so Missing;
- which structural markers a lesson contains, from `##` headings and recognised inline
  markers: definition, example, derivation, theorem, proof, counterexample, misconception;
- whether the three KP shards exist and whether each `section` resolves to a heading in
  the lesson;
- whether every prerequisite id exists in the concept set;
- whether the domain has a generator package;
- descriptive counts: words per lesson, median per domain, status totals.

It does not decide:

- whether a proof is correct, or whether a definition is the right definition;
- whether an explanation is good, only whether a marker exists;
- whether a generated problem tests the concept rather than its numbers;
- whether a lesson meets MIT or Tsinghua depth. That is the syllabus mapping's job.

Keyword presence is a signal for a human to check, never a verdict on its own. Word
count is reported for context and is **not** part of any classification. A 900-word
lesson can be thin and a 180-word definition can be adequate.

The classification rules are deliberately conservative: a proof-band concept with a
theorem statement but no proof is Thin, and a proof-band concept with no counterexample
is at most Adequate. Rules live in `classify()` and `dimension_statuses()`; change them
only with a reviewed reason, because the baseline is compared byte for byte in CI.

## Evidence, not adjectives

Every human assessment cites the lesson and the section it came from. The review record
is a JSON file per batch under `docs/audit/reviews/`, with one entry per concept:

```json
{
  "concept_id": "abstract.field.artin",
  "band": "proof",
  "reviewed_at": "2026-11-26",
  "reviewer": "agent-review",
  "verdict": "thin",
  "dimensions": { "theorem": "adequate", "proof": "missing", "counterexample": "missing" },
  "evidence": [
    { "section": "Statement", "note": "States the theorem, omits the fixed-field construction." },
    { "section": "Converse", "note": "One sentence; no proof or reference." }
  ],
  "deficiencies": ["no proof sketch", "no worked instance of the construction"],
  "correctness_flags": []
}
```

Automated evidence may seed a record. It may not fill `verdict` without a human or
agent reading the lesson. A record that says "thin" and cites only a word count is not
evidence and is rejected in review.

## Review workflow

1. Run the audit: `python3 scripts/audit_depth.py`.
2. Select the stratified sample with `python3 scripts/audit_depth.py --sample 110`.
   The sample is deterministic: it takes the weakest automated status first, then
   spreads across the priority domains and scores, so it is reproducible.
3. Review each concept against the twelve dimensions and write the record with section
   citations.
4. Calibrate the rules from disagreements between the automated status and the review.
   If a rule is wrong, fix the rule and regenerate the baseline in the same commit.
5. Only then choose the 30 weakest concepts for rewriting.

Rewrites preserve licensing and attribution. Imported OpenStax and Algebrica text is
not silently replaced by generated prose; a rewrite says which source it replaces and
why, in the commit and in the lesson front matter where one exists.

## Commands

```sh
python3 scripts/audit_depth.py                 # write the baseline
python3 scripts/audit_depth.py --check         # fail if the committed baseline is stale
python3 scripts/audit_depth.py --sample 110    # write the stratified review worksheet
```

`--check` is advisory in CI. Documentation and content quality must not be able to stop
a release by themselves, but a changed corpus with an unchanged baseline is visible in
the run.

## Limitations

- Heading-based detection misses a proof written in prose with no marker. The review
  exists to catch that, and the false Thin is recorded as a rule defect rather than
  quietly accepted.
- The generator mapping is per domain, not per concept. A domain with a package can
  still have concepts with no generator; this audit does not claim otherwise.
- The audit does not read the Go source for generator kinds. Practice depth is a
  separate workstream.
- KP alignment proves that a section exists, not that the section teaches the KP.
- The sample is stratified by automated status, so it over-represents Thin. That is
  intended for remediation, not for estimating the corpus average.
