# Depth review of 110 concepts

Scope: the deterministic stratified sample from `scripts/audit_depth.py --sample 110`, read against `docs/academic-depth.md`. Every record is in `docs/audit/reviews/<concept>.json`. No lesson, concept or knowledge-point file was changed.

## A. Rubric calibration

- Records reviewed: **110** across 11 domains.
- Automated: thin 110, adequate 0, missing 0.
- Human: thin 106, adequate 2, missing 2. Agreement is 106 of 110.
- The four disagreements: `complex.adv.conjugate_roots` and `complex.adv.geometric_series` are adequate despite a thin automated verdict (false positive); `prob.bayes.predictive` and `topo.cofibration` are missing despite a thin automated verdict (false negative). Both missing lessons have a body that contains no mathematics, which the empty-body rule cannot see.

What the calibration changes:

- `missing` must mean "no mathematical content", not "empty body". A template of instructions with no object is missing.
- `notation` and `derivations` need structural signals (display math, a named formula, a numeric instance), not keyword presence; both were judged missing far more often than the automated rule implied.
- `practice` is not a property of the lesson text. It measures whether the generated items exercise the concept, so the audit should read the generator package or the item texts before assigning it.
- Proof detection must accept prose proofs; the automated rule recognises a "Proof" heading only.
- The sample over-represents thin lessons by design. Calibration should include a random control group before the rules are trusted corpus-wide.

## B. Ranked deficiencies

1. **Worked mathematical objects** — missing 80, thin 19, adequate 11, strong 0, not applicable 0.
2. **Notation** — missing 72, thin 9, adequate 29, strong 0, not applicable 0.
3. **Derivations** — missing 62, thin 42, adequate 6, strong 0, not applicable 0.
4. **Proofs** — missing 24, thin 4, adequate 1, strong 0, not applicable 81.
5. **Theorem statements** — missing 6, thin 14, adequate 9, strong 0, not applicable 81.
6. **Counterexamples** — missing 18, thin 5, adequate 6, strong 0, not applicable 81.
7. **Definitions** — missing 13, thin 54, adequate 42, strong 1, not applicable 0.
8. **Intuition** — missing 12, thin 36, adequate 62, strong 0, not applicable 0.
9. **Practice alignment** — missing 0, thin 82, adequate 28, strong 0, not applicable 0.
10. **Misconceptions** — missing 21, thin 73, adequate 16, strong 0, not applicable 0.
11. **Connections** — missing 4, thin 93, adequate 13, strong 0, not applicable 0.
12. **Prerequisites** — missing 0, thin 24, adequate 86, strong 0, not applicable 0.

Across the 110 records there are **236 recorded mathematical issues**; 94 lessons carry at least one. The ten with the most are:

| Concept | Domain | Issues |
|---|---|---|
| `calc.integral.riemann_criteria` | real_analysis | 7 |
| `abstract.field.finite` | abstract_algebra | 6 |
| `topo.basics.spaces` | topology | 5 |
| `ra.deriv.absolute_continuity` | real_analysis | 5 |
| `nt.add.additive_bases` | number_theory | 5 |
| `linalg.det.properties` | linear_algebra | 5 |
| `discrete.alg.branch_bound` | discrete_math | 5 |
| `abstract.field.algebraic_closure` | abstract_algebra | 5 |
| `topo.algebraic.homotopy_equivalence` | topology | 4 |
| `prob.chf.definition` | probability_theory | 4 |

Systemic findings:

- Lessons are three-section prose summaries, typically 15 to 30 lines, often with no displayed equation. The same closing paragraph recurs verbatim and sometimes speaks of signs and arithmetic in lessons that have neither.
- Practice is frequently recall or arithmetic on an update rule the lesson never writes; 22 lessons prepare for practice not at all and 65 only partly.
- The proof band is the largest gap: of 29 sampled proof-band lessons, proofs are missing in 24, thin in 4 and adequate in 1, and several are graded numerically so a proof is never asked for.
- Knowledge-point subgoals are generic ("State the governing relation"), occasionally point at the wrong heading, and ask for content absent from the lesson.
- Missing hypotheses recur: constraint qualification, strict feasibility, algebraic closure, independence and finite variance, collider handling, symmetry before Cholesky.
- Prerequisites are structurally healthy (86 adequate, 24 thin, no dangling ids), but lessons rarely activate them.

## C. Rewrite selection

Selection considers academic priority, prerequisite centrality (transitive dependents), severity, practice readiness and recorded errors. It is not the lowest structural score alone.

| # | Concept | Domain | Verdict | Dependents | Missing dims | Practice | Issues |
|---|---|---|---|---|---|---|---|
| 1 | `topo.basics.continuous` | topology | thin | 42 | 5 | no | 3 |
| 2 | `topo.basics.metric` | topology | thin | 130 | 5 | partly | 2 |
| 3 | `topo.cofibration` | topology | missing | 0 | 9 | no | 0 |
| 4 | `topo.basics.open_closed` | topology | thin | 125 | 1 | partly | 0 |
| 5 | `calc.seq.cauchy` | real_analysis | thin | 46 | 1 | partly | 2 |
| 6 | `prob.bayes.predictive` | probability_theory | missing | 0 | 6 | no | 3 |
| 7 | `discrete.algorithms.dynamic_programming` | discrete_math | thin | 7 | 3 | no | 4 |
| 8 | `optim.barrier` | optimization | thin | 22 | 3 | partly | 4 |
| 9 | `abstract.field.algebraic_closure` | abstract_algebra | thin | 0 | 7 | no | 5 |
| 10 | `abstract.field.extension` | abstract_algebra | thin | 16 | 2 | partly | 2 |
| 11 | `ra.deriv.absolute_continuity` | real_analysis | thin | 0 | 5 | no | 5 |
| 12 | `calc.integral.riemann_criteria` | real_analysis | thin | 4 | 2 | partly | 7 |
| 13 | `topo.brouwer` | topology | thin | 0 | 9 | no | 2 |
| 14 | `ode.adv.systems` | differential_equations | thin | 41 | 0 | partly | 2 |
| 15 | `topo.cohomology` | topology | thin | 5 | 3 | partly | 2 |
| 16 | `calc.limit.supremum` | real_analysis | thin | 48 | 0 | yes | 1 |
| 17 | `ml.causal.confounding` | machine_learning | thin | 7 | 3 | partly | 4 |
| 18 | `discrete.algorithms.greedy` | discrete_math | thin | 2 | 7 | no | 2 |
| 19 | `abstract.field.kummer` | abstract_algebra | thin | 0 | 6 | no | 2 |
| 20 | `abstract.field.algebraic` | abstract_algebra | thin | 4 | 3 | partly | 2 |
| 21 | `optim.admm` | optimization | thin | 3 | 4 | no | 2 |
| 22 | `ml.causal.dag` | machine_learning | thin | 8 | 4 | partly | 3 |
| 23 | `abstract.field.hilbert90` | abstract_algebra | thin | 0 | 7 | partly | 4 |
| 24 | `optim.active_constraint` | optimization | thin | 24 | 2 | yes | 4 |
| 25 | `abstract.field.galois_group` | abstract_algebra | thin | 2 | 2 | partly | 3 |
| 26 | `prob.bayes.conjugate` | probability_theory | thin | 1 | 7 | no | 2 |
| 27 | `calc.limit.uniform_continuity` | real_analysis | thin | 10 | 1 | yes | 3 |
| 28 | `optim.adadelta` | optimization | thin | 1 | 4 | no | 3 |
| 29 | `abstract.field.finite` | abstract_algebra | thin | 5 | 2 | yes | 6 |
| 30 | `optim.adamw` | optimization | thin | 1 | 3 | no | 3 |

## D. Rewrite specifications

Each specification names the content the rewritten lesson must carry. Section names are the ones the KP shards resolve against, so any rename must update `data/lessons/kp/<concept>.json` in the same change.

### 1. `topo.basics.continuous` — topology
Verdict thin; practice no; missing dimensions: worked_examples, derivations, proofs, counterexamples, misconceptions.
Correct: ## Equivalent Conditions: 'the classic theorems fall out cheaply' is an unsupported claim about proof difficulty where the band requires proof. The four results are stated without hypotheses (for example that the target of the compact-image theorem is Hausdorff if closedness is to follow) and without argument.; ## Open Set Definition: The section claims a 'purely set-theoretic reformulation' but keeps f: X to Y between metric spaces. As written the open-set definition is not a definition for topological spaces, so the concept's stated subject is missing.
- Prove the equivalence of the epsilon-delta and preimage definitions for metric spaces in both directions.
- Restate the open-set definition for arbitrary topological spaces and give the subspace and product examples.
- Prove that continuous images of compact and connected sets are compact and connected.

### 2. `topo.basics.metric` — topology
Verdict thin; practice partly; missing dimensions: worked_examples, derivations, theorems, proofs, counterexamples.
Correct: ## Why Metrics Matter: "these three axioms" is inconsistent with the four axioms listed, and non-negativity is in fact derivable from identity and the triangle inequality, so the axioms as presented are not independent.; ## Definition and Axioms: presenting non-negativity as an independent axiom without noting the redundancy obscures which conditions carry the content.
- Verify the discrete and taxicab metrics axiom by axiom, including the triangle inequality.
- Add a non-example where the triangle inequality fails and a pseudometric where identity fails.
- Define the open ball and use it for the discrete-metric practice.

### 3. `topo.cofibration` — topology
Verdict missing; practice no; missing dimensions: definition, notation, worked_examples, derivations, theorems, proofs, counterexamples, misconceptions, connections.
- State the homotopy extension property with its lifting diagram, and define a cofibration as a map with the HEP.
- Construct the mapping cylinder and show that i: A to X is a cofibration exactly when the cylinder retracts onto X.
- Work the pair (D^n, S^(n-1)) as the standard example and give a non-example.

### 4. `topo.basics.open_closed` — topology
Verdict thin; practice partly; missing dimensions: proofs.
- Prove that arbitrary unions and finite intersections of open sets are open, and derive the closed statements by De Morgan.
- Add [0,1) as a set that is neither open nor closed, and the union of [1/n, 1] as a non-closed union of closed sets.
- Fix the escaped subset symbol and add a proof that closed sets are sequentially closed.

### 5. `calc.seq.cauchy` — real_analysis
Verdict thin; practice partly; missing dimensions: counterexamples.
Correct: ## What is a Cauchy sequence: "Let {a_n} be a sequence. Then {a_n} is a Cauchy sequence if and only if it is convergent" is false in general metric spaces and in the rationals; only the forward implication is proved, and the converse holds in the reals only by completeness.; ## Theorem: completeness of the reals is used to claim the equivalence but is never stated as a hypothesis or proved, so the "if and only if" has no support.
- Define Cauchy by the epsilon-N condition alone and state "in the reals, Cauchy if and only if convergent" as a theorem depending on completeness.
- Prove that a Cauchy sequence converges in the reals via Bolzano-Weierstrass or nested intervals.
- Add the rationals counterexample: a sequence of rationals converging to the square root of two.

### 6. `prob.bayes.predictive` — probability_theory
Verdict missing; practice no; missing dimensions: definition, intuition, notation, worked_examples, derivations, misconceptions.
Correct: # Posterior predictive distributions: The statement that the concept 'separates into three question families: posterior predictive, mean and probability' mischaracterises it. A predictive distribution is a distribution; its mean and a predictive probability are derived quantities, not coordinate parts of the definition.; KP: Posterior predictive: The subgoal 'State the resulting integer for posterior predictive' is a category error. Numeric practice may ask for a numerator, a denominator or a probability, but not for the distribution as an integer.
- Write the definition as an integral and say what each factor is.
- Work the Beta-Bernoulli case: prior Beta(a,b), s successes, f failures, predictive success probability (a+s)/(a+b+s+f).
- Replace the three family sections with definition, computation and interpretation of one worked model.

### 7. `discrete.algorithms.dynamic_programming` — discrete_math
Verdict thin; practice no; missing dimensions: notation, worked_examples, derivations.
Correct: ## Optimal substructure: 'This is the condition that lets a recurrence compute the answer' is incomplete. Dynamic programming also needs overlapping subproblems and a well-founded order on states; overlap is mentioned only in the opening sentence.; ## Counting and reconstruction: 'A separate choice table records which transition produced each value' assumes a single optimal transition. With ties a single recorded choice still reconstructs one optimum, but the lesson does not address ties.
- Take one problem end to end, for example coin change: state, recurrence, filled table, reconstructed solution, and count of ways.
- Prove the recurrence with the cut argument or the principle of optimality for that problem.
- Give a greedy counterexample to show why the recurrence is needed.

### 8. `optim.barrier` — optimization
Verdict thin; practice partly; missing dimensions: notation, worked_examples, derivations.
Correct: ## Evaluating a barrier: 'The term is finite inside the region and tends to infinity at the boundary, so a minimizer cannot approach the boundary too closely' is right for a minimiser at fixed parameter, but the lesson does not say that the barrier is finite only at strictly feasible points.; ## Testing the central path: 'The duality gap at a barrier point is bounded by the parameter times the number of inequalities' is correct, but it is stated with no derivation and no assumption that a strictly feasible point exists.
- Write the barrier objective with the constraint signs fixed.
- Solve the one-constraint example by hand and plot the central path.
- Derive the gap bound from complementary slackness.

### 9. `abstract.field.algebraic_closure` — abstract_algebra
Verdict thin; practice no; missing dimensions: definition, intuition, notation, worked_examples, derivations, proofs, counterexamples.
Correct: ## Roots of Every Polynomial: 'An algebraic closure contains a root of every nonconstant polynomial over the base field' describes relative algebraic closedness only. A field such as the algebraic closure of F adjoin a transcendental contains roots of every polynomial over F yet is not algebraically closed, so the sentence is not a definition of algebraic closure.; ## Roots of Every Polynomial: 'contains no proper algebraically closed subfield over the base' uses undefined 'subfield over the base'. The intended condition is that no proper intermediate field is algebraically closed.
- Define algebraic closure as an algebraically closed algebraic extension, introduce F-bar, and derive the minimality property from algebraicity.
- Prove existence in explicit steps: build a splitting field, take the union of a chain, then show the maximal algebraic extension is algebraically closed.
- Work the example of the closure of F_2 as the directed union of the F_{2^n}, with the divisibility rule for subfields and the degree of each extension.

### 10. `abstract.field.extension` — abstract_algebra
Verdict thin; practice partly; missing dimensions: proofs, counterexamples.
Correct: Section '## Worked: [Q(√2):Q] = 2': 'adjoining a root costs exactly that dimension' omits the irreducibility hypothesis. Adjoining a root of a reducible polynomial can cost less than its degree, and the sentence is stated for a general root.; Section '## Towers multiply': [Q(√2, √3):Q] = 4 uses [Q(√2, √3):Q(√2)] = 2 without checking that x² − 3 stays irreducible over Q(√2). The conclusion is true, but the assumption is missing rather than shown.
- Prove the tower law by exhibiting a basis, and label it as a theorem.
- Add Q(∛2) and x³ − 2 as the example where one root does not give the splitting field.
- Show √3 ∉ Q(√2) before quoting degree 4, and define [K:F] as dim_F K before the first example.

### 11. `ra.deriv.absolute_continuity` — real_analysis
Verdict thin; practice no; missing dimensions: definition, notation, worked_examples, derivations, proofs.
Correct: opening paragraph: 'An absolutely continuous function is the integral of its derivative' omits the constant and the lower limit, and it presumes the derivative exists almost everywhere and the integral is Lebesgue. As stated it is not the definition.; opening paragraph: 'It is stronger than uniform continuity and weaker than continuous differentiability' is correct, but 'stronger' and 'weaker' are not defined and the implications are not shown.
- State the epsilon-delta definition first, with disjoint intervals and the sum of absolute differences.
- Prove that continuous differentiability implies absolute continuity and that absolute continuity implies uniform continuity.
- Prove the fundamental theorem for absolutely continuous functions using partitions.

### 12. `calc.integral.riemann_criteria` — real_analysis
Verdict thin; practice partly; missing dimensions: worked_examples, proofs.
Correct: ## Partitions, upper sums, lower sums: 'As the partition gets finer ... the two approximations are forced closer and closer together' is false for a general bounded function. The lesson's own Dirichlet example gives a gap equal to the interval length for every partition.; ## Partitions, upper sums, lower sums: 'Together, these mean that as partitions get finer, the upper and lower sums are squeezed toward each other' repeats the same error. Monotone bounded families converge to the supremum and infimum, which need not coincide.
- Compute the gap for f(x) = x on [0,1] with the uniform partition and show it tends to zero.
- Prove the epsilon criterion from equality of the upper and lower integrals.
- Correct the monotone argument with the mesh bound and the total variation.

### 13. `topo.brouwer` — topology
Verdict thin; practice no; missing dimensions: definition, intuition, notation, worked_examples, derivations, proofs, counterexamples, misconceptions, connections.
Correct: The theorem statement is garbled and dimensionally imprecise: Brouwer's theorem says every continuous self-map of the closed unit n-ball has a fixed point, for every finite n. The lesson says only 'a closed disk' and never states the continuity hypothesis cleanly. Section: ## Fixed points.; The open-disk section never states the failure or the counterexample x -> (x + (1,0))/2, which maps the open unit disk into itself with no fixed point. Section: ## The open disk.
- State Brouwer's theorem for the closed n-ball with the continuity hypothesis.
- Sketch a proof via homology or the fundamental group.
- Give the open-disk counterexample explicitly.

### 14. `ode.adv.systems` — differential_equations
Verdict thin; practice partly; missing dimensions: none.
Correct: Section '## Homogeneous Systems': the 'real solution' for complex eigenvalues is given as e^{at}(cos bt + i sin bt), which is complex, not real, and drops the eigenvector. The real form needs the real and imaginary parts of v e^{(a+bi)t}.; Section '## Nonhomogeneous Systems': the formula silently assumes the initial condition x(0) = x₀ and a fundamental matrix normalised at 0; neither assumption is stated.
- Derive the real solution for λ = a ± bi from the complex eigenvector and show one example.
- State and apply the repeated-eigenvalue solution x = e^{λt}(v + tw) with (A − λI)w = v.
- Correct the third KP section field and add a worked nonhomogeneous example with an explicit x₀.

### 15. `topo.cohomology` — topology
Verdict thin; practice partly; missing dimensions: theorems, proofs, counterexamples.
Correct: ## Worked: the torus: "H^k(X) counts k-dimensional holes" is not a definition and fails as a complete description, because integral cohomology can carry torsion that no free hole count sees.; ## Worked: homotopy invariance: "Poincare duality H^k is isomorphic to H_{n-k} extends the picture to compact orientable n-manifolds" omits the closed condition; for compact manifolds with boundary the duality is with relative homology.
- Define cohomology as cocycles modulo coboundaries for a cochain complex.
- State Poincare duality for closed orientable n-manifolds with the coefficient hypothesis and add the real projective plane as the torsion example.
- Replace the true-or-false practice with a computation of the cohomology of a sphere or the real projective plane from a cell structure.

### 16. `calc.limit.supremum` — real_analysis
Verdict thin; practice yes; missing dimensions: none.
Correct: In Q the set {q : q^2 < 2} has no least upper bound, because Q is not complete. The lesson says 'the supremum exists, but it does not belong to the space', which confuses the supremum in R with a supremum in Q. Section: ## Supremum.
- Correct the Q passage: the set is bounded above in Q but has no supremum in Q, and its supremum in R is sqrt(2).
- Prove the epsilon-characterisation and the sequence characterisation equivalence.
- Add a nontrivial supremum such as {1 - 1/n} and a function example.

### 17. `ml.causal.confounding` — machine_learning
Verdict thin; practice partly; missing dimensions: notation, worked_examples, derivations.
Correct: ## Adjustment: The criterion is given as 'block every backdoor path' plus 'must not contain descendants of the treatment'. That is the backdoor criterion, but without a definition of blocking a learner can condition on a collider and believe the path is blocked, which opens it instead.; ## The bias: 'The unadjusted difference equals the true effect plus the confounding bias' holds as an additive decomposition only under a linear constant-effect model. For risk differences and risk ratios the decomposition differs or is only approximate.
- Draw the canonical treatment-confounder-outcome graph and introduce node notation.
- Define d-separation and state the backdoor criterion with the adjustment formula.
- Work a 2x2 table where the unadjusted difference has the wrong sign.

### 18. `discrete.algorithms.greedy` — discrete_math
Verdict thin; practice no; missing dimensions: definition, intuition, notation, worked_examples, derivations, misconceptions, connections.
Correct: The lesson repeatedly frames the answer as 'the requested integer' and 'the resulting integer', but greedy algorithms return structures or optimisation values that need not be integers. Section: ## Exchange argument.; The section titled Counterexample gives no counterexample, so the failure mode the concept depends on is absent. Section: ## Counterexample.
- Rewrite around a concrete problem such as interval scheduling or coin change.
- State the greedy choice and prove it by an exchange argument.
- Give a problem where the greedy choice fails and explain the exchange that repairs it.

### 19. `abstract.field.kummer` — abstract_algebra
Verdict thin; practice no; missing dimensions: notation, worked_examples, derivations, theorems, proofs, counterexamples.
Correct: ## Degree: saying only that the degree divides n leaves the degree undetermined; it equals n exactly when the class of the adjoined element has order n in the quotient of the multiplicative group by n-th powers, and that condition is never stated.; ## Galois group: the group is a subgroup of the n-th roots of unity, but the lesson never says the extension is Galois or that its order equals the degree, both needed before a group of order k can be read off.
- Define a Kummer extension as K(alpha)/K with alpha^n in K and the n-th roots of unity in K, and state the exact-degree criterion.
- Prove that K(alpha)/K is Galois with group embedded in the n-th roots of unity by sigma maps to sigma(alpha)/alpha.
- Work the extension of Q(zeta_3) by the cube root of 2: degree 3 and cyclic group of order 3.

### 20. `abstract.field.algebraic` — abstract_algebra
Verdict thin; practice partly; missing dimensions: theorems, proofs, counterexamples.
Correct: Section 'Elements that satisfy a polynomial': transcendence of e and π is presented as an observation. It is a deep theorem (Hermite, Lindemann); in a proof-band lesson the result needs a named theorem and an indication that it is not proved here.; Section 'Worked: sqrt(2) is algebraic, pi is not': 'π satisfies no nonzero polynomial with rational coefficients' is offered as a verification step, which is an unsupported claim in the place where support is expected.
- State the theorem F(α) ≅ F[x]/(m) and prove the degree statement by reducing to the division algorithm.
- Add the standard counterexample family: x³ − 2 and Q(∛2), and an algebraic irrational such as the golden ratio.
- Replace the true/false practice with questions that ask for a minimal polynomial and a degree, and cite Lindemann before using π.

### 21. `optim.admm` — optimization
Verdict thin; practice no; missing dimensions: notation, worked_examples, derivations, misconceptions.
Correct: ## The penalty: The claim about a large penalty is unsupported and one-sided. A large rho enforces the constraint in the limit but makes the x-update ill-conditioned, so it can slow both blocks, not only the first.; # ADMM: The lesson implies convergence without stating any assumption. ADMM converges under convexity and closure of f and g plus a rank condition on A, and it can fail without them.
- Write the split problem, its augmented Lagrangian and the three updates in scaled form.
- Define the primal and dual residuals and the standard stopping test.
- Work two iterations of a small lasso or consensus problem with numbers.

### 22. `ml.causal.dag` — machine_learning
Verdict thin; practice partly; missing dimensions: intuition, worked_examples, derivations, misconceptions.
Correct: ## d-separation: The collider rule is inverted. Conditioning on a collider opens a path; not conditioning leaves it blocked. As written, the lesson teaches the opposite of the rule the concept depends on.; ## The structure: The edge bound needs a simple graph. With a self-loop or parallel edges the bound fails, and the lesson does not state the restriction.
- Replace the collider sentence with the three blocking rules, each with a three-node diagram.
- Define a backdoor path correctly and state the backdoor criterion with an adjustment set.
- Add one worked graph with a confounder, a mediator and a collider, and state which sets are valid.

### 23. `abstract.field.hilbert90` — abstract_algebra
Verdict thin; practice partly; missing dimensions: definition, intuition, worked_examples, derivations, proofs, counterexamples, misconceptions.
Correct: ## Norm kernel: The size claim for the norm kernel is wrong for every case: finite fields give 1 + q + ... + q^(n-1) elements, not n, and infinite fields give infinitely many.; ## Vanishing: The vanishing statement needs the extension to be Galois with that cyclic Galois group. Vanishing of H^1 for an arbitrary cyclic action on a field is not Hilbert 90.
- Define L/K, G, sigma and N explicitly, then state the theorem with all hypotheses in symbols.
- Add the two-line proof that N(x/sigma(x)) = 1 by telescoping, then the cocycle argument for the converse.
- Replace the kernel-size sentence with the correct count, or state the true n-indexed object (the cokernel is not it either).

### 24. `optim.active_constraint` — optimization
Verdict thin; practice yes; missing dimensions: notation, derivations.
Correct: ## Testing a candidate: 'check which constraints are active, then solve the equality-constrained stationarity system for those' presumes LICQ or another constraint qualification. Without it the active-set equations can be inconsistent at a true optimum.; ## Testing a candidate: 'A positive multiplier on an inactive constraint disqualifies the candidate' depends on the convention that constraints are written as g_i <= 0 with multipliers nonnegative. The lesson never fixes the convention, and under the opposite convention the sign reverses.
- Write the KKT system with a fixed sign convention and state LICQ.
- Solve a linear program by hand and identify its active set at the optimum.
- Prove complementary slackness for the convex case.

### 25. `abstract.field.galois_group` — abstract_algebra
Verdict thin; practice partly; missing dimensions: proofs, counterexamples.
Correct: The lead paragraph defines the Galois group of a polynomial as 'the Galois group of its splitting field over the base field', which reduces the term to another undefined one and never says the automorphisms fix the base field. Section: ## Worked: x^2 - 2 gives Z_2.; In the x^3 - 2 example the existence of a 3-cycle is asserted rather than shown. The degree count alone forces S_3, so the sentence overclaims what was demonstrated. Section: ## Worked: x^3 - 2 gives S_3.
- Define the Galois group as Aut_K(L) for a splitting field L of the polynomial.
- Show the 3-cycle in the x^3 - 2 example, for instance omega -> omega^2 with the real root fixed.
- State the discriminant criterion with its hypotheses and prove the easy direction.

### 26. `prob.bayes.conjugate` — probability_theory
Verdict thin; practice no; missing dimensions: definition, intuition, notation, worked_examples, derivations, misconceptions, connections.
Correct: The lesson instructs the learner to 'state the resulting integer' for posterior parameters, posterior mean and predictive probability. These quantities are real-valued in general. Sections: ## Posterior parameters, ## Posterior mean and ## Predictive.; No conjugate pair is named, so the concept's defining property, that the posterior stays in the prior family, is absent. Section: ## Posterior parameters.
- Define conjugacy as closure of the prior family under the likelihood.
- Derive the Beta-Binomial posterior alpha + successes, beta + failures.
- Give the posterior mean and the Beta-Binomial predictive probability.

### 27. `calc.limit.uniform_continuity` — real_analysis
Verdict thin; practice yes; missing dimensions: proofs.
Correct: ## Introduction: The extension claim is wrong for continuous functions. A continuous function on a dense subset need not extend continuously to the closure; uniform continuity is the hypothesis that makes the extension exist and unique.; ## Example 1: The logical attachment is broken. 'This can be made precise using the sequential characterization' follows the claim about [a,b], but the sequences x_n = n + 1/n and y_n = n are unbounded and establish the failure on R, not the result on [a,b].
- Add the standard open-cover or bisection proof of Heine–Cantor in a compact section.
- Prove the sequential characterisation in both directions.
- Add sqrt(x) on [0,1] as the uniformly continuous function that is not Lipschitz, with the derivative blow-up shown.

### 28. `optim.adadelta` — optimization
Verdict thin; practice no; missing dimensions: notation, worked_examples, derivations, misconceptions.
Correct: ## The step: The update is incomplete. Adadelta computes delta x_t = -(RMS[delta x]_{t-1} / RMS[g]_t) g_t. The lesson describes the ratio only and never multiplies by the gradient, so the stated 'step' is a scalar with no direction.; ## Behaviour: The claim that the ratio 'reflects the curvature seen so far' is wrong. The running root mean square of past gradients measures gradient magnitude history, not second-order curvature.
- Write the two running averages with rho and the update with the gradient and epsilon.
- Work three steps on a one-dimensional quadratic with exact numbers.
- Derive the units argument from the ratio of two root mean squares.

### 29. `abstract.field.finite` — abstract_algebra
Verdict thin; practice yes; missing dimensions: derivations, proofs.
Correct: ## Worked: F_4 exists, order-6 fields do not: 'additive group would be Z_6' assumes the additive group is cyclic. A group of order 6 need not be, and the correct argument is that the additive group is a vector space over its prime field, so its order is p^n.; ## Worked: F_4 exists, order-6 fields do not: 'whose non-units kill the field axioms' is a slogan rather than an argument. The precise failure is that in Z_6 the product 2 times 3 is zero with both factors nonzero.
- Construct F_4 explicitly and verify that x^2+x+1 has no root in F_2, then check the field axioms in the quotient.
- Prove the order filter through the characteristic and the additive group as a vector space over F_p.
- Prove or cite the cyclicity of F_q^× and identify a generator for F_4 and F_8.

### 30. `optim.adamw` — optimization
Verdict thin; practice no; missing dimensions: notation, worked_examples, derivations.
Correct: ## The effect: 'The two forms agree only when the adaptive denominator is constant' is not sufficient. With a constant denominator c the coupled update applies decay divided by c and the decoupled one does not, so they agree only when c equals one or the decay is rescaled.; ## The effect: 'the decoupled form usually gives the stronger and more predictable shrinkage' is not generally true. For a coordinate with large second-moment root the coupled form shrinks more, so 'stronger' depends on the coordinate.
- Write the Adam and AdamW updates side by side with all symbols defined.
- Derive the effective decay per coordinate for both forms.
- Work a two-coordinate example where the shrinkage directions differ.

