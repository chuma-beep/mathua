#!/usr/bin/env python3
"""Build and apply the Domain Overhauls GitHub issue hubs.

The script reads data/concepts/*.json and docs/audit/reviews/*.json. It is a
dry run by default. With --apply it creates missing labels and creates or
updates one hub issue per subject domain. Enrichment is excluded because it is
not a subject domain with lessons and generators.

Usage:
  python3 scripts/domain_overhauls.py
  python3 scripts/domain_overhauls.py --apply --project-url https://github.com/users/chuma-beep/projects/1
"""
from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
from collections import defaultdict

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CONCEPTS_DIR = os.path.join(ROOT, "data", "concepts")
REVIEWS_DIR = os.path.join(ROOT, "docs", "audit", "reviews")
REPO = "chuma-beep/mathua"
WAVE1 = {"probability_theory", "linear_algebra", "calc1", "real_analysis"}

LABELS = {
    "kind:domain-hub": ("6e7781", "Generated domain hub issue"),
    "track:lesson": ("1f883d", "Lesson prose, worked examples and 3-KP shards"),
    "track:problems": ("0969da", "Go generators, fuzz tests and grading seams"),
    "track:graph": ("8250df", "Prerequisites, grading types and lesson mappings"),
    "track:audit": ("bf8700", "Audit untouched concepts"),
    "wave:1": ("d97706", "Wave 1 overhaul domain"),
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
        "**Project board:** [Domain Overhauls filtered to `domain:%s`](%s)" % (slug, filtered),
        "**Rubric and review workflow:** [docs/domain-overhauls.md](../blob/main/docs/domain-overhauls.md)",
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
        "`docs/domain-overhauls.md` Section 7 hold and the scorecard is updated.",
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
        title = "Domain overhaul: " + slug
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


def main():
    parser = argparse.ArgumentParser(description="Build Domain Overhauls hub issues")
    parser.add_argument("--apply", action="store_true", help="Create labels and hub issues")
    parser.add_argument("--repo", default=REPO, help="GitHub repository owner/name")
    parser.add_argument(
        "--project-url",
        default=os.environ.get("DOMAIN_OVERHAULS_PROJECT_URL", ""),
        help="Domain Overhauls Project URL",
    )
    parser.add_argument("--slug", help="Print one hub body and exit")
    args = parser.parse_args()
    domains = load_domains()
    reviews = load_reviews()
    project_url = args.project_url or "https://github.com/users/chuma-beep/projects/PROJECT_NUMBER"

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
        print("dry run only; pass --apply to create labels and hub issues")
        return 0

    if not args.project_url:
        print("--project-url is required with --apply", file=sys.stderr)
        return 1
    apply_labels(domains, args.repo)
    apply_hubs(domains, reviews, project_url, args.repo)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
