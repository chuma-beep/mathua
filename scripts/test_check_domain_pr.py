import importlib.util
import pathlib
import unittest

MODULE_PATH = pathlib.Path(__file__).with_name("check_domain_pr.py")
SPEC = importlib.util.spec_from_file_location("check_domain_pr", MODULE_PATH)
CHECK = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CHECK)

VALID = """## Mathua Domains Checklist

- Domain / Subdomain: real_analysis / real_analysis.order
- Linked Issue(s): #516
- Track: [x] `track:lesson`  [ ] `track:problems`  [ ] `track:graph`

### Verification Note (Required - no unverified AI-generated math)

- **How I verified the math and edge cases:** checked by hand against worked examples
- **Provenance (lessons only):** [x] Original  [ ] OpenStax (CC BY-NC-SA 4.0)  [ ] Algebrica (CC BY-NC 4.0). Citation:
- **MathLive & SymPy check (generators only):** [ ] Answer cleanly enterable in MathLive  [ ] Equivalent forms verified in `grading/sympy_service.py`  [ ] `GradeAnswer` replay needed? (Yes/No - concept IDs:)
- **Automated checks run:** `go test ./...`

### Rubric Checklist

- [x] Rubric A: definitions, hypotheses, proofs, examples and 3-KP alignment checked
- [ ] Rubric B: answer key, edge cases, MathLive and SymPy seam checked
- [ ] Rubric C: quantifier discipline and edge-case hypotheses checked
"""


class DomainPRCheckTest(unittest.TestCase):
    def test_valid_lesson_pr_passes(self):
        self.assertEqual(CHECK.validate(VALID, ["track:lesson", "needs-math-review"]), [])

    def test_missing_linked_issue_and_track_label_fail(self):
        body = VALID.replace("#516", "")
        errors = CHECK.validate(body, ["needs-math-review"])
        self.assertTrue(any("issue" in e for e in errors), errors)
        self.assertTrue(any("track:lesson" in e for e in errors), errors)

    def test_missing_verification_note_and_rubric_fail(self):
        body = VALID.replace("checked by hand against worked examples", "")
        body = body.replace("- [x] Rubric A", "- [ ] Rubric A")
        errors = CHECK.validate(body, ["track:lesson", "needs-math-review"])
        self.assertTrue(any("How I verified" in e for e in errors), errors)
        self.assertTrue(any("Rubric A" in e for e in errors), errors)

    def test_problem_pr_requires_generator_checks(self):
        body = VALID.replace("`track:lesson`", "`track:problems`").replace("Rubric A", "Rubric B")
        errors = CHECK.validate(body, ["track:problems", "needs-code-review"])
        self.assertTrue(any("MathLive" in e for e in errors), errors)
        self.assertTrue(any("GradeAnswer" in e for e in errors), errors)

    def test_non_domain_pr_skips(self):
        self.assertFalse(CHECK.is_domain_pr("Regular PR", []))
        self.assertTrue(CHECK.is_domain_pr(VALID, []))

    def test_valid_problem_pr_passes(self):
        body = (
            VALID.replace("`track:lesson`", "`track:problems`")
            .replace("Rubric A", "Rubric B")
            .replace(
                "[ ] Answer cleanly enterable in MathLive  [ ] Equivalent forms verified in `grading/sympy_service.py`",
                "[x] Answer cleanly enterable in MathLive  [x] Equivalent forms verified in `grading/sympy_service.py`",
            )
            .replace("(Yes/No - concept IDs:)", "- No")
        )
        self.assertEqual(CHECK.validate(body, ["track:problems", "needs-code-review"]), [])

    def test_problem_pr_rejects_yes_no_placeholder(self):
        body = (
            VALID.replace("`track:lesson`", "`track:problems`")
            .replace("Rubric A", "Rubric B")
            .replace(
                "[ ] Answer cleanly enterable in MathLive  [ ] Equivalent forms verified in `grading/sympy_service.py`",
                "[x] Answer cleanly enterable in MathLive  [x] Equivalent forms verified in `grading/sympy_service.py`",
            )
        )
        errors = CHECK.validate(body, ["track:problems", "needs-code-review"])
        self.assertTrue(any("Yes/No placeholder" in e for e in errors), errors)


if __name__ == "__main__":
    unittest.main()
