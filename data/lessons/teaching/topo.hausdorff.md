# Hausdorff Spaces

**Hausdorff space:** A space $X$ is Hausdorff (or $T_2$) if any two distinct points $x$ and $y$ have disjoint open neighbourhoods $U$ of $x$ and $V$ of $y$. Hausdorff separation makes limits unique.

## Definition

Test the indiscrete topology on the set $\{a, b\}$:

1. The only opens are the empty set and the whole $\{a, b\}$.
2. Any neighbourhood of $a$ is the whole set, and any neighbourhood of $b$ is the whole set.
3. Those neighbourhoods intersect, so $a$ and $b$ admit no disjoint pair: not Hausdorff.

So the axiom has teeth: with too few opens, distinct points cannot be pulled apart.

## Examples and non-examples

Separate two points in the cofinite topology on $\mathbb{R}$:

1. Take distinct $x$ and $y$; any opens $U$ around $x$ and $V$ around $y$ miss only finitely many points each.
2. The union of the two finite missed sets is finite, so $U$ and $V$ share all but finitely many reals.
3. Hence $U$ meets $V$: separation fails, and the cofinite topology is not Hausdorff.

So metric and discrete spaces pass easily, while indiscrete and cofinite topologies fail for lack of disjoint opens.

## Metric spaces are Hausdorff

Separate distinct $x, y$ in a metric space with distance $d$:

1. Set $r = d(x, y)/2$, a positive radius since $x$ and $y$ differ.
2. Take the balls $B$ around $x$ and $C$ around $y$, both of radius $r$.
3. By the triangle inequality no point sits within $r$ of both, so $B$ and $C$ are disjoint.

So every metric space is Hausdorff: the metric itself builds the separating neighbourhoods.

## Theorem

**Theorem.** Let $X$ be Hausdorff. Then every compact subspace of $X$ is closed, and every point and every compact subspace not containing it can be separated by disjoint open sets. Consequently a compact Hausdorff space is normal.

## Proof

Let $K \subseteq X$ be compact and $x \notin K$. For each $y \in K$, Hausdorffness gives disjoint open $U_y \ni x$ and $V_y \ni y$. The sets $V_y$ cover $K$, so finitely many, say $V_{y_1}, \dots, V_{y_n}$, cover it. Put $V = \bigcup_i V_{y_i}$ and $U = \bigcap_i U_{y_i}$. Both are open, $x \in U$, $K \subseteq V$, and $U \cap V = \varnothing$ because a point of $U$ lies in every $U_{y_i}$ and hence in none of the $V_{y_i}$.

Now $x$ lies in the open set $X \setminus K$: for each $x \notin K$ the construction supplies a neighbourhood $U$ of $x$ disjoint from $K$. Hence $X \setminus K$ is open and $K$ is closed. Normality of a compact Hausdorff space follows by applying the same separation with $K$ in place of the point, using compactness twice.

## Worked example

Let $X = \mathbb{R}$ and $K = [0,1]$.

**Step 1.** $\mathbb{R}$ is Hausdorff, and $K$ is compact by Heine-Borel.

**Step 2.** Take $x = 2 \notin K$. Separate by $U = (1.5, 3)$ and $V = (-1, 1.25)$, which are disjoint and contain $x$ and $K$.

**Step 3.** The theorem's compactness is needed for the finite subcover: for $K = (0,1)$, which is not compact, the point $x = 0$ lies in the closure and cannot be separated from $K$.

**Answer.** $[0,1]$ is closed in $\mathbb{R}$, as the theorem predicts, and the separation is explicit.

**Check.** $\mathbb{R} \setminus [0,1] = (-\infty,0) \cup (1,\infty)$ is open, confirming closedness directly.

### Counterexample

Hausdorffness is essential. Let $X$ be $\mathbb{R}$ with the cofinite topology. It is not Hausdorff, since any two non-empty open sets meet. The subset $K = [0,1]$ is compact: any open cover by cofinite sets has a finite subcover, because one member already omits only finitely many points. But $K$ is not closed, since its complement is infinite and not open. So compact subsets of a non-Hausdorff space need not be closed.
