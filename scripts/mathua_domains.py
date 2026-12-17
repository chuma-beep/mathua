#!/usr/bin/env python3
"""Build and apply Mathua Domains hubs and Wave 1 pilot task issues.

The script reads data/concepts/*.json and docs/audit/reviews/*.json. It is a
dry run by default. With --apply it creates missing labels and creates or
updates one hub issue per subject domain. With --seed-pilot it also creates or
updates the paired lesson and problem tasks for the seven pilot concepts and
sets their Project fields. Enrichment is excluded because it is not a subject
domain with lessons and generators.

Usage:
  python3 scripts/mathua_domains.py --seed-pilot
  python3 scripts/mathua_domains.py --apply --seed-pilot --project-url https://github.com/orgs/mathua-com/projects/1
"""
from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
import tempfile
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


def build_hub_body(slug, concepts, reviews, project_url):
    filtered = project_url + "?filterQuery=" + "domain%3A" + slug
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
        "**Scorecard:** %d concepts across %d subdomains."
        % (len(concepts), len({c.get("subdomain", "") or "unassigned" for c in concepts})),
        "",
        "Tasks are grouped by `subdomain`. Paired `track:lesson` and `track:problems` issues link to each other.",
        "",
    ]
    groups = defaultdict(list)
    for concept in concepts:
        groups[concept.get("subdomain", "") or "unassigned"].append(concept)
    for subdomain in sorted(groups):
        rows = groups[subdomain]
        lines += [
            "### `%s` (%d concepts)" % (subdomain, len(rows)),
            "",
            "| Concept | Label | Depth issues | Human verdict |",
            "| --- | --- | --- | --- |",
        ]
        for concept in sorted(rows, key=lambda c: c.get("id", "")):
            cid = concept.get("id", "")
            review = reviews.get(cid, {})
            issues = len(review.get("mathematical_issues", []))
            verdict = review.get("human_verdict", "not reviewed")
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


def apply_hubs(domains, reviews, project_url, repo):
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
        body = build_hub_body(slug, domains[slug], reviews, project_url)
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
    return "[#%d](../../issues/%d) - [Project view filtered to %s](%s?filterQuery=domain%%3A%s)" % (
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
        "## Wave 1 pilot: lesson task",
        "",
        "Part of the Mathua Domains Wave 1 pilot. The paired problem generator task must stay aligned with this lesson's notation, definitions and difficulty.",
        "",
        "### Concept ID",
        md(concept) + " - " + task["label"],
        "",
        "### Domain and subdomain",
        md(task["domain"]) + " / " + md(task["subdomain"]),
        "",
        "### Linked problem task",
        "#%d" % problem_number,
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
        "## Wave 1 pilot: problem generator task",
        "",
        "Part of the Mathua Domains Wave 1 pilot. Keep the generator, pool diversity and grading seam aligned with the paired lesson task.",
        "",
        "### Concept ID",
        md(concept) + " - " + task["label"],
        "",
        "### Domain and subdomain",
        md(task["domain"]) + " / " + md(task["subdomain"]),
        "",
        "### Linked lesson task",
        "#%d" % lesson_number,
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
    out = gh(["issue", "list", "--repo", repo, "--state", "all", "--limit", "1000", "--json", "number,title,labels"])
    index = {}
    for item in json.loads(out or "[]"):
        index[item["title"]] = {
            "number": item["number"],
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



def main():
    parser = argparse.ArgumentParser(description="Build Mathua Domains hub issues and Wave 1 pilot tasks")
    parser.add_argument("--apply", action="store_true", help="Create labels, hubs and pilot tasks")
    parser.add_argument("--seed-pilot", action="store_true", help="Seed the paired Wave 1 pilot lesson and problem tasks")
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
                print("  [Lesson] %s + [Problems] %s (%s / %s, %s, %s)" % (task["concept"], task["concept"], task["domain"], task["subdomain"], task["difficulty"], task["grading"]))
        print("dry run only; pass --apply --seed-pilot to create labels, hubs and pilot tasks")
        return 0

    if not args.project_url:
        print("--project-url is required with --apply", file=sys.stderr)
        return 1
    apply_labels(domains, args.repo)
    apply_hubs(domains, reviews, project_url, args.repo)
    if args.seed_pilot:
        owner, number = parse_project_url(project_url)
        apply_pilot(args.repo, owner, number, project_url)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
