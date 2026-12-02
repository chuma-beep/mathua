# Urysohn Metrization Theorem

**Urysohn metrization:** Every second-countable regular Hausdorff space is metrizable. Three topological hypotheses buy a compatible metric; in particular compact Hausdorff plus second-countable implies metrizable.

## Worked: the interval is metrizable

Check [0, 1] against the three hypotheses:

1. Hausdorff: distinct points separate by disjoint subintervals.
2. Regular: a point and a disjoint closed set separate by shrinking intervals around each.
3. Second-countable: intervals with rational endpoints form a countable base.

So [0, 1] satisfies all three hypotheses, and the usual absolute-value metric is the compatible one.

## Worked: embedding into Hilbert space

See where the metric comes from for a general $X$:

1. Regularity plus countability yields countably many Urysohn functions $f_n:X\to[0, 1]$.
2. Assemble them into $F(x)=(f_1(x), f_2(x)/2, \dots)$ landing in the Hilbert cube.
3. $F$ is an embedding, and the cube is metric, so $X$ inherits a metric from it.

So second-countability plus regularity builds the embedding, and the metric is pulled back from the ambient cube.

## When metrizability fails

Test the Sorgenfrey line (lower-limit topology):

1. It is regular and Hausdorff: half-open intervals separate points from closed sets.
2. But it has no countable base: each $[x, x+e)$ forces uncountably many distinct basic opens.
3. Hence the three-hypothesis package breaks, and indeed no metric gives this topology.

So countable base is essential: without it, regularity plus Hausdorff cannot produce a metric.

## Theorem

**Theorem (Urysohn metrization).** Every regular space with a countable base is metrizable.

## Proof sketch with the essential steps.

Let $\mathcal{B}=\{B_n\}$ be a countable base. For each pair $(m,n)$ with $\overline{B_m}\subseteq B_n$, regularity and Urysohn's lemma give a continuous $g_{mn} : X \to [0,1]$ that is $1$ on $\overline{B_m}$ and $0$ outside $B_n$. There are countably many such pairs, so enumerate the resulting functions as $g_1,g_2,\dots$ and define
$$ G : X \to [0,1]^{\mathbb{N}}, \qquad G(x) = (g_1(x)/1,\, g_2(x)/2,\, g_3(x)/3,\dots). $$
The series converges uniformly, so $G$ is continuous into the Hilbert cube. It is injective: if $x \ne y$, choose $B_n$ containing $x$ with $y \notin B_n$, then $B_m$ with $x \in B_m$ and $\overline{B_m}\subseteq B_n$, and the corresponding $g_{mn}$ separates $x$ from $y$.

Finally $G$ is an embedding: a continuous injection from a compact space is an embedding, and in general one shows $G$ is open onto its image using the same basis pairs. A subspace of the metrizable Hilbert cube is metrizable, so $X$ is metrizable. $\square$

## Worked example

Apply the theorem to $S^1$.

**Step 1.** $S^1$ is Hausdorff (a subspace of $\mathbb{R}^2$) and regular, since metric spaces are normal.

**Step 2.** A countable base is given by arcs with rational endpoints, for instance the intersections of $S^1$ with rectangles having rational corners.

**Step 3.** The theorem therefore gives an embedding of $S^1$ into the Hilbert cube and a compatible metric.

**Answer.** $S^1$ is metrizable, and the theorem supplies a metric even if the obvious arclength metric were unknown.

**Check.** The arclength metric is equivalent to the subspace metric from $\mathbb{R}^2$, and both generate the same topology, which is the content of "metrizable": some metric exists, not a particular one.

### Counterexample

The Sorgenfrey line is separable, first countable and regular, yet not metrizable: if it were metrizable, separability would give a countable base by the basis theorem for metric spaces, but no countable family of half-open intervals generates the topology, since each point $x$ needs a basic set with infimum exactly $x$ and there are uncountably many such constraints. Separability plus regularity is therefore not enough: the countable base must be assumed, not derived.
