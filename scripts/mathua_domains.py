#!/usr/bin/env python3
"""Build and apply Mathua Domains hubs and paired task issues.

The script reads data/concepts/*.json, data/lessons/lessons.json,
data/lessons/mapping.json, data/lessons/kp/*.json and
docs/audit/reviews/*.json. It is a dry run by default. With --apply it creates
missing labels and creates or updates one hub issue per subject domain. With
--seed-pilot it seeds the seven pilot concepts. With --seed-wave1 it seeds
paired lesson and problem tasks for every Wave 1 concept, adds them to the
Project and refreshes hub task links and scorecards. Enrichment is excluded
because it is not a subject domain with lessons and generators.

Usage:
  python3 scripts/mathua_domains.py --seed-wave1
  python3 scripts/mathua_domains.py --apply --seed-wave1 --project-url https://github.com/orgs/mathua-com/projects/1
"""
from __future__ import annotations

import argparse
import http.client
import json
import os
import re
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from collections import defaultdict

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CONCEPTS_DIR = os.path.join(ROOT, "data", "concepts")
REVIEWS_DIR = os.path.join(ROOT, "docs", "audit", "reviews")
REPO = "mathua-com/mathua"
WAVE1 = {"probability_theory", "linear_algebra", "calc1", "real_analysis"}

LABELS = {
    "kind:domain-hub": ("6e7781", "Generated domain hub issue"),
    "track:lesson": ("1f883d", "Lesson prose, worked examples and 3-KP shards"),
    "track:problems": ("0969da", "Go generators, fuzz tests and grading seams"),
    "track:graph": ("8250df", "Prerequisites, grading types and lesson mappings"),
    "track:audit": ("bf8700", "Audit untouched concepts"),
    "wave:1": ("d97706", "Wave 1 domain"),
    "reward:contributor": ("fbca04", "Eligible for Contributor review after merged work"),
    "needs-math-review": ("d4c5f9", "Needs a math or pedagogy reviewer"),
    "needs-code-review": ("bfd4f2", "Needs a Go or grading reviewer"),
    "peer-reviewed": ("0e8a16", "Rubric checklist signed off in the PR"),
}


def load_domains():
    domains = {}
    for name in sorted(os.listdir(CONCEPTS_DIR)):
        if not name.endswith(".json") or name == "enrichment.json":
            continue
        slug = name[:-5]
        with open(os.path.join(CONCEPTS_DIR, name)) as f:
            concepts = json.load(f)
        domains[slug] = concepts
    return domains


def load_reviews():
    reviews = {}
    if not os.path.isdir(REVIEWS_DIR):
        return reviews
    for name in os.listdir(REVIEWS_DIR):
        if not name.endswith(".json"):
            continue
        with open(os.path.join(REVIEWS_DIR, name)) as f:
            rec = json.load(f)
        cid = rec.get("concept_id")
        if cid:
            reviews[cid] = rec
    return reviews


def cell(value):
    return str(value or "").replace("|", "\\|").replace("\n", " ").strip()


def build_hub_body(slug, concepts, reviews, project_url, task_map=None):
    filtered = project_url + "?filterQuery=" + "domain%3A" + slug
    groups = defaultdict(list)
    for concept in concepts:
        groups[concept.get("subdomain", "") or "unassigned"].append(concept)
    reviewed_count = sum(1 for concept in concepts if concept.get("id") in reviews)
    math_issues = sum(
        len(reviews.get(concept.get("id"), {}).get("mathematical_issues", []))
        for concept in concepts
    )
    concept_ids = {concept.get("id", "") for concept in concepts}
    show_tasks = slug in WAVE1 or (
        task_map is not None and any(cid in task_map for cid in concept_ids)
    )
    if task_map is None:
        if slug in WAVE1:
            score = (
                "**Scorecard:** %d concepts across %d subdomains; %d reviewed concepts; "
                "%d mathematical issues; %d paired tasks planned."
                % (len(concepts), len(groups), reviewed_count, math_issues, len(concepts) * 2)
            )
        else:
            score = (
                "**Scorecard:** %d concepts across %d subdomains; %d reviewed concepts; "
                "%d mathematical issues; tracking-only until opened."
                % (len(concepts), len(groups), reviewed_count, math_issues)
            )
    else:
        entries = [task_map[cid] for cid in concept_ids if cid in task_map]
        seeded = 0
        open_tasks = 0
        peer_reviewed = 0
        for entry in entries:
            for key, label_key in (("lesson", "lesson_labels"), ("problems", "problem_labels")):
                if not entry.get(key):
                    continue
                seeded += 1
                if str(entry.get(key + "_state", "open")).lower() != "closed":
                    open_tasks += 1
                if "peer-reviewed" in (entry.get(label_key) or set()):
                    peer_reviewed += 1
        suffix = (
            "%d seeded tasks (%d open, %d peer-reviewed)."
            % (seeded, open_tasks, peer_reviewed)
        )
        if slug in WAVE1:
            score = (
                "**Scorecard:** %d concepts across %d subdomains; %d reviewed concepts; "
                "%d mathematical issues; %s"
                % (len(concepts), len(groups), reviewed_count, math_issues, suffix)
            )
        else:
            score = (
                "**Scorecard:** %d concepts across %d subdomains; %d reviewed concepts; "
                "%d mathematical issues; %s"
                % (len(concepts), len(groups), reviewed_count, math_issues, suffix)
            )
    lines = [
        "Generated from `data/concepts/%s.json` and `docs/audit/reviews/*.json`." % slug,
        "",
        "**Project board:** [Mathua Domains filtered to `domain:%s`](%s)" % (slug, filtered),
        "**Rubric and review workflow:** [docs/mathua-domains.md](../blob/main/docs/mathua-domains.md)",
        "",
    ]
    if slug in WAVE1:
        lines.append("**Wave:** `wave:1`")
    else:
        lines.append("**Wave:** tracking-only until opened. Do not claim tasks yet.")
    lines += [
        "",
        score,
        "",
        "Tasks are grouped by `subdomain`. Paired `track:lesson` and `track:problems` issues link to each other.",
        "",
    ]
    for subdomain in sorted(groups):
        rows = groups[subdomain]
        lines += [
            "### `%s` (%d concepts)" % (subdomain, len(rows)),
            "",
        ]
        if show_tasks:
            lines += [
                "| Concept | Label | Lesson task | Problems task | Depth issues | Human verdict |",
                "| --- | --- | --- | --- | --- | --- |",
            ]
        else:
            lines += [
                "| Concept | Label | Depth issues | Human verdict |",
                "| --- | --- | --- | --- |",
            ]
        for concept in sorted(rows, key=lambda c: c.get("id", "")):
            cid = concept.get("id", "")
            review = reviews.get(cid, {})
            issues = len(review.get("mathematical_issues", []))
            verdict = review.get("human_verdict", "not reviewed")
            if show_tasks:
                entry = (task_map or {}).get(cid) or {}
                cells = []
                for key in ("lesson", "problems"):
                    number = entry.get(key)
                    if number:
                        cells.append("[#%d](../issues/%d)" % (number, number))
                    elif task_map is None:
                        cells.append("planned")
                    else:
                        cells.append("not seeded")
                lines.append(
                    "| `%s` | %s | %s | %s | %d | %s |"
                    % (
                        cell(cid),
                        cell(concept.get("label", "")),
                        cells[0],
                        cells[1],
                        issues,
                        cell(verdict),
                    )
                )
            else:
                lines.append(
                    "| `%s` | %s | %d | %s |"
                    % (cell(cid), cell(concept.get("label", "")), issues, cell(verdict))
                )
        lines.append("")
    lines += [
        "### Definition of done",
        "",
        "Close this hub as Complete only when the six conditions in",
        "`docs/mathua-domains.md` Section 7 hold and the scorecard is updated.",
        "",
    ]
    return "\n".join(lines)

def run_gh(args, repo):
    cmd = ["gh"] + args + ["--repo", repo]
    result = subprocess.run(cmd, capture_output=True, text=True)
    if result.returncode != 0:
        raise RuntimeError("%s failed: %s" % (" ".join(cmd), result.stderr.strip()))
    return result.stdout.strip()


def apply_labels(domains, repo):
    existing = {}
    out = run_gh(["label", "list", "--limit", "500", "--json", "name"], repo)
    for item in json.loads(out or "[]"):
        existing[item["name"]] = True
    wanted = dict(LABELS)
    for slug in domains:
        wanted["domain:" + slug] = ("0e8a16", "Domain hub and tasks for " + slug)
    for name, (color, description) in sorted(wanted.items()):
        if name in existing:
            continue
        run_gh(
            ["label", "create", name, "--color", color, "--description", description],
            repo,
        )
        print("created label", name)


def apply_hubs(domains, reviews, project_url, repo, task_map=None):
    existing = {}
    out = run_gh(
        [
            "issue",
            "list",
            "--state",
            "all",
            "--label",
            "kind:domain-hub",
            "--limit",
            "200",
            "--json",
            "number,title",
        ],
        repo,
    )
    for item in json.loads(out or "[]"):
        existing[item["title"]] = item["number"]
    for slug in sorted(domains):
        title = "Mathua Domains: " + slug
        body = build_hub_body(slug, domains[slug], reviews, project_url, task_map)
        labels = ["kind:domain-hub", "domain:" + slug]
        if slug in WAVE1:
            labels.append("wave:1")
        label_args = []
        for label in labels:
            label_args += ["--label", label]
        if title in existing:
            number = str(existing[title])
            path = os.path.join(ROOT, ".domain-hub-body.md")
            with open(path, "w") as f:
                f.write(body)
            run_gh(["issue", "edit", number, "--body-file", path], repo)
            os.remove(path)
            print("updated hub", number, slug)
        else:
            path = os.path.join(ROOT, ".domain-hub-body.md")
            with open(path, "w") as f:
                f.write(body)
            url = run_gh(
                ["issue", "create", "--title", title, "--body-file", path] + label_args,
                repo,
            )
            os.remove(path)
            print("created hub", url, slug)


PILOT = [
    {
        "concept": "calc.limit.supremum",
        "label": "Supremum and infimum",
        "domain": "real_analysis",
        "subdomain": "real_analysis.order",
        "difficulty": "Standard",
        "grading": "symbolic",
        "lesson": "data/lessons/algebrica/sets-and-numbers/supremum-and-infimum.md",
        "review": "docs/audit/reviews/calc.limit.supremum.json",
        "generator": "internal/generator/calculus/generators.go:85 (supremumGen)",
        "provenance": "algebrica",
        "evidence": [
            "The discussion of Q misstates what happens there: the set has no least upper bound in Q.",
            "No proof of the equivalence between the epsilon-characterisation and the sequence characterisation.",
            "No worked nontrivial supremum, so the epsilon argument is illustrated only on intervals.",
            "No reasoning exercises, although the concept is in the proof band.",
        ],
        "changes": [
            "Correct the Q passage: the set is bounded above in Q but has no supremum in Q, and its supremum in R is sqrt(2).",
            "Prove the epsilon-characterisation and the sequence characterisation equivalence.",
            "Add a nontrivial supremum such as {1 - 1/n} and a function example.",
            "Add proof-style exercises that ask for the epsilon argument.",
        ],
        "generator_changes": [
            "Check that generated answers match the symbolic grading type and round-trip through grading/sympy_service.py in equivalent forms.",
            "Guard boundary cases: open and closed intervals, unbounded sets, sets whose supremum is not attained and the rationals cut at sqrt(2).",
            "Verify that the answer key and explanation state the uniform epsilon definition and match the displayed example.",
        ],
    },
    {
        "concept": "calc.limit.uniform_continuity",
        "label": "Uniform continuity",
        "domain": "real_analysis",
        "subdomain": "real_analysis.limit",
        "difficulty": "Advanced",
        "grading": "symbolic",
        "lesson": "data/lessons/algebrica/functions/uniform-continuity.md",
        "review": "docs/audit/reviews/calc.limit.uniform_continuity.json",
        "generator": "internal/generator/calculus/generators.go:86 and internal/generator/calculus/variety_claims.go:109 (varietyWrap with uniformContinuityGen)",
        "provenance": "algebrica",
        "evidence": [
            "The lesson claims continuous functions on a dense subset extend continuously; uniform continuity is required for the extension and uniqueness.",
            "No proof of the Heine-Cantor theorem, the central result of the lesson.",
            "No proof of the equivalence between the epsilon-delta and sequential characterisations.",
            "Uniform continuity is said not to imply Lipschitz continuity without an example; sqrt(x) on [0,1] settles it.",
            "The KP Introduction promises 1/x on (0,1) as a non-uniform case but the lesson never mentions it.",
            "Lipschitz continuity requires L > 0, which excludes every constant function; the standard definition allows L >= 0.",
            "Example 1 attaches a sequential-characterisation sentence about [a,b] to unbounded sequences x_n = n + 1/n and y_n = n, which concern R.",
        ],
        "changes": [
            "Correct the dense-subset sentence to require uniform continuity for continuous extension.",
            "Add the standard open-cover or bisection proof of Heine-Cantor and prove the sequential characterisation in both directions.",
            "Allow L >= 0 in the Lipschitz definition and add sqrt(x) on [0,1] as uniformly continuous but not Lipschitz, with the derivative blow-up shown.",
            "Work x^2 on [0,1] with an explicit delta and add 1/x on (0,1) as the promised non-uniform case.",
            "Repair Example 1 so its sequences and logical attachment establish the stated result.",
        ],
        "generator_changes": [
            "Ensure equivalent symbolic answers round-trip through grading/sympy_service.py and are cleanly enterable in MathLive on desktop and mobile.",
            "Guard edge cases: compact vs open domains, 1/x on (0,1), sqrt(x) on [0,1], constant functions with L = 0 and strict vs non-strict inequalities.",
            "Verify that the explanation matches the generated quantifier order and the chosen delta or epsilon.",
        ],
    },
    {
        "concept": "calc.seq.cauchy",
        "label": "Cauchy sequences",
        "domain": "real_analysis",
        "subdomain": "real_analysis.seq",
        "difficulty": "Standard",
        "grading": "symbolic",
        "lesson": "data/lessons/algebrica/sequences/cauchy-sequence.md",
        "review": "docs/audit/reviews/calc.seq.cauchy.json",
        "generator": "internal/generator/calculus/generators.go:88 and internal/generator/calculus/concept_variety.go:157 (cauchySeqGen)",
        "provenance": "algebrica",
        "evidence": [
            "The definition is conflated with the completeness theorem.",
            "No proof that a Cauchy sequence converges in the reals; completeness is only mentioned in an aside.",
            "No counterexample in the rationals.",
            "The examples 1/n and the geometric series are asserted, not verified with epsilon.",
        ],
        "changes": [
            "Define Cauchy by the epsilon-N condition alone and state \"in the reals, Cauchy if and only if convergent\" as a theorem depending on completeness.",
            "Prove that a Cauchy sequence converges in the reals via Bolzano-Weierstrass or nested intervals.",
            "Add the rationals counterexample: a sequence of rationals converging to sqrt(2).",
            "Verify the 1/n and (-1)^n examples with explicit epsilon bounds and align all three KP shard sections.",
        ],
        "generator_changes": [
            "Check symbolic expression equivalence through grading/sympy_service.py and MathLive entry for all generated answer forms.",
            "Guard edge cases: bounded sequences that are not Cauchy such as (-1)^n, rational sequences lacking a rational limit, and epsilon-N bounds with N depending on epsilon.",
            "Check that the explanation derives the same N bound the answer key uses.",
        ],
    },
    {
        "concept": "calc.integral.riemann_criteria",
        "label": "Riemann integrability criteria",
        "domain": "real_analysis",
        "subdomain": "real_analysis.deriv",
        "difficulty": "Advanced",
        "grading": "symbolic",
        "lesson": "data/lessons/algebrica/integrals/riemann-integrability-criteria.md",
        "review": "docs/audit/reviews/calc.integral.riemann_criteria.json",
        "generator": "internal/generator/calculus/generators.go:73 and internal/generator/calculus/concept_variety.go:83 (riemannCriteriaGen)",
        "provenance": "algebrica",
        "evidence": [
            "No worked computation of the gap for a specific function and partition.",
            "No proof of the equivalence of the two criteria, the continuity criterion or the measure-zero criterion.",
            "The monotone proof is wrong as stated because the mesh factor is missing.",
            "No proof that Thomae's integral is zero.",
            "No link to the Lebesgue integral that the measure-zero criterion points to.",
            "The concept is graded as symbolic, but the generator emits multiple-choice concept claims.",
        ],
        "changes": [
            "Compute the gap for f(x) = x on [0,1] with the uniform partition and show it tends to zero.",
            "Prove the epsilon criterion from equality of the upper and lower integrals.",
            "Correct the monotone argument with the mesh bound and the total variation.",
            "Prove the finite-discontinuity case with the explicit small-interval estimate.",
            "Prove the converse of the measure-zero criterion or state it as a named theorem with a reference; link to the Lebesgue integral.",
            "Align the generator with the symbolic grading type and add a computation item; remove false general squeezing claims and the Dirichlet counterexample gap statement.",
        ],
        "generator_changes": [
            "Replace multiple-choice concept claims with symbolic items aligned to the concept's symbolic grading type.",
            "Add a worked gap computation for f(x) = x on [0,1] with the uniform partition.",
            "Guard edge cases: Dirichlet's function (gap does not tend to zero), Thomae's function (integrable despite discontinuities), unbounded functions and non-finite partitions.",
            "Verify symbolic answers in grading/sympy_service.py and MathLive entry on desktop and mobile.",
        ],
    },
    {
        "concept": "prob.comb.birthday",
        "label": "The birthday problem",
        "domain": "probability_theory",
        "subdomain": "probability_theory.combinatorial",
        "difficulty": "Starter",
        "grading": "numeric",
        "lesson": "data/lessons/authored/prob.comb.birthday.md",
        "review": "docs/audit/reviews/prob.comb.birthday.json",
        "generator": "internal/generator/probability/wave26.go:39 and :109 (birthday), test internal/generator/probability/wave26_test.go",
        "provenance": "original",
        "evidence": [
            "No correct no-collision formula with the falling factorial.",
            "No computation for 23 people or for general n.",
            "No explicit model assumption.",
            "Practice never evaluates a birthday probability.",
            "The lesson states the collision formula as n!/(n^k), which can exceed 1; the correct no-collision probability is n(n-1)...(n-k+1)/n^k = n!/((n-k)! n^k).",
        ],
        "changes": [
            "State the model: k people and n equally likely independent birthdays.",
            "Derive the no-collision falling-factorial product and compute the value for 23 people and 365 days.",
            "Distinguish the expected pair count from the collision probability and introduce k explicitly in the Pairs section.",
            "Fix the Complement formula and align all three KP shard sections with the worked calculations.",
        ],
        "generator_changes": [
            "Guard edge cases: k = 0, k = 1, k = n, k > n, n = 1 and values that make the collision probability exceed 1 if the wrong formula is used.",
            "Keep outputs in [0,1] and return the collision probability or complement stated in the prompt.",
            "Verify numeric answers are cleanly enterable in MathLive and explanations match the chosen k and n.",
        ],
    },
    {
        "concept": "linalg.det.properties",
        "label": "Properties of determinants",
        "domain": "linear_algebra",
        "subdomain": "linear_algebra.determinants",
        "difficulty": "Standard",
        "grading": "numeric",
        "lesson": "data/lessons/teaching/linalg.det.properties.md",
        "review": "docs/audit/reviews/linalg.det.properties.json",
        "generator": "internal/generator/linalg/generators.go:37 (determinantPropertiesGen)",
        "provenance": "original",
        "evidence": [
            "No definition of the determinant or of its alternating multilinear characterisation.",
            "No geometric meaning: volume scaling would make the k^n rule immediate.",
            "No numeric matrix anywhere in the lesson.",
            "No derivation of multiplicativity or of the zero criterion.",
            "No warning that det(A+B) is not det A + det B.",
            "No link to eigenvalues, the transpose rule or linear systems.",
            "Each section repeats the placeholder sentence \"This section develops the idea and connects it to the surrounding linear algebra\".",
        ],
        "changes": [
            "Give the determinant as the unique alternating multilinear function with value one at the identity, then derive the row rules.",
            "Derive the k^n rule by applying the single-row rule n times and prove or cite multiplicativity by row reduction.",
            "Add numeric 2x2 and 3x3 computations, including an inverse.",
            "Add the counterexample det(A+B) != det A + det B.",
            "Connect the zero criterion to invertibility, the eigenvalue product and volume; remove the repeated placeholder sentence and align the three KP shard sections.",
        ],
        "generator_changes": [
            "Guard edge cases: 1x1 and 2x2 matrices, singular matrices, scalar multiples kA giving k^n det(A), and det(A+B) != det A + det B.",
            "Check integer arithmetic and answer keys for scaling, products and inverse determinants.",
            "Verify numeric answers are cleanly enterable in MathLive and explanations match the exact matrix entries.",
        ],
    },
    {
        "concept": "calc.limit.numeric",
        "label": "Estimate limits numerically",
        "domain": "calc1",
        "subdomain": "calculus.limits",
        "difficulty": "Starter",
        "grading": "numeric",
        "lesson": "data/lessons/teaching/calc.limit.numeric.md",
        "review": "",
        "generator": "internal/generator/calculus/generators.go:29 and internal/generator/calculus/variety_claims.go:840 (varietyWrap with limitNumericGen)",
        "provenance": "openstax",
        "evidence": [
            "No concept-specific review exists in docs/audit/reviews/ for this concept.",
            "The lesson is mapped in data/lessons/mapping.json to OpenStax Calculus Vol 1 section 2.2 (2-2-the-limit-of-a-function).",
            "The 3-KP shard sections are 2.2 The Limit of a Function, Intuitive Definition of a Limit and Definition; all three must match the lesson.",
        ],
        "changes": [
            "Verify the OpenStax adaptation and record the section citation and CC BY-NC-SA 4.0 attribution as required by docs/glossary-provenance.md.",
            "Check the table-of-values and graph examples for one-sided and two-sided limits, including the removable discontinuity example (x^2 - 4)/(x - 2).",
            "Verify the intuitive definition and epsilon-window definition against the three KP shard sections and remove any unverified wording.",
            "Check that every worked example, figure reference and practice prompt is accurate and aligns with the paired generated problems.",
        ],
        "generator_changes": [
            "Guard near-a table values where f(a) is undefined while the limit exists, one-sided disagreement, unbounded growth and absolute-value cases.",
            "Verify generated tables approach the stated L from both sides and never claim a limit from only one side.",
            "Verify numeric answers are cleanly enterable in MathLive and explanations match the generated table entries.",
        ],
    },
]



RUBRIC_A = [
    "Every definition states domain, ambient space and edge conditions",
    "Every theorem has complete hypotheses",
    "Reasoning and proofs have no hidden leaps or division by zero risk",
    "Worked examples are independently recomputed",
    "Counterexamples are valid",
    "Notation is defined before use and stays consistent",
    "Prerequisites are respected",
    "At least one genuine domain misconception is named and resolved",
    "Worked examples align with paired generated practice",
    "All 3-KP sections resolve to real matching lesson sections",
    "License lineage matches docs/glossary-provenance.md with no copy-paste",
    "Verification Note is complete in the PR",
]

RUBRIC_B = [
    "Answer key independently derived and checked against edge inputs",
    "Degenerate and boundary cases guarded",
    "Explanations dynamically match the generated instance",
    "Parameterization varies structure, signs or solution paths",
    "Repetitive and trivial degeneracies are filtered or bounded",
    "Difficulty tiers introduce real conceptual or algebraic complexity",
    "Generator fuzz tests pass without weakening assertions",
    "Pool diversity ratchet passes without weakening assertions",
    "Expected answer is cleanly enterable in MathLive on desktop and mobile",
    "Equivalent forms round-trip through grading/sympy_service.py",
    "GradeAnswer replay need is stated for production wrong-answer reports",
    "Verification Note is complete in the PR",
]

TICK = chr(96)


def md(value):
    return TICK + str(value) + TICK


def repo_blob(path):
    return "https://github.com/%s/blob/main/%s" % (REPO, path)


def kp_sections(concept):
    path = os.path.join(ROOT, "data", "lessons", "kp", concept + ".json")
    with open(path) as f:
        data = json.load(f)
    return [item.get("section") or item.get("label", "") for item in data]


def validate_pilot():
    for task in PILOT:
        for key in ("lesson", "review"):
            path = task.get(key) or ""
            if path and not os.path.isfile(os.path.join(ROOT, path)):
                raise FileNotFoundError(path)
        kp = os.path.join("data", "lessons", "kp", task["concept"] + ".json")
        if not os.path.isfile(os.path.join(ROOT, kp)):
            raise FileNotFoundError(kp)


def hub_link(hub_number, task, project_url):
    return "[#%d](../issues/%d) - [Project view filtered to %s](%s?filterQuery=domain%%3A%s)" % (
        hub_number, hub_number, md("domain:" + task["domain"]), project_url, task["domain"]
    )


def build_lesson_task_body(task, hub_number, problem_number, project_url):
    concept = task["concept"]
    lesson_url = repo_blob(task["lesson"])
    kp_path = "data/lessons/kp/%s.json" % concept
    review_line = (
        "Audit review: [docs/audit/reviews/%s.json](%s)" % (concept, repo_blob(task["review"]))
        if task["review"]
        else "Audit review: none yet; record Rubric A findings in the PR Verification Note"
    )
    lines = [
        "## Wave 1 lesson task",
        "",
        "Part of Mathua Domains Wave 1. The paired problem generator task must stay aligned with this lesson's notation, definitions and difficulty.",
        "",
        "### Concept ID",
        md(concept) + " - " + task["label"],
        "",
        "### Domain and subdomain",
        md(task["domain"]) + " / " + md(task["subdomain"]),
        "",
        "### Linked problem task",
        "[#%d](../issues/%d)" % (problem_number, problem_number),
        "",
        "### Domain hub",
        hub_link(hub_number, task, project_url),
        "",
        "### Section-level scope",
        "- Lesson file: [" + md(task["lesson"]) + "](" + lesson_url + ")",
        "- 3-KP shard: [" + md(kp_path) + "](" + repo_blob(kp_path) + ") - sections: " + ", ".join(md(s) for s in kp_sections(concept)),
        "- " + review_line,
        "- Grading type: " + md(task["grading"]),
        "",
        "**Audit findings to resolve**",
        "",
    ]
    lines += ["- " + item for item in task["evidence"]]
    lines += ["", "**Required changes**", ""]
    lines += ["- [ ] " + item for item in task["changes"]]
    lines += ["", "### Source and license plan", ""]
    options = [
        ("original", "Original work written for Mathua"),
        ("openstax", "Adapted from OpenStax (CC BY-NC-SA 4.0) with section citation"),
        ("algebrica", "Adapted from Algebrica (CC BY-NC 4.0) with section citation"),
    ]
    for key, label in options:
        lines.append("- [%s] %s" % ("x" if task["provenance"] == key else " ", label))
    lines += [
        "",
        "Record the exact source and license evidence in the PR. See " + md("docs/glossary-provenance.md") + ".",
        "",
        "### Rubric A acceptance",
        "",
    ]
    lines += ["- [ ] " + item for item in RUBRIC_A]
    lines += [
        "",
        "### Verification Note (required)",
        "- **How the math was checked:**",
        "- **Edge cases tested:**",
        "- **Provenance and license lineage:**",
        "- **Automated checks run:**",
    ]
    return "\n".join(lines) + "\n"


def build_problem_task_body(task, hub_number, lesson_number, project_url):
    concept = task["concept"]
    kp_path = "data/lessons/kp/%s.json" % concept
    review_line = (
        "Audit review: [docs/audit/reviews/%s.json](%s)" % (concept, repo_blob(task["review"]))
        if task["review"]
        else "Audit review: none yet; record Rubric B findings in the PR Verification Note"
    )
    grader_line = (
        "Verify the generated answer is cleanly enterable in MathLive on desktop and mobile, and verify equivalent symbolic forms round-trip through " + md("grading/sympy_service.py") + "."
        if task["grading"] == "symbolic"
        else "Verify the generated numeric answer is cleanly enterable in MathLive on desktop and mobile."
    )
    lines = [
        "## Wave 1 problem generator task",
        "",
        "Part of Mathua Domains Wave 1. Keep the generator, pool diversity and grading seam aligned with the paired lesson task.",
        "",
        "### Concept ID",
        md(concept) + " - " + task["label"],
        "",
        "### Domain and subdomain",
        md(task["domain"]) + " / " + md(task["subdomain"]),
        "",
        "### Linked lesson task",
        "[#%d](../issues/%d)" % (lesson_number, lesson_number),
        "",
        "### Domain hub",
        hub_link(hub_number, task, project_url),
        "",
        "### Generator scope",
        "- Generator registration: " + md(task["generator"]),
        "- Grading type: " + md(task["grading"]) + ". " + grader_line,
        "- Lesson: [" + md(task["lesson"]) + "](" + repo_blob(task["lesson"]) + ")",
        "- 3-KP shard: [" + md(kp_path) + "](" + repo_blob(kp_path) + ")",
        "- " + review_line,
        "",
        "**Audit findings the generator and explanation must cover**",
        "",
    ]
    lines += ["- " + item for item in task["evidence"]]
    lines += ["", "**Required changes**", ""]
    lines += ["- [ ] " + item for item in task["generator_changes"]]
    lines += ["", "### Rubric B acceptance", ""]
    lines += ["- [ ] " + item for item in RUBRIC_B]
    lines += [
        "",
        "### Verification Note (required)",
        "- **How the math and answer key were verified:**",
        "- **Edge cases tested:**",
        "- **MathLive and SymPy or numeric entry check:**",
        "- **GradeAnswer replay needed?:** No known production wrong-answer report targets this concept; update this line if one is linked.",
        "- **Automated checks run:**",
    ]
    return "\n".join(lines) + "\n"


def gh(args):
    result = subprocess.run(["gh"] + args, capture_output=True, text=True)
    if result.returncode != 0:
        raise RuntimeError("gh %s failed: %s" % (" ".join(args), result.stderr.strip()))
    return result.stdout.strip()


def write_temp_body(body):
    directory = "/tmp/opencode"
    os.makedirs(directory, exist_ok=True)
    fd, path = tempfile.mkstemp(prefix="mathua-domain-task-", suffix=".md", dir=directory)
    with os.fdopen(fd, "w") as f:
        f.write(body)
    return path


def list_issue_index(repo):
    api = FastGitHub(repo)
    index = {}
    for item in api.rest_pages("/repos/%s/issues" % repo):
        if "pull_request" in item:
            continue
        index[item["title"]] = {
            "number": item["number"],
            "node_id": item["node_id"],
            "state": item.get("state", "open"),
            "labels": {label["name"] for label in item.get("labels", [])},
        }
    return index

def ensure_issue(repo, index, title, labels, placeholder):
    if title in index:
        return index[title]["number"]
    path = write_temp_body(placeholder)
    try:
        out = gh([
            "issue", "create", "--repo", repo, "--title", title,
            "--body-file", path, "--label", ",".join(labels),
        ])
    finally:
        os.remove(path)
    number = int(out.rstrip("/").split("/")[-1])
    index[title] = {"number": number, "labels": set(labels)}
    return number


def update_issue(repo, index, title, labels, body):
    number = index[title]["number"]
    path = write_temp_body(body)
    try:
        gh(["issue", "edit", str(number), "--repo", repo, "--body-file", path])
    finally:
        os.remove(path)
    missing = [label for label in labels if label not in index[title]["labels"]]
    if missing:
        gh(["issue", "edit", str(number), "--repo", repo, "--add-label", ",".join(missing)])
        index[title]["labels"].update(missing)
    return number


def parse_project_url(project_url):
    match = re.match(r"https://github\.com/(?:orgs|users)/([^/]+)/projects/(\d+)/?$", project_url)
    if not match:
        raise ValueError("project URL must look like https://github.com/orgs/<owner>/projects/<number>")
    return match.group(1), int(match.group(2))


def project_context(owner, number):
    info = json.loads(gh(["project", "view", str(number), "--owner", owner, "--format", "json"]))
    fields = json.loads(gh(["project", "field-list", str(number), "--owner", owner, "--format", "json"]))["fields"]
    items = json.loads(gh(["project", "item-list", str(number), "--owner", owner, "--format", "json", "--limit", "2000"]))["items"]
    by_number = {}
    for item in items:
        content = item.get("content") or {}
        if content.get("number"):
            by_number[int(content["number"])] = item["id"]
    return info["id"], {field["name"]: field for field in fields}, by_number


def ensure_project_item(project_number, owner, repo, issue_number, by_number):
    if issue_number in by_number:
        return by_number[issue_number]
    url = "https://github.com/%s/issues/%d" % (repo, issue_number)
    out = json.loads(gh(["project", "item-add", str(project_number), "--owner", owner, "--url", url, "--format", "json"]))
    item_id = out.get("id") or (out.get("item") or {}).get("id")
    if not item_id:
        raise RuntimeError("project item-add returned no item id for issue #%d" % issue_number)
    by_number[issue_number] = item_id
    return item_id


def set_project_field(project_number, project_id, item_id, field, value):
    args = [
        "project", "item-edit", str(project_number),
        "--id", item_id, "--project-id", project_id,
        "--field-id", field["id"],
    ]
    options = field.get("options") or []
    if options:
        match = next((option for option in options if option["name"] == value), None)
        if match is None:
            raise ValueError("unknown option %r for project field %r" % (value, field["name"]))
        args += ["--single-select-option-id", match["id"]]
    else:
        args += ["--text", value]
    gh(args)


def apply_pilot(repo, owner, project_number, project_url):
    validate_pilot()
    index = list_issue_index(repo)
    hub_by_domain = {}
    hubs = gh(["issue", "list", "--repo", repo, "--state", "all", "--label", "kind:domain-hub", "--limit", "100", "--json", "number,title"])
    for item in json.loads(hubs or "[]"):
        prefix = "Mathua Domains: "
        if item["title"].startswith(prefix):
            hub_by_domain[item["title"][len(prefix):]] = item["number"]
    project_id, fields, by_number = project_context(owner, project_number)
    for task in PILOT:
        concept = task["concept"]
        domain = task["domain"]
        if domain not in hub_by_domain:
            raise RuntimeError("missing domain hub for " + domain)
        hub_number = hub_by_domain[domain]
        starter = task["difficulty"] == "Starter"
        lesson_labels = ["track:lesson", "domain:" + domain, "wave:1", "reward:contributor", "help wanted"]
        problem_labels = ["track:problems", "domain:" + domain, "wave:1", "reward:contributor", "help wanted"]
        if starter:
            lesson_labels.append("good first issue")
            problem_labels.append("good first issue")
        lesson_title = "[Lesson] " + concept
        problem_title = "[Problems] " + concept
        placeholder = "Seeded Wave 1 pilot task. Paired details are filled in by scripts/mathua_domains.py.\n"
        lesson_number = ensure_issue(repo, index, lesson_title, lesson_labels, placeholder)
        problem_number = ensure_issue(repo, index, problem_title, problem_labels, placeholder)
        update_issue(repo, index, lesson_title, lesson_labels, build_lesson_task_body(task, hub_number, problem_number, project_url))
        update_issue(repo, index, problem_title, problem_labels, build_problem_task_body(task, hub_number, lesson_number, project_url))
        for issue_number, track in ((lesson_number, "lesson"), (problem_number, "problems")):
            item_id = ensure_project_item(project_number, owner, repo, issue_number, by_number)
            values = [
                ("Domain", domain),
                ("Subdomain", task["subdomain"]),
                ("Track", track),
                ("Wave", "1"),
                ("Difficulty", task["difficulty"]),
                ("Review state", "Not reviewed"),
            ]
            for field_name, value in values:
                set_project_field(project_number, project_id, item_id, fields[field_name], value)
        print("seeded", lesson_title, "#%d" % lesson_number, "paired with #%d" % problem_number)



def load_lesson_sources():
    with open(os.path.join(ROOT, "data", "lessons", "lessons.json")) as f:
        return {item["concept_id"]: item["source"] for item in json.load(f)}


def load_lesson_mapping():
    with open(os.path.join(ROOT, "data", "lessons", "mapping.json")) as f:
        return json.load(f)


def generator_index():
    regs = defaultdict(list)
    base = os.path.join(ROOT, "internal", "generator")
    for dirpath, dirnames, filenames in os.walk(base):
        dirnames[:] = sorted(d for d in dirnames if d != "__pycache__")
        for name in sorted(filenames):
            if not name.endswith(".go") or name.endswith("_test.go"):
                continue
            path = os.path.join(dirpath, name)
            rel = os.path.relpath(path, ROOT)
            with open(path, errors="ignore") as f:
                for lineno, line in enumerate(f, 1):
                    for match in re.finditer(r'reg\.Register\("([^"]+)"', line):
                        regs[match.group(1)].append("%s:%d" % (rel, lineno))
    return regs


def dedupe_items(items):
    out = []
    for item in items:
        text = str(item or "").strip()
        if text and text not in out:
            out.append(text)
    return out


def build_wave1_tasks(domains, reviews):
    lessons = load_lesson_sources()
    mapping = load_lesson_mapping()
    generators = generator_index()
    pilot = {task["concept"]: task for task in PILOT}
    tasks = []
    for slug in sorted(WAVE1):
        for concept in sorted(domains[slug], key=lambda c: c.get("id", "")):
            cid = concept.get("id", "")
            if not cid:
                continue
            if cid in pilot:
                task = dict(pilot[cid])
                task["good_first"] = cid in ("prob.comb.birthday", "calc.limit.numeric")
                if not task.get("label"):
                    task["label"] = concept.get("label", "")
                tasks.append(task)
                continue
            source = lessons.get(cid)
            if not source:
                raise FileNotFoundError("lesson source missing for " + cid)
            lesson_path = "data/lessons/" + source
            kp_path = "data/lessons/kp/%s.json" % cid
            if not os.path.isfile(os.path.join(ROOT, kp_path)):
                raise FileNotFoundError(kp_path)
            review = reviews.get(cid)
            review_path = "docs/audit/reviews/%s.json" % cid if review else ""
            if review_path and not os.path.isfile(os.path.join(ROOT, review_path)):
                raise FileNotFoundError(review_path)
            grading = concept.get("grading_type", "numeric")
            band = (review or {}).get("band", "")
            prereq_count = len(concept.get("prerequisites") or [])
            avg_time = (concept.get("mastery_threshold") or {}).get("avg_time_seconds", 0) or 0
            if band == "proof" or grading in ("symbolic", "expression", "polynomial"):
                difficulty = "Advanced"
            elif prereq_count <= 1 and avg_time <= 30:
                difficulty = "Starter"
            else:
                difficulty = "Standard"
            mapped = mapping.get(cid, {})
            if mapped.get("source") == "openstax_calc":
                provenance = "openstax"
            elif source.startswith("algebrica/"):
                provenance = "algebrica"
            else:
                provenance = "original"
            if review:
                issues = dedupe_items(
                    list(review.get("deficiencies") or []) + list(review.get("mathematical_issues") or [])
                )
                evidence = issues[:8] or ["Human review verdict: %s." % review.get("human_verdict", "reviewed")]
                remediation = dedupe_items(review.get("remediation") or [])
                changes = remediation or [
                    "Rewrite the lesson and 3-KP shards against Rubric A to resolve every audit finding."
                ]
                band_note = "Audit band: %s; human verdict: %s." % (
                    band or "not stated",
                    review.get("human_verdict", "not stated"),
                )
                evidence = evidence + [band_note]
            else:
                kp_sections_list = kp_sections(cid)
                evidence = [
                    "No concept-specific depth review exists in docs/audit/reviews/ for this concept; record Rubric A findings in the PR Verification Note.",
                    "Lesson source: %s." % lesson_path,
                    "3-KP shard: %s with sections: %s." % (kp_path, ", ".join(kp_sections_list)),
                    "Grading type: %s." % grading,
                ]
                changes = [
                    "Read the lesson and its 3-KP shard against every Rubric A item and record each finding in the PR Verification Note.",
                    "Verify definitions, hypotheses, proofs, worked examples and counterexamples by hand.",
                    "Check provenance and license lineage against docs/glossary-provenance.md.",
                    "Align all three KP sections with the lesson and the paired problem generator.",
                ]
            paths = generators.get(cid, [])
            if paths:
                generator = ", ".join(paths)
            else:
                generator = (
                    "No explicit reg.Register entry found for %s in internal/generator/**/*.go; "
                    "locate the generator or add a registration before editing." % cid
                )
            if grading in ("symbolic", "expression", "polynomial"):
                seam = "Verify equivalent forms round-trip through grading/sympy_service.py and MathLive entry on desktop and mobile."
            else:
                seam = "Verify numeric or tuple answers are cleanly enterable in MathLive on desktop and mobile."
            generator_changes = [
                "Confirm the generator registration for `%s`, derive the answer key independently and check boundary inputs." % cid,
                "Guard degenerate cases and verify explanations match the generated instance.",
                seam,
                "Run the generator fuzz tests and pool diversity ratchets without weakening assertions.",
                "State whether GradeAnswer replay or repair is needed for any linked production wrong-answer report.",
            ]
            if review:
                generator_changes.append(
                    "Resolve audit findings that affect generated answers, explanations or grading fits."
                )
            tasks.append(
                {
                    "concept": cid,
                    "label": concept.get("label", ""),
                    "domain": slug,
                    "subdomain": concept.get("subdomain", ""),
                    "difficulty": difficulty,
                    "grading": grading,
                    "lesson": lesson_path,
                    "review": review_path,
                    "generator": generator,
                    "provenance": provenance,
                    "evidence": evidence,
                    "changes": changes,
                    "generator_changes": generator_changes,
                    "good_first": difficulty == "Starter" and not review and avg_time <= 15,
                }
            )
    return tasks


def validate_wave1(tasks):
    if len(tasks) != 480:
        raise ValueError("expected 480 Wave 1 tasks, found %d" % len(tasks))
    seen = set()
    for task in tasks:
        cid = task["concept"]
        if cid in seen:
            raise ValueError("duplicate Wave 1 task " + cid)
        seen.add(cid)
        for key in ("lesson", "review"):
            path = task.get(key) or ""
            if path and not os.path.isfile(os.path.join(ROOT, path)):
                raise FileNotFoundError(path)
        kp = os.path.join(ROOT, "data", "lessons", "kp", cid + ".json")
        if not os.path.isfile(kp):
            raise FileNotFoundError(kp)
        if task["provenance"] not in ("original", "openstax", "algebrica"):
            raise ValueError("bad provenance for " + cid)
        if task["difficulty"] not in ("Starter", "Standard", "Advanced"):
            raise ValueError("bad difficulty for " + cid)


def labels_for_task(task, track):
    labels = [
        "track:" + track,
        "domain:" + task["domain"],
        "wave:1",
        "reward:contributor",
        "help wanted",
    ]
    if task.get("good_first"):
        labels.append("good first issue")
    return labels


class FastGitHub:
    def __init__(self, repo):
        self.repo = repo
        self.token = subprocess.check_output(["gh", "auth", "token"], text=True).strip()
        self.api = "https://api.github.com"
        self.sleep_between = 0.2

    def _request(self, url, method="GET", payload=None):
        data = None
        headers = {
            "Authorization": "Bearer " + self.token,
            "Accept": "application/vnd.github+json",
            "User-Agent": "mathua-domains-seeder",
            "X-GitHub-Api-Version": "2022-11-28",
        }
        if payload is not None:
            data = json.dumps(payload).encode("utf-8")
            headers["Content-Type"] = "application/json"
        for attempt in range(8):
            req = urllib.request.Request(url, data=data, headers=headers, method=method)
            try:
                with urllib.request.urlopen(req, timeout=120) as resp:
                    body = resp.read().decode("utf-8")
                    return json.loads(body) if body else None
            except urllib.error.HTTPError as err:
                detail = err.read().decode("utf-8", errors="replace")[:500]
                if err.code in (403, 429, 502, 503):
                    retry_after = err.headers.get("Retry-After")
                    reset = err.headers.get("X-RateLimit-Reset")
                    wait = None
                    low = detail.lower()
                    if retry_after and retry_after.isdigit():
                        wait = int(retry_after)
                    elif "content creation" in low:
                        wait = 900
                    elif "secondary rate limit" in low:
                        wait = 60 + 15 * attempt
                    elif "rate limit" in low and reset and reset.isdigit():
                        wait = max(1, int(reset) - int(time.time()) + 5)
                    elif err.code == 403:
                        wait = min(15 * (attempt + 1), 60)
                    else:
                        wait = min(10 * (attempt + 1), 60)
                    if wait is not None and attempt < 7:
                        print("retry %s %s in %ds: %s" % (method, url.split("?")[0], wait, detail[:120]))
                        time.sleep(min(wait, 900))
                        continue
                raise RuntimeError("GitHub API %s %s failed: %s %s" % (method, url, err.code, detail))
            except urllib.error.URLError as err:
                if attempt < 7:
                    time.sleep(min(5 * (attempt + 1), 30))
                    continue
                raise RuntimeError("GitHub API %s %s failed: %s" % (method, url, err))
            except (http.client.IncompleteRead, OSError) as err:
                if attempt < 7:
                    print("retry %s %s after read error: %s" % (method, url.split("?")[0], str(err)[:120]))
                    time.sleep(min(5 * (attempt + 1), 30))
                    continue
                raise RuntimeError("GitHub API %s %s failed: %s" % (method, url, err))
        raise RuntimeError("GitHub API request failed after retries")

    def rest_get(self, path):
        return self._request(self.api + path)

    def rest_pages(self, path):
        sep = "&" if "?" in path else "?"
        page = 1
        while True:
            items = self.rest_get("%s%sper_page=100&page=%d" % (path, sep, page))
            if not items:
                return
            for item in items:
                yield item
            if len(items) < 100:
                return
            page += 1

    def graphql(self, query):
        result = self._request(self.api + "/graphql", method="POST", payload={"query": query})
        if result.get("errors"):
            raise RuntimeError("GraphQL errors: %s" % json.dumps(result["errors"])[:1000])
        return result.get("data") or {}


def gq(value):
    return json.dumps(str(value))


def chunks(items, size):
    for idx in range(0, len(items), size):
        yield items[idx : idx + size]


def issue_id_lookup(api):
    repo_info = api.rest_get("/repos/" + api.repo)
    labels = {}
    for item in api.rest_pages("/repos/%s/labels" % api.repo):
        labels[item["name"]] = item["node_id"]
    issues = {}
    for item in api.rest_pages("/repos/%s/issues" % api.repo):
        if "pull_request" in item:
            continue
        issues[item["title"]] = {
            "number": item["number"],
            "node_id": item["node_id"],
            "state": item.get("state", "open"),
            "labels": {label["name"] for label in item.get("labels", [])},
            "body": item.get("body") or "",
        }
    return repo_info["node_id"], labels, issues


def find_issue_by_title(api, title):
    for page in range(1, 11):
        items = api.rest_get(
            "/repos/%s/issues?state=all&sort=created&direction=desc&per_page=100&page=%d"
            % (api.repo, page)
        )
        if not items:
            return None
        for item in items:
            if item.get("title") == title and "pull_request" not in item:
                return item
        if len(items) < 100:
            return None
    return None


def create_issue_single_graphql(api, repo_node, title, label_ids, body):
    query = (
        "mutation { c0: createIssue(input:{repositoryId:%s, title:%s, body:%s, labelIds:[%s]}) { issue { id number } } }"
        % (
            gq(repo_node),
            gq(title),
            gq(body),
            ", ".join(gq(label_id) for label_id in label_ids),
        )
    )
    for attempt in range(6):
        data = api.graphql(query)
        issue = (data.get("c0") or {}).get("issue")
        if issue is not None:
            return {"number": issue["number"], "id": issue["id"], "created": True}
        existing = find_issue_by_title(api, title)
        if existing is not None:
            return {
                "number": existing["number"],
                "id": existing["node_id"],
                "created": False,
            }
        wait = 65 + attempt * 10
        print("createIssue returned null for %r; waiting %ds before retry" % (title, wait))
        time.sleep(wait)
    raise RuntimeError("createIssue returned null for %r after retries" % title)

def create_issue_rest(api, title, label_names, body):
    item = api._request(
        api.api + "/repos/%s/issues" % api.repo,
        method="POST",
        payload={"title": title, "body": body, "labels": label_names},
    )
    return item


def ensure_issues_graphql(api, repo_node, labels, issues, tasks, project_url, hub_by_domain):
    created_titles = set()

    def create_missing(track, title_for, label_for, final_body_for):
        missing = [task for task in tasks if title_for(task) not in issues]
        if not missing:
            return
        print("creating %d %s issues via REST" % (len(missing), track))
        for idx, task in enumerate(missing, 1):
            title = title_for(task)
            label_names = label_for(task)
            body = final_body_for(task)
            if body is None:
                body = "Seeded Wave 1 task. Details are filled in by scripts/mathua_domains.py.\n"
            item = create_issue_rest(api, title, label_names, body)
            issues[title] = {
                "number": item["number"],
                "node_id": item["node_id"],
                "state": item.get("state", "open"),
                "labels": {label["name"] for label in item.get("labels", [])},
                "body": body,
            }
            created_titles.add(title)
            print("created", title, "#%d" % item["number"])
            if idx % 20 == 0 or idx == len(missing):
                print("progress %s %d/%d" % (track, idx, len(missing)))
            time.sleep(1.8)

    def lesson_body(task):
        return None

    def problem_body(task):
        lesson_title = "[Lesson] " + task["concept"]
        lesson = issues.get(lesson_title)
        hub_number = hub_by_domain.get(task["domain"])
        if lesson is None or not hub_number:
            return None
        return build_problem_task_body(task, hub_number, lesson["number"], project_url)

    create_missing(
        "lesson",
        lambda t: "[Lesson] " + t["concept"],
        lambda t: labels_for_task(t, "lesson"),
        lesson_body,
    )
    create_missing(
        "problems",
        lambda t: "[Problems] " + t["concept"],
        lambda t: labels_for_task(t, "problems"),
        problem_body,
    )
    return created_titles


def update_issue_bodies_graphql(api, issues, tasks, hub_by_domain, project_url, label_map, skip_titles=None):
    skip_titles = skip_titles or set()
    updates = []
    for task in tasks:
        cid = task["concept"]
        lesson_title = "[Lesson] " + cid
        problem_title = "[Problems] " + cid
        lesson = issues[lesson_title]
        problem = issues[problem_title]
        hub_number = hub_by_domain.get(task["domain"])
        if not hub_number:
            raise RuntimeError("missing domain hub for " + task["domain"])
        if lesson_title not in skip_titles:
            lesson_body = build_lesson_task_body(task, hub_number, problem["number"], project_url)
            lesson_labels = labels_for_task(task, "lesson")
            if issues[lesson_title].get("body") != lesson_body or issues[lesson_title].get("labels") != set(lesson_labels):
                updates.append((lesson_title, lesson_body, lesson_labels))
        if problem_title not in skip_titles:
            problem_body = build_problem_task_body(task, hub_number, lesson["number"], project_url)
            problem_labels = labels_for_task(task, "problems")
            if issues[problem_title].get("body") != problem_body or issues[problem_title].get("labels") != set(problem_labels):
                updates.append((problem_title, problem_body, problem_labels))
    for batch in chunks(updates, 10):
        parts = []
        for idx, (title, body, label_names) in enumerate(batch):
            node_id = issues[title]["node_id"]
            label_ids = [label_map[name] for name in label_names]
            label_ids_str = ", ".join(gq(label_id) for label_id in label_ids)
            parts.append(
                "u%d: updateIssue(input:{id:%s, body:%s, labelIds:[%s]}) { issue { id number } }"
                % (idx, gq(node_id), gq(body), label_ids_str)
            )
        query = "mutation {\n" + "\n".join(parts) + "\n}"
        for attempt in range(6):
            try:
                data = api.graphql(query)
                missing = [idx for idx in range(len(batch)) if ((data.get("u%d" % idx) or {}).get("issue") is None)]
                if missing:
                    raise RuntimeError("updateIssue returned null for %d issues" % len(missing))
                break
            except RuntimeError as err:
                if attempt == 5:
                    raise
                wait = 65 + attempt * 10
                print("updateIssue failed (%s); waiting %ds before retry" % (str(err)[:160], wait))
                time.sleep(wait)
        for title, body, label_names in batch:
            issues[title]["labels"] = set(label_names)
            issues[title]["body"] = body
        print("updated bodies", len(batch), "issues")
        time.sleep(max(api.sleep_between, 8.5))

def sync_project_graphql(api, owner, project_number, project_id, fields, issues, tasks):
    def mutate(query, label):
        for attempt in range(6):
            try:
                return api.graphql(query)
            except RuntimeError as err:
                if attempt == 5:
                    raise
                wait = 65 + attempt * 10
                print("%s failed (%s); waiting %ds before retry" % (label, str(err)[:160], wait))
                time.sleep(wait)
    # Existing project items, including hubs, from the existing CLI context.
    _, _, existing_by_number = project_context(owner, project_number)
    by_number = dict(existing_by_number)
    to_add = []
    for task in tasks:
        for title in ("[Lesson] " + task["concept"], "[Problems] " + task["concept"]):
            number = issues[title]["number"]
            if number not in by_number:
                to_add.append((number, issues[title]["node_id"]))
    for batch in chunks(to_add, 20):
        parts = []
        for idx, (number, node_id) in enumerate(batch):
            parts.append(
                "a%d: addProjectV2ItemById(input:{projectId:%s, contentId:%s}) { item { id } }"
                % (idx, gq(project_id), gq(node_id))
            )
        data = mutate("mutation {\n" + "\n".join(parts) + "\n}", "addProjectV2ItemById")
        for idx, (number, node_id) in enumerate(batch):
            by_number[number] = data["a%d" % idx]["item"]["id"]
        print("added project items", len(batch))
        time.sleep(api.sleep_between)
    field_parts = []
    for task in tasks:
        for title, track in (("[Lesson] " + task["concept"], "lesson"), ("[Problems] " + task["concept"], "problems")):
            number = issues[title]["number"]
            item_id = by_number[number]
            values = [
                ("Domain", task["domain"]),
                ("Subdomain", task["subdomain"]),
                ("Track", track),
                ("Wave", "1"),
                ("Difficulty", task["difficulty"]),
                ("Review state", "Not reviewed"),
            ]
            for field_name, value in values:
                field = fields[field_name]
                if field.get("options"):
                    match = next((o for o in field["options"] if o["name"] == value), None)
                    if match is None:
                        raise ValueError("unknown option %r for field %r" % (value, field_name))
                    val = "{singleSelectOptionId:%s}" % gq(match["id"])
                else:
                    val = "{text:%s}" % gq(value)
                field_parts.append(
                    "f%d: updateProjectV2ItemFieldValue(input:{projectId:%s, itemId:%s, fieldId:%s, value:%s}) { projectV2Item { id } }"
                    % (len(field_parts), gq(project_id), gq(item_id), gq(field["id"]), val)
                )
    total = len(field_parts)
    done = 0
    for batch in chunks(field_parts, 25):
        data = mutate("mutation {\n" + "\n".join(batch) + "\n}", "updateProjectV2ItemFieldValue")
        done += len(batch)
        if done % 500 == 0 or done == total:
            print("updated project fields %d/%d" % (done, total))
        time.sleep(0.5)
    return by_number


def apply_wave1(repo, owner, project_number, project_url, domains, reviews):
    tasks = build_wave1_tasks(domains, reviews)
    validate_wave1(tasks)
    api = FastGitHub(repo)
    repo_node, label_map, issues = issue_id_lookup(api)
    hub_by_domain = {}
    prefix = "Mathua Domains: "
    for title, info in issues.items():
        if title.startswith(prefix):
            hub_by_domain[title[len(prefix) :]] = info["number"]
    created_titles = ensure_issues_graphql(api, repo_node, label_map, issues, tasks, project_url, hub_by_domain)
    update_issue_bodies_graphql(api, issues, tasks, hub_by_domain, project_url, label_map, created_titles)
    project_id, fields, _ = project_context(owner, project_number)
    by_number = sync_project_graphql(api, owner, project_number, project_id, fields, issues, tasks)
    task_map = {}
    for task in tasks:
        cid = task["concept"]
        lesson = issues["[Lesson] " + cid]
        problem = issues["[Problems] " + cid]
        task_map[cid] = {
            "lesson": lesson["number"],
            "lesson_state": lesson["state"],
            "lesson_labels": lesson["labels"],
            "problems": problem["number"],
            "problems_state": problem["state"],
            "problem_labels": problem["labels"],
        }
    apply_hubs(domains, reviews, project_url, repo, task_map)
    print("seeded wave1 tasks:", len(tasks), "paired issues:", len(tasks) * 2)
    return task_map


def main():
    parser = argparse.ArgumentParser(description="Build Mathua Domains hubs and Wave 1 tasks")
    parser.add_argument("--apply", action="store_true", help="Create labels, hubs and task issues")
    parser.add_argument("--seed-pilot", action="store_true", help="Seed the seven paired pilot tasks")
    parser.add_argument("--seed-wave1", action="store_true", help="Seed all 480 Wave 1 paired tasks and refresh hubs")
    parser.add_argument("--repo", default=REPO, help="GitHub repository owner/name")
    parser.add_argument(
        "--project-url",
        default=os.environ.get("MATHUA_DOMAINS_PROJECT_URL", ""),
        help="Mathua Domains Project URL",
    )
    parser.add_argument("--slug", help="Print one hub body and exit")
    args = parser.parse_args()
    domains = load_domains()
    reviews = load_reviews()
    project_url = args.project_url or "https://github.com/orgs/mathua-com/projects/PROJECT_NUMBER"

    if args.slug:
        if args.slug not in domains:
            print("unknown domain:", args.slug, file=sys.stderr)
            return 1
        print(build_hub_body(args.slug, domains[args.slug], reviews, project_url))
        return 0

    if not args.apply:
        total = sum(len(v) for v in domains.values())
        reviewed = sum(1 for v in domains.values() for c in v if c.get("id") in reviews)
        print("domains:", len(domains), "concepts:", total, "reviewed concepts:", reviewed)
        print("wave 1:", ", ".join(sorted(WAVE1)))
        for slug in sorted(domains):
            body = build_hub_body(slug, domains[slug], reviews, project_url)
            print("  %-30s %3d concepts  body %5d chars" % (slug, len(domains[slug]), len(body)))
        if args.seed_pilot:
            validate_pilot()
            print("pilot concepts:", len(PILOT), "paired tasks:", len(PILOT) * 2)
            for task in PILOT:
                print("  [Lesson] %s + [Problems] %s (%s / %s, %s, %s)" % (
                    task["concept"], task["concept"], task["domain"], task["subdomain"], task["difficulty"], task["grading"]
                ))
        if args.seed_wave1:
            tasks = build_wave1_tasks(domains, reviews)
            validate_wave1(tasks)
            by_domain = defaultdict(int)
            by_difficulty = defaultdict(int)
            good_first = 0
            for task in tasks:
                by_domain[task["domain"]] += 1
                by_difficulty[task["difficulty"]] += 1
                if task.get("good_first"):
                    good_first += 1
            print("wave1 concepts:", len(tasks), "paired tasks:", len(tasks) * 2)
            print("wave1 domains:", ", ".join("%s=%d" % (k, v) for k, v in sorted(by_domain.items())))
            print("wave1 difficulty:", ", ".join("%s=%d" % (k, v) for k, v in sorted(by_difficulty.items())))
            print("wave1 good first concepts:", good_first)
        print("dry run only; pass --apply --seed-pilot or --apply --seed-wave1 to create labels, hubs and tasks")
        return 0

    if not args.project_url:
        print("--project-url is required with --apply", file=sys.stderr)
        return 1
    apply_labels(domains, args.repo)
    owner, number = parse_project_url(project_url)
    if args.seed_wave1:
        apply_wave1(args.repo, owner, number, project_url, domains, reviews)
    else:
        apply_hubs(domains, reviews, project_url, args.repo)
        if args.seed_pilot:
            apply_pilot(args.repo, owner, number, project_url)
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
