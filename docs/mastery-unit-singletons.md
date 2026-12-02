# Singleton mastery units

Status: product decision needed. No unit was merged and no curriculum file was
changed.

## What a singleton is

`data/mastery_units.json` partitions concepts into units by
`(domain, floor(conceptDepth / bandWidth))` with band width 3. A unit with one
concept is called a singleton. The validator treats a singleton as an anomaly,
not an error, because whether to merge it is a content decision. At the current
band width there are 21.

The concern is real: a quiz per concept defeats the purpose of a unit
assessment. The counter-concern is also real: merging a concept at depth 2 with
one at depth 26 creates a unit whose members are not taught together.

## Inventory

| Unit | Domain | Concept | Depth | Direct prerequisites |
| --- | --- | --- | --- | --- |
| `calc1.b8` | calc1 | `calc.limit.concept` | 26 | none |
| `complex_numbers.b4` | complex_numbers | `complex.geom.centroid` | 12 | `complex.ops.add_sub` |
| `complex_numbers.b6` | complex_numbers | `complex.ops.mult` | 20 | `complex.basics.concept` |
| `discrete_math.b1` | discrete_math | `discrete.combinatorics.counting_principle` | 5 | none |
| `discrete_math.b10` | discrete_math | `discrete.combinatorics.egf` | 30 | `discrete.sequences.generating_functions`, `discrete.combinatorics.factorial` |
| `geometry.b6` | geometry | `geo.coord.lines` | 20 | `alg.linear.slope`, `geo.coord.plot` |
| `geometry.b8` | geometry | `geo.coord.normal_line` | 24 | `geo.coord.dot` |
| `graph_theory.b1` | graph_theory | `graph.adjacency` | 5 | `linalg.vector.add` |
| `graph_theory.b3` | graph_theory | `graph.matrix_tree` | 11 | `graph.adjacency` |
| `linear_algebra.b0` | linear_algebra | `linalg.vector.concept` | 2 | none |
| `linear_algebra.b11` | linear_algebra | `linalg.stab.componentwise` | 33 | `linalg.stab.residual_bound` |
| `machine_learning.b6` | machine_learning | `ml.causal.ate` | 18 | `ml.causal.counterfactual` |
| `number_theory.b2` | number_theory | `nt.basics.divisibility` | 8 | `arith.mult.tables` |
| `number_theory.b7` | number_theory | `nt.analytic.bias` | 21 | `nt.analytic.dirichlet_l`, `nt.adv.prime_counting` |
| `numerical_analysis.b2` | numerical_analysis | `numa.pde.crank_nicolson` | 6 | `numa.pde.implicit_heat` |
| `numerical_analysis.b6` | numerical_analysis | `numa.interp.lagrange` | 20 | none |
| `numerical_analysis.b14` | numerical_analysis | `numa.stochastic.gibbs` | 42 | `numa.stochastic.metropolis` |
| `prealgebra.b2` | prealgebra | `ratio.basics.concept` | 8 | `arith.div.concept` |
| `precalculus.b6` | precalculus | `precalc.binomial_theorem` | 20 | none |
| `statistics.b2` | statistics | `stat.data.mean` | 8 | none |
| `trigonometry.b5` | trigonometry | `trig.adv.vector_projection` | 15 | `trig.adv.law_sines` |

## Why they occur

1. **Domain boundary.** The first concept in a domain is often alone at depth
   0 to 5 because its neighbours in the DAG belong to another domain. Merging
   across domains would break the domain partition.
2. **Sparse advanced band.** A band can contain one concept because the next
   depth jumps by more than three. Merging with the previous band can join a
   concept with a distant prerequisite.
3. **Foundational isolated concept.** A root concept such as
   `linalg.vector.concept` has no prerequisite and few peers at its depth.

None of these is a data-entry mistake.

## Options

### Option A: keep the singleton as an explicit exception

Merge nothing. Record the 21 in the unit data or the validator as accepted
singletons with a reason. The validator would stop calling them anomalies but
would still fail on a new, unexplained singleton.

Consequence: one quiz can cover one concept in these 21 cases. That is a real
departure from the "no quiz per concept" rule, but it is visible and bounded.

### Option B: merge each singleton into an adjacent unit

Merge downward where the prerequisite is in the previous band, upward where the
singleton is the prerequisite for the next band. Never merge across domains.

Consequence: some units span a large depth range and assess concepts that are
not taught together. The quiz may test a prerequisite the learner has not
reached or a concept the learner has not studied.

### Option C: change band width

A smaller band width creates more singletons, not fewer. A larger band width
reduces them but makes every unit broader and the assessment less targeted. Band
width is already the open decision in ADR-046 D3, not a settled policy.

## Recommendation

Use Option A for this release. Keep the 21, add a reasoned exception list and
make the validator distinguish an accepted singleton from a new one. Revisit
band width in the next curriculum pass with learning-outcome evidence, not as a
mechanical merge.

Do not merge any unit until the product owner records a decision. A merge
changes what learners are assessed on and is not a test-only fix.

## Reproduction

```
go run ./cmd/validate-mastery-units --strict
python3 - <<'PY'
import json
d = json.load(open('data/mastery_units.json'))
for u in d['units']:
    if len(u['concept_ids']) == 1:
        print(u['id'], u['concept_ids'][0])
PY
```
