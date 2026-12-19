# Mathua Plus provenance and content boundaries

Status: internal provenance review updated 2026-12-19. This is not legal
clearance. External counsel approval remains pending.

## The boundary that matters

Mathua Plus is a set of new capabilities, not a relicensing of the lesson
corpus. The paid features do not display or reproduce the adapted lesson prose,
the question bank or the answer keys.

| Plus surface | Lesson prose | Question text | Answer keys | Concept labels and DAG | Learner data | New original content | Third-party reproduction |
|---|---|---|---|---|---|---|---|
| Reasoning Lab | no | no | no | yes | attempts | 150 exercises | none |
| Readiness and Retention | no | no | no | yes | mastery, review, map, plan | reports derived from learner data | none |
| Course Mapper | no | no | no | yes | uploaded document, corrections, diagnostic, plan | extraction and mapping output | the learner's own upload, processed privately |

This is the defensible commercial boundary available without relicensing the
NC corpus. It does not decide whether the free NC corpus may coexist with paid
features. That is a counsel question, listed below.

## Existing content and its terms

### Algebrica

Vendored lesson content and diagrams are from Algebrica by Antonio Lupetti under
CC BY-NC 4.0. `data/diagrams/meta.json` is the authoritative list. The licence
is non-commercial and is not covered by Mathua's MIT licence.

The register records 239 Algebrica-derived lesson files. 108 of them lack an
attribution header. Attribution must be restored where the source relationship
is established, or the content replaced. Textual similarity alone is not proof
of copying, and a missing header is not proof of original authorship.

### OpenStax

Lesson content is adapted from Prealgebra, Precalculus 2e and Calculus Volume 1
under CC BY-NC-SA 4.0. The NonCommercial term reaches Mathua's offering. The
ShareAlike term keeps adapted lessons under CC BY-NC-SA 4.0. Each book also
states that it may not be used to train large language models without prior
written permission. No ingest script is run as part of Plus.

### ORCCA

Forty-seven lessons are adapted under CC BY 4.0. The required page-view
attribution is rendered by `components/LessonCredits.tsx` under `/study` and
`/learn`. That obligation is independent of Plus.

### Footer images

Nine prints were removed on 2026-11-28. They had no established author or
licence. The footer now uses theme tokens and ships no photograph. The removed
files are preserved outside the repository for the owner, not redistributed by
the application. `THIRD_PARTY_NOTICES.md` records the removal.

### Reasoning Lab

The 150 exercises are original. Each records the classical result it is built
on, not a copied passage. The catalogue validation checks concept and knowledge
point alignment, dependency soundness and answer-key uniqueness. An independent
human editorial review is still required before launch.

## Authorship evidence process

The existing corpus needs a durable register with one row per lesson file:

| Field | Meaning |
|---|---|
| `path` | lesson file |
| `category` | original human, AI-assisted original, adapted third-party, imported third-party, unknown |
| `source_title` | book, site or repository |
| `source_url` | canonical source |
| `author` | named author or organisation |
| `licence` | exact licence and version |
| `evidence` | commit, ingest script, diff, permission email or other durable link |
| `status` | verified, unresolved, removed |

Rules:

- Missing attribution is not evidence of originality.
- An AI-assisted file is not "original human authored".
- An adapted file keeps the source licence and attribution.
- An imported file needs a redistribution right, not only a right to read.
- Unknown is a status, not a guess.

This work package does not rewrite the 2,538 lesson files. It records the
process and isolates the unresolved set. A bulk relicensing claim would be
false.

## Algebrica reconciliation

1. Generate the list of the 239 files from the register.
2. Match each file to an Algebrica source page and record the URL.
3. For the 108 files without a header, restore the attribution header where the
   source is established.
4. Where the source cannot be established, either replace the lesson with
   original material or mark it unresolved and exclude it from any commercial
   surface.
5. Do not infer authorship from wording alone.
6. Keep the diff and the source URL in the evidence register.

No file was reattributed in this change set. The reconciliation is a content
task that needs the source list and human review, not a code change.

## Plus content rule

A paid surface must not render an Algebrica or OpenStax lesson body, a copied
exercise or an answer key. Concept labels and prerequisite edges are identifiers
and relationships, not creative prose. A report computed from a learner's own
activity is derived from that learner's data, not a reproduction of the book.

If a future Plus feature wants to show lesson prose, it needs a separate
provenance review and probably a permission. Do not assume the Plus boundary
covers it.

## Counsel-ready questions

1. Can the free CC BY-NC corpus coexist with paid independently authored
   features on the same site?
2. Does a paid report derived from learner activity on NC material count as a
   commercial use of the NC material?
3. What attribution and ShareAlike obligations apply to adapted OpenStax
   lessons that remain free?
4. Does the OpenStax no-LLM clause affect deterministic extraction or a future
   model-assisted feature?
5. What does Algebrica's CC BY-NC 4.0 require for the 108 files without a
   header?
6. What rights does Mathua hold in third-party lesson material that predates
   this register?
7. Does processing a learner-uploaded syllabus create a licence or a copyright
   obligation for Mathua?
8. What retention period and deletion evidence are appropriate for uploaded
   documents and contributor records?
9. What terms of service, refund policy and privacy notice are required before
   charging?
10. Does keeping a contributor record after account deletion conflict with the
    privacy notice or a deletion right?

## External approvals

- Legal counsel review of the above.
- Permission or replacement decision for the 108 Algebrica files.
- Permission or replacement decision for any lesson content used commercially.
- Editorial sign-off for Reasoning Lab.
- Product-owner approval of the contributor qualification policy.

No approval is claimed by this document.
