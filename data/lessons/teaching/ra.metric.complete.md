# Completeness

**Complete metric space:** one in which every Cauchy sequence converges to a point of the space; completeness is what the rationals lack and the reals have.

## Completeness as an axiom

A metric space is complete when every Cauchy sequence in it converges to a point of the space. Completeness is not a topological property: two equivalent metrics can give the same open sets while one is complete and the other is not, since the metric itself, not just its topology, decides which sequences are Cauchy. On the line completeness is equivalent to the least upper bound property, and the real line with the usual metric is complete. The rationals with the usual metric are not, which is why they are enlarged to the reals.

## Completions and subspaces

Every metric space has a completion, the smallest complete space containing it, built from the Cauchy sequences modulo the relation of having distance tending to zero. The property of a subspace is not automatic: a closed subset of a complete space is complete, because the limit of a Cauchy sequence stays in the closed set, while an open subset such as the interval from zero to one in the line is not complete. Completeness is therefore inherited by closed subsets and by products, and it can always be obtained by completion.

## Uses

Completeness is what turns an approximation into existence: a sequence of better and better candidates converges precisely when the space is complete. The contraction mapping principle and the existence theorems for differential equations depend on it, as does the Baire category theorem. In each case a Cauchy sequence of approximate solutions is produced and completeness supplies the actual solution, which is the pattern behind numerical analysis as much as behind pure existence proofs.

## Theorem (Closed subsets of a complete space are complete)

Let $(X,d)$ be complete and $F \subseteq X$ closed. Then $F$ with the restricted metric is complete.

## Proof

Let $(x_n)$ be Cauchy in $F$. It is Cauchy in $X$, so it converges to some $x \in X$ by completeness. Since $x_n \in F$ for all $n$ and $F$ is closed, the limit lies in $F$: were $x \notin F$, the open set $X \setminus F$ would contain a ball about $x$, which the sequence would eventually enter, contradicting $x_n \in F$. So the sequence converges in $F$.

## Worked example

Show $[0,1]$ is complete.

**Step 1.** $\mathbb{R}$ is complete.

**Step 2.** $[0,1]$ is closed, being the complement of $(-\infty,0) \cup (1,\infty)$.

**Step 3.** A Cauchy sequence in $[0,1]$ converges in $\mathbb{R}$ to a limit, and closedness places that limit back in $[0,1]$.

**Answer.** $[0,1]$ is complete.

**Check.** The sequence $x_n = 1 - 1/n$ is Cauchy in $[0,1]$ with limit $1 \in [0,1]$, whereas in $(0,1)$ the same sequence has no limit in the space.

### Counterexample

Completeness is a property of the space, not of the sequence, and a closed subset of an incomplete space need not be complete either. In $\mathbb{Q}$, the set $\{q : q^2 < 2, q > 0\}$ is closed in $\mathbb{Q}$ and bounded, but it is not complete: its decimal truncations form a Cauchy sequence with no rational limit.
