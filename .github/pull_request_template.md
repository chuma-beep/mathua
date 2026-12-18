## Mathua Domains Checklist

- Domain / Subdomain:
- Linked Issue(s):
- Track: [ ] `track:lesson`  [ ] `track:problems`  [ ] `track:graph`

### Verification Note (Required - no unverified AI-generated math)

- **How I verified the math and edge cases:**
- **Provenance (lessons only):** [ ] Original  [ ] OpenStax (CC BY-NC-SA 4.0)  [ ] Algebrica (CC BY-NC 4.0). Citation:
- **MathLive & SymPy check (generators only):** [ ] Answer cleanly enterable in MathLive  [ ] Equivalent forms verified in `grading/sympy_service.py`  [ ] `GradeAnswer` replay needed? (Yes/No - concept IDs:)
- **Automated checks run:** (paste commands and pass status)

### Rubric Checklist

- [ ] Rubric A: definitions, hypotheses, proofs, worked examples and 3-KP alignment checked (lessons)
- [ ] Rubric B: answer key, edge cases, MathLive and SymPy seam checked (generators)
- [ ] Rubric C: quantifier discipline and edge-case hypotheses checked (proof-heavy domains)

### Automated Gates

- [ ] `go run scripts/validate_graph.go`
- [ ] `python3 scripts/audit_lessons.py`
- [ ] `python3 scripts/audit_depth.py --check`
- [ ] `GODEBUG=randseednop=0 go test ./internal/generator/... -run TestFuzz -count 100`
- [ ] `GODEBUG=randseednop=0 go test ./internal/generator/ -run 'TestEasyPoolsDiscriminate|TestDeepPoolsAreDeepEnough' -count=1`
- [ ] `pytest grading/tests/` (when grading or symbolic answers change)
- [ ] `go test ./...`

### Reviewer Sign-Off

- [ ] Rubric A (Lesson & 3-KP) / Rubric B (Generator & Seam) / Rubric C (Proofs) verified
- Reviewed by: `@handle`. Checked: (math / pedagogy / generator edge cases / grading seam)
- Proof-heavy PRs need two independent math reviewers and one maintainer merge.
