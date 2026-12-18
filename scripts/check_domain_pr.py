#!/usr/bin/env python3
"""Validate Mathua Domains pull requests against the review workflow rules.

The check is activated for PRs that carry a track label or include the
Mathua Domains Checklist section. It verifies the linked issue, track selection,
Verification Note fields, rubric checklist and review label. With
--apply-labels the script adds the missing track and initial review labels
through the GitHub REST API before validating the updated label set.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import urllib.error
import urllib.request

TRACK_LABELS = {
    "lesson": "track:lesson",
    "problems": "track:problems",
    "graph": "track:graph",
}
REVIEW_LABELS = ("needs-math-review", "needs-code-review", "peer-reviewed")


def section(body, heading):
    pattern = re.compile(r"^" + re.escape(heading) + r"(?!\w)[^\n]*$", re.MULTILINE)
    match = pattern.search(body or "")
    if not match:
        return ""
    start = match.end()
    next_heading = re.search(r"^#{2,3}\s+", body[start:], re.MULTILINE)
    end = start + next_heading.start() if next_heading else len(body)
    return body[start:end]


def field_value(text, label):
    for line in text.splitlines():
        clean = line.strip()
        if label.lower() in clean.lower():
            return re.sub(r"^.*?:\s*", "", clean, count=1).strip().strip("*").strip()
    return ""


def checked_tracks(body):
    checklist = section(body, "## Mathua Domains Checklist")
    tracks = []
    for track, label in TRACK_LABELS.items():
        if re.search(r"\[\s*[xX]\s*\]\s*`?" + re.escape(label) + r"`?", checklist):
            tracks.append(track)
    if not tracks:
        for track, label in TRACK_LABELS.items():
            if re.search(r"\[\s*[xX]\s*\]\s*`?" + re.escape(label) + r"`?", body or ""):
                tracks.append(track)
    return tracks


def is_domain_pr(body, labels):
    return bool(
        "## Mathua Domains Checklist" in (body or "")
        or any(label in TRACK_LABELS.values() for label in labels)
    )


def validate(body, labels):
    errors = []
    body = body or ""
    labels = set(labels or [])
    linked = re.findall(r"#\d+|https://github\.com/[^/\s]+/[^/\s]+/issues/\d+", body)
    if not linked:
        errors.append("link at least one Mathua Domains issue in Linked Issue(s)")
    tracks = checked_tracks(body)
    if not tracks:
        errors.append("check at least one track box: track:lesson, track:problems or track:graph")
    for track in tracks:
        label = TRACK_LABELS[track]
        if label not in labels:
            errors.append("add the %s label for the checked track" % label)
    if not any(label in labels for label in TRACK_LABELS.values()):
        errors.append("add a track:* label (track:lesson, track:problems or track:graph)")
    note = section(body, "### Verification Note")
    if not note:
        errors.append("include the Verification Note section")
    else:
        how = field_value(note, "How I verified")
        if not how:
            errors.append("fill in How I verified the math and edge cases in the Verification Note")
        if "lesson" in tracks:
            prov = field_value(note, "Provenance")
            if not re.search(r"\[\s*[xX]\s*\]\s*(Original|OpenStax|Algebrica)", prov):
                errors.append("check one provenance option in the Verification Note for a lesson PR")
            elif re.search(r"\[\s*[xX]\s*\]\s*(OpenStax|Algebrica)", prov):
                cit = re.search(r"Citation:\s*(\S.*)", prov)
                if not cit or not cit.group(1).strip().strip("-"):
                    errors.append("add the source citation for the checked license option")
        if "problems" in tracks:
            live = field_value(note, "MathLive")
            if len(re.findall(r"\[\s*[xX]\s*\]", live)) < 2:
                errors.append("check the MathLive enterability and SymPy equivalence boxes for a generator PR")
            replay_line = next((line for line in note.splitlines() if "GradeAnswer" in line), "")
            if not replay_line:
                errors.append("state Yes or No for GradeAnswer replay needed in the Verification Note")
            elif "Yes/No" in replay_line:
                errors.append("replace the Yes/No placeholder for GradeAnswer replay needed in the Verification Note")
            elif not re.search(r"\b(Yes|No)\b", replay_line, re.IGNORECASE):
                errors.append("state Yes or No for GradeAnswer replay needed in the Verification Note")
        auto = field_value(note, "Automated checks run")
        if not auto:
            errors.append("fill in Automated checks run in the Verification Note")
    rubric = section(body, "### Rubric Checklist")
    if not rubric:
        errors.append("include the Rubric Checklist section")
    else:
        if "lesson" in tracks and not re.search(r"\[\s*[xX]\s*\]\s*Rubric A\b", rubric):
            errors.append("check Rubric A in the Rubric Checklist for a lesson PR")
        if "problems" in tracks and not re.search(r"\[\s*[xX]\s*\]\s*Rubric B\b", rubric):
            errors.append("check Rubric B in the Rubric Checklist for a generator PR")
        if "graph" in tracks and not re.search(r"\[\s*[xX]\s*\]\s*Rubric", rubric):
            errors.append("check the relevant rubric in the Rubric Checklist for a graph PR")
    if not any(label in labels for label in REVIEW_LABELS):
        errors.append("add a review label: needs-math-review, needs-code-review or peer-reviewed")
    return errors


def add_labels(repo, number, labels, token):
    url = "https://api.github.com/repos/%s/issues/%d/labels" % (repo, number)
    payload = json.dumps({"labels": labels}).encode("utf-8")
    request = urllib.request.Request(
        url,
        data=payload,
        method="POST",
        headers={
            "Authorization": "Bearer " + token,
            "Accept": "application/vnd.github+json",
            "Content-Type": "application/json",
            "User-Agent": "mathua-domain-pr-check",
            "X-GitHub-Api-Version": "2022-11-28",
        },
    )
    try:
        with urllib.request.urlopen(request, timeout=30) as resp:
            resp.read()
    except urllib.error.HTTPError as err:
        detail = err.read().decode("utf-8", errors="replace")[:500]
        raise RuntimeError("adding labels failed: %s %s" % (err.code, detail))


def main():
    parser = argparse.ArgumentParser(description="Validate a Mathua Domains pull request body and labels")
    parser.add_argument("--event", required=True, help="path to the GitHub pull_request event JSON")
    parser.add_argument("--apply-labels", action="store_true", help="add missing track and initial review labels")
    parser.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", ""))
    parser.add_argument("--token", default=os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN") or "")
    parser.add_argument("--body-file", help="validate this body offline instead of an event")
    parser.add_argument("--labels", default="", help="comma-separated labels for offline validation")
    args = parser.parse_args()
    if args.body_file:
        body = open(args.body_file).read()
        labels = [item.strip() for item in args.labels.split(",") if item.strip()]
        errors = validate(body, labels)
        if errors:
            for error in errors:
                print("error:", error)
            return 1
        print("Mathua Domains PR check passed")
        return 0
    with open(args.event) as f:
        event = json.load(f)
    pr = event.get("pull_request") or {}
    body = pr.get("body") or ""
    labels = [item.get("name", "") for item in pr.get("labels") or []]
    if not is_domain_pr(body, labels):
        print("not a Mathua Domains PR; skipping")
        return 0
    if args.apply_labels:
        tracks = checked_tracks(body)
        to_add = [TRACK_LABELS[t] for t in tracks if TRACK_LABELS[t] not in labels]
        if not any(label in labels for label in REVIEW_LABELS):
            if "problems" in tracks and "lesson" not in tracks:
                to_add.append("needs-code-review")
            elif "lesson" in tracks or "graph" in tracks:
                to_add.append("needs-math-review")
            elif "problems" in tracks:
                to_add.append("needs-code-review")
        if to_add:
            if not args.repo or not args.token:
                raise RuntimeError("--repo and token are required with --apply-labels")
            label_error = None
            try:
                add_labels(args.repo, int(pr["number"]), to_add, args.token)
                labels = labels + to_add
                print("added labels:", ", ".join(to_add))
            except RuntimeError as err:
                label_error = str(err)
    else:
        label_error = None
    errors = validate(body, labels)
    if label_error:
        errors.append("could not add labels: %s" % label_error)
    if errors:
        for error in errors:
            print("error:", error)
        return 1
    print("Mathua Domains PR check passed")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
