# Workstream 1: academic depth review and repairs

Date: 2026-11-27. Branch `feat/academic-depth-m1`, base `47a1fb40`.

This record covers five instructional units repaired after the 110-concept depth review. It states the defects found at the base commit, the corrections made and the parts that still need a reviewer who did not write them. It does not claim independent verification of this work.

## Scope and ranking method

The ranking starts from the 110 human review records in `docs/audit/reviews/`. It excludes every concept touched by the previous repair commits:

- `9fd83e75` rewrote thirty concepts against the depth rubric.
- `029e842b` completed the academic review and added durable proof grading.
- `47a1fb40` generalised structured assessment across domains.

`9fd83e75` is excluded even though the task named only the other two commits, because it already rewrote the report's top thirty units and the instruction not to rewrite clean lessons applies. That leaves eighty reviewed concepts. The report's highest-centrality topology and analysis units, including `topo.basics.metric`, `topo.basics.continuous`, `topo.basics.open_closed`, `calc.seq.cauchy` and `calc.limit.supremum`, are therefore absent from the selection below: `9fd83e75` had already repaired them.

Each remaining unit was scored on four inputs, not on the structural verdict alone:

- **Mathematical severity:** missing and thin dimensions, the number of recorded mathematical issues and the proof band.
- **Transitive dependents:** the size of the transitive closure of `prerequisites` over `data/concepts/*.json`.
- **Theorem dependency:** whether the concept is a named theorem, or whether its lesson states theorems whose proofs carry later concepts.
- **Assessment quality:** the human `practice` dimension, the generator families and whether the generated items test the concept or only arithmetic.

The scores below are the review inputs, not a claim of numeric precision. The report's dependent counts differ from these because the report counted a different closure; the counts here are recomputed from the DAG.

| Rank | Concept | Band | Missing | Thin | Issues | Dependents | Practice | Theorem dependency |
|---|---|---|---|---|---|---|---|---|
| 1 | `abstract.field.artin` | proof | 7 | 3 | 1 | 0 | thin | Artin's theorem and Dedekind independence |
| 2 | `abstract.field.cyclotomic` | proof | 5 | 5 | 2 | 1 | thin | Irreducibility of Phi_n and the cyclotomic extension |
| 3 | `complex.adv.branches` | procedural | 4 | 4 | 4 | 1 | thin | Existence of a logarithm branch |
| 4 | `ra.deriv.bounded_variation` | proof | 3 | 5 | 3 | 2 | adequate | Jordan decomposition |
| 5 | `topo.basics.spaces` | proof | 2 | 4 | 5 | 2 | adequate | Topology axioms and the generated topology |
| 6 | `linalg.det.properties` | procedural | 3 | 4 | 5 | 2 | adequate | Alternating multilinear characterisation |
| 7 | `discrete.alg.branch_bound` | procedural | 3 | 3 | 5 | 0 | thin | Bound proof and optimality |
| 8 | `topo.algebraic.homotopy_equivalence` | proof | 3 | 4 | 4 | 0 | adequate | Whitehead theorem |
| 9 | `topo.algebraic.degree` | proof | 3 | 7 | 2 | 1 | adequate | Degree and winding |
| 10 | `optim.amsgrad` | procedural | 3 | 4 | 4 | 0 | thin | Convergence bound |

Artin and cyclotomic have few or no DAG dependents, but both are proof-band theorems whose statements later algebra uses. Severity and theorem dependency outweigh the centrality term for them. `linalg.det.properties` ranks sixth. It has more issues than `topo.basics.spaces`, but its issues are mostly unproved assertions in a procedural band, while the topology lesson contains two false counting claims and a generator item that calls a non-topology a topology. `ra.deriv.bounded_variation` outranks `topo.basics.spaces` because several of its statements are false as written.

## Unit 1: `abstract.field.artin`

### Original defects

- `HEAD:data/lessons/authored/abstract.field.artin.md:7` states the theorem with undefined `E^G`, `Aut(E)` and "Galois extension".
- `HEAD:data/lessons/authored/abstract.field.artin.md:11` asserts `[E:E^G] = |G|` with no argument.
- `HEAD:data/lessons/authored/abstract.field.artin.md:15` reduces the converse to one sentence.
- `HEAD:data/lessons/authored/abstract.field.artin.md:17` prescribes numeric practice for a structural theorem and supplies no instance.
- `HEAD:data/lessons/authored/abstract.field.artin.md:19` says the theorem builds an extension from "any finite group action", which omits faithfulness. A non-faithful action gives `G/ker`, not `G`.
- `HEAD:internal/generator/abstract/wave23.go:743-747` repeats the equality degree = group order in all three items, and line 745 asks how many elements a group of order `n` has.

### Correction

The lesson now defines `Aut(E)`, `E^G`, `Gal(E/F)` and a Galois extension before the theorem. It proves the degree statement in two inequalities, with the Dedekind independence lemma for `|G| <= [E:E^G]` and the minimal-support relation for `[E:E^G] <= |G|`. It derives normality and separability from the orbit polynomial, works the involution `x -> -x` on `C(x)`, states the converse and gives two counterexamples: `Aut_Q(Q(x))` is infinite, and a non-faithful action gives `G/K`.

The KP shard has three sections that match the lesson headings exactly. The generator now has four modes: fixed-field scaling examples, named groups whose orders are not printed in the stem, non-faithful quotients and the infinite counterexample. `concept_repair_test.go` recomputes each answer from the published facts and checks the quotient is a proper divisor.

### Still needs independent review

- The minimal-support step in the proof of `[E:E^G] <= |G|`, especially the conclusion that `c` and `tau(c)` are linearly dependent.
- The parity proof that `C(x)^{x -> -x} = C(x^2)`.
- The claim that `Aut_Q(Q(x))` is `PGL_2(Q)` and has fixed field `Q`.

## Unit 2: `abstract.field.cyclotomic`

### Original defects

- `HEAD:data/lessons/teaching/abstract.field.cyclotomic.md:5` identifies `Phi_n` only by its roots and gives no product formula.
- `HEAD:data/lessons/teaching/abstract.field.cyclotomic.md:9` asserts irreducibility over `Q` without proof, although irreducibility is what makes the degree equal to `phi(n)`.
- `HEAD:data/lessons/teaching/abstract.field.cyclotomic.md:13-17` states the factorisation in words and never writes a cyclotomic polynomial.
- `HEAD:data/lessons/teaching/abstract.field.cyclotomic.md:21-25` asserts the extension degree and identifies the group with the units modulo `n`.
- `HEAD:data/lessons/teaching/abstract.field.cyclotomic.md:27-29` supplies only the arithmetic `phi(12) = 4`.
- `HEAD:internal/generator/abstract/bridge.go:214-227` asks only for `phi(n)`, the number of primitive roots and the sum of `phi(d)`. It never asks for a polynomial, a coefficient or the value at 1.

### Correction

The lesson defines `Phi_n` as the product over primitive roots, derives `x^n - 1 = product of Phi_d`, computes `Phi_1` to `Phi_12`, proves the value at 1 by induction and works the full factorisation of `x^12 - 1`. It proves irreducibility for prime `n` with Eisenstein after the shift `x -> x+1` and gives the reduction-mod-`p` proof for general `n`. It proves that `Q(zeta_n)/Q` is Galois of degree `phi(n)` with group `(Z/nZ)^x`, works `Q(zeta_12) = Q(i, sqrt 3)` and separates a primitive root of unity from a primitive root modulo `n`.

The KP shard matches the three new headings. The generator now samples degree, the value at 1, prime-power values, the number of cyclotomic factors, the number of irreducible factors, `phi(n) + tau(n)`, extension degree, primitive-root count and Galois group order. The focused test builds `Phi_n` by exact polynomial division and checks the generated degree, value at 1 and factor counts against the polynomial, not against a copied formula.

### Still needs independent review

- The general irreducibility proof, in particular the Frobenius step `g(zeta^p) = g(zeta)^p` and the repeated-root contradiction.
- The induction for `Phi_n(1)` when `n` has several prime factors.
- The isomorphism from `(Z/nZ)^x` to the Galois group.

## Unit 3: `complex.adv.branches`

### Original defects

- `HEAD:data/lessons/authored/complex.adv.branches.md:3` has no definition of a branch, a branch cut or a principal value.
- `HEAD:data/lessons/authored/complex.adv.branches.md:7` uses the open interval `(-pi, pi)`, which leaves `Arg(-1)` undefined, the point the practice asks about.
- `HEAD:data/lessons/authored/complex.adv.branches.md:11` does not state which endpoint belongs to the principal range or why the cut is the negative axis.
- `HEAD:data/lessons/authored/complex.adv.branches.md:15` says a different branch can be continuous "on the cut but not around the origin" without saying the cut has moved.
- `HEAD:data/lessons/authored/complex.adv.branches.md:17` is generic grading advice. The generator works in degrees while the lesson writes radians.
- `HEAD:internal/generator/complex/wave4.go:230-262` never computes a logarithm, never asks for the jump magnitude and gives no conversion between degrees and radians.

### Correction

The lesson defines `arg z`, the half-open range `(-pi, pi]`, `Arg z` and `Log z`. It computes `Log(-1)`, `Log(i)`, `Log(1+i)` and `Log(-1-i)`. It proves that no continuous logarithm exists on the punctured plane by winding once around zero, derives the `2 pi i` jump from the two one-sided limits, defines a branch on a domain, proves existence on simply connected domains by integrating `1/z` and corrects `Log(zw) = Log z + Log w` with the counterexample `z = w = -1`. It states explicitly that the practice reports degrees and that `180` degrees is `pi` radians.

The KP shard matches the three headings. The generator keeps the principal-argument item in degrees and adds the radian conversion to every explanation, states the half-open convention and adds a jump-magnitude item whose answer is 2. The focused test checks the principal range, the degree unit, the explanation and the jump.

### Still needs independent review

- The winding argument against a global logarithm.
- The branch theorem on a simply connected domain and the conclusion that two branches differ by `2 pi i k`.
- The moved-cut example on `C \ [0, infinity)`.

## Unit 4: `ra.deriv.bounded_variation`

### Original defects

- `HEAD:data/lessons/teaching/ra.deriv.bounded_variation.md:5` gives the definition in words with no symbols, no finite partitions and no endpoint clause.
- `HEAD:data/lessons/teaching/ra.deriv.bounded_variation.md:13` says every discontinuity is a jump and that the Riemann-Stieltjes integrator "must" have bounded variation. The first is false for removable discontinuities. The second turns a sufficient condition into a necessary one.
- `HEAD:data/lessons/teaching/ra.deriv.bounded_variation.md:17` claims that a product of two bounded functions has bounded variation. That is false without bounded variation of both factors.
- `HEAD:data/lessons/teaching/ra.deriv.bounded_variation.md:19` asserts completeness with no argument.
- `HEAD:internal/generator/realanalysis/bridge.go:337` marks `tan x on (0, 1]` as not of bounded variation, but `1 < pi/2`, so the function is bounded, continuous and increasing there, hence of bounded variation.
- `HEAD:internal/generator/realanalysis/bridge.go:312-321` asks only for step-function variation and has no positive or negative variation item.

### Correction

The lesson writes `V_a^b(f)` as a supremum over finite partitions, proves that bounded variation implies boundedness, computes `V(x^2)` and `V(sin x)` and uses `x sin(1/x)` as a continuous non-BV counterexample with an explicit divergent partition. It defines positive and negative variation `P` and `N`, proves `P + N = V` and `P - N = f(b) - f(a)`, constructs the Jordan decomposition `f = g - h` and proves the converse. It states the countable discontinuity corollary with jumps and removable discontinuities separated, proves the algebra of variation and the correct product bound, distinguishes sufficiency from necessity for the Riemann-Stieltjes integral and sketches the Banach-space completeness.

The KP shard matches the three headings. The generator now covers linear, quadratic, absolute-value and step variation, the `P` and `N` identities, the triangle bound, the product bound and the classification pool. The false tangent item is replaced by a true `(0, 1]` item and a false `(0, 1.6]` item. The focused test recomputes every numeric answer from facts and checks the pool verdicts individually.

### Still needs independent review

- The common-refinement argument for `P + N = V`.
- The countable-discontinuity corollary, especially the removable case.
- The completeness interchange and the exact wording of the Riemann-Stieltjes necessity statement.

## Unit 5: `topo.basics.spaces`

### Original defects

- `HEAD:data/lessons/teaching/topo.basics.spaces.md:5` says "those three requirements are the whole definition" without naming the ambient set or the pair `(X, tau)`.
- `HEAD:data/lessons/teaching/topo.basics.spaces.md:17` says the coarsest topology satisfying a condition is "usually" generated. A coarsest topology satisfying an arbitrary condition need not exist.
- `HEAD:data/lessons/teaching/topo.basics.spaces.md:21` gives the indiscrete topology two open sets without the `n = 0` exception.
- `HEAD:data/lessons/teaching/topo.basics.spaces.md:23` asserts that the particular-point and excluded-point families are topologies without checking the axioms.
- `HEAD:data/lessons/teaching/topo.basics.spaces.md:25` uses "basis" before defining it.
- `HEAD:internal/generator/topology/bridge.go:136` marks "the collection of all subsets of size at most one, with the whole set" as a topology. The union of two singletons is a pair, which is missing, so it is not a topology.
- `HEAD:internal/generator/topology/bridge.go:124-129` never asks about the empty set or the excluded-point count.

### Correction

The lesson defines a topology as a family `tau` contained in the power set, proves the particular-point and excluded-point families are topologies, counts their open sets and states the `n = 0` exception. It defines a basis and a subbasis, proves that the generated topology is the smallest topology containing a given family and separates that existence result from the false claim that every predicate on topologies has a coarsest solution. The `T_0` two-point example is the counterexample. It also proves that arbitrary intersections of open sets need not be open, gives a non-topology closed under finite intersections and corrects the basis-versus-topology confusion.

The KP shard matches the three headings. The generator samples `n = 0` to `8` for the discrete count, both particular and excluded counts and the classification pool. The false pool item is now false with a reason. The focused test recomputes every count and checks the pool verdicts.

### Still needs independent review

- The proof that the intersection of topologies is a topology and that the generated topology is smallest.
- The `T_0` example with no coarsest topology.
- The cofinite topology claim that every `T_1` topology contains it.

## Test results

Commands run on 2026-11-27:

- `go test ./internal/generator/...`: all packages pass.
- `go test ./internal/lessons/...`: pass.
- `python3 scripts/audit_lessons.py`: `OK`, with every knowledge-point shard resolved and 0 issues.
- `npx vitest run test/noEmoji.test.ts`: 5 tests pass.
- `python3 scripts/check_oxford_comma.py`: no candidate in the five edited lessons.
- `python3 scripts/audit_depth.py --out /tmp/opencode/depth-new.json`: all five units classify as `strong`, with no missing or thin dimension.
- `python3 scripts/audit_depth.py --check`: fails because the committed baseline is stale. The baseline is outside this workstream's file ownership and was not regenerated.

The audited corpus changed during this work because the concurrent data-structures workstream added a domain. `python3 scripts/check_docs.py` consequently reports corpus-count and registry errors in documentation that was not edited here. Those files are outside this workstream's ownership.

## Prerequisite changes for the coordinator

None are required for these five units. The existing edges are adequate:

- `abstract.field.artin` depends on `abstract.structures.galois`.
- `abstract.field.cyclotomic` depends on `abstract.field.extension` and `abstract.field.algebraic`.
- `complex.adv.branches` depends on `complex.adv.logarithm`.
- `ra.deriv.bounded_variation` depends on `ra.deriv.riemann` and `ra.deriv.mvt`.
- `topo.basics.spaces` depends on `topo.basics.metric` and `topo.basics.open_closed`.

No DAG file was edited. If the coordinator wants cyclotomic to sit after the Galois-group concept, that is a curriculum ordering decision, not a mathematical necessity created by this repair.

## Changed files

Lessons and KP shards:

- `data/lessons/authored/abstract.field.artin.md`
- `data/lessons/teaching/abstract.field.cyclotomic.md`
- `data/lessons/authored/complex.adv.branches.md`
- `data/lessons/teaching/ra.deriv.bounded_variation.md`
- `data/lessons/teaching/topo.basics.spaces.md`
- `data/lessons/kp/abstract.field.artin.json`
- `data/lessons/kp/abstract.field.cyclotomic.json`
- `data/lessons/kp/complex.adv.branches.json`
- `data/lessons/kp/ra.deriv.bounded_variation.json`
- `data/lessons/kp/topo.basics.spaces.json`

Generators and tests:

- `internal/generator/abstract/wave23.go`
- `internal/generator/abstract/wave23_test.go`
- `internal/generator/abstract/bridge.go`
- `internal/generator/abstract/concept_repair_test.go` (new)
- `internal/generator/complex/wave4.go`
- `internal/generator/complex/wave4_test.go`
- `internal/generator/complex/branches_test.go` (new)
- `internal/generator/realanalysis/bridge.go`
- `internal/generator/realanalysis/bounded_variation_test.go` (new)
- `internal/generator/topology/bridge.go`
- `internal/generator/topology/spaces_test.go` (new)

Record:

- `docs/audit/reviews/workstream1-2026-11-27.md` (this file)
