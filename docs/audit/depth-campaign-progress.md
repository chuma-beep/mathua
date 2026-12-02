# Academic depth campaign: progress checkpoint

Branch `feat/academic-depth-m1`. Everything uncommitted. This file is the durable record
if a session is interrupted mid-campaign; the authoritative verdicts always come from
`python3 scripts/audit_depth.py`, not from this prose.

## Method

A concept inherits a band from `scripts/audit_depth.py`:
`foundations` (arithmetic, fractions, prealgebra), `proof` (topology, real analysis,
abstract algebra) or `procedural` (everything else). Each band needs different
structures, and scoring a lesson against the wrong band reports false gaps.

- foundations: worked example, an orienting introduction of at least 30 words before the
  first heading, aligned practice, and a named misconception.
- procedural: worked example, aligned practice, and a derivation or a theorem.
- proof: theorem, proof, worked example and a counterexample.

Lessons are found through `data/lessons/lessons.json`; there is no directory glob that
gives the same mapping. Several concepts share one lesson (the Algebrica survey files),
so a shared file is improved once and serves every concept mapped to it.

## Completed domains

| Domain | Band | Start | Now | Notes |
|---|---|---|---|---|
| arithmetic | procedural | 112 thin, 1 strong | 120 strong | 73 files; shared Algebrica powers/radicals/absolute-value files improved once |
| optimization | procedural | 194 thin, 2 strong, 4 adequate | 200 strong | ten batches; consistent knapsack, integer-program and control instances |
| topology | proof | 115 thin, 2 adequate, 5 strong | 122 strong | six false or muddled claims replaced (Stone-Cech, RP^2 Betti numbers, Euler multiplicativity, handle count, boundary, two counterexamples) |
| real analysis | proof | 113 thin, 3 adequate, 4 strong | 120 strong | five `calc.*` concepts belong to this domain through the DAG, not the id prefix |
| abstract algebra | proof | 112 thin, 4 adequate, 4 strong | 120 strong | seven shared Algebrica files served ten concepts |
| trigonometry | proof | 120 thin | 120 strong | seven shared Algebrica files served fourteen concepts |
| prealgebra | foundations | 103 thin, 10 adequate, 7 strong | 120 strong | first pass used the proof rubric by mistake; the band check is now the opening step |
| geometry | procedural | 98 thin, 22 adequate | 120 strong | theorem or derivation plus a worked example per concept; one untidy check sentence in the similar-area example was rewritten |
| complex numbers | procedural | 97 thin, 19 adequate, 2 strong | 121 strong | nine batches; six drafting defects caught before running (theta series step, sin z = 2, winding loop, Schwarz–Christoffel exponents, circle centre sign, triple-prime syntax) |
| calculus III | procedural | 94 thin, 18 adequate, 8 strong | 120 strong | nine batches (14+14+14+14+14+10+10+12+10); five mathematics defects fixed (curl step, divergence check, Stokes-on-manifold example, Hodge star step, Helmholtz check) |
| precalculus | procedural | 89 thin, 28 adequate, 3 strong | 120 strong | eleven batches; three mathematics defects caught before running (a false logistic-gap theorem, a general-conic coefficient slip, an inconsistent cooling draft) |
| discrete maths | procedural | 89 thin, 24 adequate, 7 strong | 120 strong | twelve batches; three withheld complexity drafts rewritten and the BCH dimension corrected before running |
| number theory | procedural | 86 thin, 31 adequate, 4 strong | 121 strong | eleven batches plus a three-pass analytic repair; two non-landing batches caught by probing (batch 5 and the analytic set), the Hasse-principle example replaced because conics obey Hasse–Minkowski, and two worked examples corrected (psi(10) product, N(50) arithmetic) |
| differential equations | procedural | 83 thin, 37 adequate | 120 strong | ten batches; defects fixed: a literal triple-prime script break (use y^{(3)}), the matched-expansion example rewritten for y(0)=y(1)=0, a garbled finite-difference statement, the Green's function slope jump, and a self-correcting Fredholm example |
| linear algebra | procedural | 82 thin, 30 adequate, 8 strong | 120 strong | seven batches; defects fixed were a self-correcting adjoint example, a polarisation check with an ellipsis, an SVD example, circulant eigenvalues, a condition-number example, a block-multiplication draft and a rank-kernel check |
| algebra | procedural | 81 thin, 73 adequate, 17 strong | 171 strong | ten batches; defects fixed were two concept-id slips (alg.eq.linear.word and alg.eq.irrational), a self-correcting piecewise example, a binomial coefficient ellipsis and a roots constant-term ellipsis |
| numerical analysis | procedural | 81 thin, 39 adequate | 120 strong | ten batches; defects fixed were a triple-prime script break, a self-correcting deflation example, a Rayleigh-quotient check, an Anderson weight, a QR worked example and a mesh-grading count |
| machine learning | procedural | 80 thin, 40 adequate | 120 strong | nine batches; defects fixed were a self-correcting accuracy example, a ROC check rewritten, an elastic-net example recomputed, an Anderson-style weight and three apostrophe syntax breaks |
| graph theory | procedural | 79 thin, 38 adequate, 3 strong | 120 strong | eight batches; defects fixed were a Laplacian check, a distance-matrix Wiener sum, an expander-mixing eigenvalue, the friendship windmill statement, eight escaped apostrophes and a planar-dual example |
| probability theory | procedural | 70 thin, 20 adequate, 30 strong | 120 strong | fourteen batches covering 90 concepts; each append reclassified against the real KP shards, and unbalanced display-math delimiters were caught before running; the domain file is `data/concepts/probability_theory.json`, not `probability.json` |

| fractions | foundations | 72 thin, 48 adequate | 120 strong | twenty batches; foundations band needed an orienting introduction and a named misconception, plus a worked example where the file had none; defects fixed were the improper-condition error in `frac.concept.proper_improper.md` (`a >= 1` corrected to `a >= b`), two introductions silently skipped by the first-40-characters rule and repaired by hand, and one correct concept id (`frac.equivalent.scale`) |

| calculus I | procedural | 63 thin, 40 adequate, 17 strong | 120 strong | fourteen batches; many concepts share Algebrica files, so one appended theorem block served every id mapped to a file; defects fixed were duplicate boilerplate in `calc.deriv.sign.md`, a fence check comparing against the wrong square, and repeated parse failures from a prime inside a single-quoted raw string and from literal triple primes inside `r'''` blocks |

| statistics | procedural | 62 thin, 55 adequate, 3 strong | 120 strong | eleven batches (13+13+10+11+10+8+7+10+9+13+13); defects fixed were a box-plot lower quartile, a range-example variance, a hypergeometric variance and a malformed logistic sentence; five probability ids map to identical copies of OpenStax Prealgebra 5.5, so each received a concept-specific section and the duplicate mapping is recorded under honest limits |

| calculus II | procedural | 61 thin, 45 adequate, 14 strong | 120 strong | eight batches, 101 lesson entries serving 106 concepts, because six groups share one mapped file (improper integrals, numerical integration, the Leibniz remainder, power series and radius, positive-term comparison, applied centre of mass and work); defects fixed were a pre-existing claim that a convergent series can be regrouped to a different sum, corrected to rearrangement, and numerical slips in draft Euler-Maclaurin and alternating-factorial examples caught before landing |

| data structures | procedural | 15 thin, 0 adequate, 0 strong | 15 strong | two batches, every concept has its own lesson file, so each received a definition, a worked example with intermediate steps and a derivation; defects fixed were a lower-bound example whose stated average was 2.5 rather than 8/3, a serial comma in the AVL node sequence and three clause commas tightened |

## Outcome

Every mapped concept in the corpus now scores strong under `scripts/audit_depth.py`: 3030
concepts across 26 domains and 9090 knowledge points, verified by a fresh `--quiet`
regeneration and `--check` on 2026-12-02. The smallest domain is `enrichment` at one concept,
the largest is `optimization` at 200. Nothing is blocked by the rubric, so no concept is
waiting on a figure, an interactive, a new lesson or a missing prerequisite. The campaign
changed lesson prose only: it added no figure, no interactive and no new lesson file.

Strength under this rubric is structural. The debts below are the places where the structure
is satisfied but the content or the mapping still needs work, and they are not measured by the
score.

## Honest limits recorded so far

- Several arithmetic lessons are the same OpenStax section copied onto different concept
  ids, so introductions and examples now differ while bodies overlap.
- The base-five arithmetic lesson is superseded by open community PR 481.
- Sparse topics in a lesson can hide behind a rich one that shares its file; the band
  verdict is per concept, but the file may serve a narrower idea than some of its ids.
- Five statistics probability concepts (`stat.prob.basic`, `stat.prob.complement`,
  `stat.prob.compound`, `stat.prob.counting`, `stat.prob.sample_space`) are mapped to five
  byte-identical copies of OpenStax Prealgebra section 5.5, which covers mean, median, mode and
  a basic probability definition but says nothing about sample spaces, complements, compound
  events or counting rules. Concept-specific sections now carry that content; the duplicate
  source mapping itself is still present in `data/lessons/lessons.json` and should be replaced
  with genuinely distinct sources in a later pass.
- In calculus II, `example` and `derivation` presence is measured file-wide, so one appended
  section lifts every concept mapped to the same source. The shared files are the improper
  integral family, numerical integration, the Leibniz remainder, power series and radius,
  positive-term comparison and the applied centre-of-mass and work lesson. The lift is real,
  since each concept gained a worked example and a derivation on its topic, but a reader who
  opens the file should know that its section count is not one per concept id.
