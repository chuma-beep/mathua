# Uniform spaces

Uniform spaces studies a uniform space abstracts the idea of points being uniformly close without a metric. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Entourages

Entourages starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Uniform continuity

Uniform continuity carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Completion

Completion interprets the result and checks it against the definition. Compare with a second example and state what the answer means in uniform spaces.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** A uniform space is complete if and only if every Cauchy filter converges. Every metric space carries a uniformity with entourages $U_\varepsilon = \{(x,y) : d(x,y) < \varepsilon\}$, and it is complete for that uniformity exactly when every Cauchy sequence converges.

## Proof

If every Cauchy filter converges, take a Cauchy sequence: its tail filter is Cauchy, so it converges, and a sequence converging to $x$ has $d(x_n, x) \to 0$. Conversely, if every Cauchy sequence converges, let $\mathcal{F}$ be a Cauchy filter. For each $n$ choose $F_n \in \mathcal{F}$ of diameter below $1/n$ and a point $x_n \in F_n$. The sequence $(x_n)$ is Cauchy because $F_{\min(m,n)}$ contains both points and has small diameter, so it converges to some $x$. Every neighbourhood of $x$ meets $F_n$ for large $n$, and $F_n$ has diameter below $1/n$, so $F_n$ lies inside that neighbourhood; hence $\mathcal{F} \to x$.

## Worked example

Take $\mathbb{R}$ with $d(x,y) = |x - y|$ and the sequence $x_n = 1 + 1/n$.

**Step 1.** For $m, n \ge N$, $|x_m - x_n| \le 2/N$, so the sequence is Cauchy.

**Step 2.** The candidate limit is $1$, and $|x_n - 1| = 1/n \to 0$.

**Answer.** The sequence converges to $1$, consistent with completeness of $\mathbb{R}$.

**Check.** The same sequence in the uniform space $(0,1]$ with the subspace uniformity has no limit, because $1 \notin (0,1]$; the subspace of a complete space need not be complete.

### Counterexample

On $C[0,1]$ the uniformity of pointwise convergence has entourages determined by finitely many points. The functions $f_n$ that are $0$ on $[0, 1/2 - 1/n]$, rise linearly to $1$ at $1/2$, and stay $1$ afterwards are Cauchy pointwise but converge only to the discontinuous step function, which is not in $C[0,1]$. The sup-norm uniformity on the same set is complete. Completeness is a property of the uniformity, not of the underlying set.
