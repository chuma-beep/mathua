# Compactness and Heine-Borel

**Compactness:** a set is compact when every collection of open sets that covers it contains a finite subcollection that already covers it; on the real line this is the same as being closed and bounded.

## Open covers

An open cover of a set is a collection of open sets whose union contains the set. The set is compact when every such cover, however large or awkward, can be trimmed to finitely many of its sets that still cover the set. This finite-subcover property is the abstract form of the closed bounded condition and it is what makes compact sets behave like finite sets: a continuous function on a compact set is bounded and attains its bounds, and sequences in a compact set have convergent subsequences.

## Heine-Borel

On the real line the abstract definition collapses to something concrete. The Heine-Borel theorem says a subset of the reals is compact exactly when it is closed and bounded. The closed bounded intervals are the model compact sets, and this equivalence is why the extreme value theorem asks for a closed bounded interval: that is precisely the hypothesis of compactness in disguise. In higher-dimensional spaces the same equivalence holds, though not in every metric space.

## Sequential compactness

Compactness has a sequential face: a set is sequentially compact when every sequence drawn from it has a subsequence converging to a point still inside the set. For subsets of the real line, compact, sequentially compact, and closed and bounded all describe the same sets, and the Bolzano-Weierstrass theorem is the statement that closed bounded sets are sequentially compact. The limit must stay inside the set, which is what closedness supplies, and the existence of a convergent subsequence is what boundedness supplies.

## Theorem (Heine–Borel)

A subset of $\mathbb{R}^n$ is compact if and only if it is closed and bounded.

## Proof

A compact subset is bounded because the balls of radius $k$ about the origin cover it and a finite subcover gives a bound; it is closed because a limit point outside the set would have a sequence in the set converging to it, and compactness forces the limit into the set. Conversely let $K$ be closed and bounded, so $K \subseteq [-M,M]^n$. The box is a product of compact intervals, hence compact by Tychonoff for finite products, and a closed subset of a compact space is compact.

## Worked example

Decide whether $S = \{(x,y) : x^2 + y^2 \le 1\} \cup \{(2,0)\}$ is compact.

**Step 1.** $S$ is bounded: every point has norm at most $2$.

**Step 2.** $S$ is closed: it is the union of a closed disc and a point, both closed, and a finite union of closed sets is closed.

**Step 3.** By Heine–Borel $S$ is compact.

**Answer.** $S$ is compact.

**Check.** Every sequence in $S$ either eventually lies near the disc, where Bolzano–Weierstrass gives a convergent subsequence, or repeats $(2,0)$; in both cases a convergent subsequence exists inside $S$.

### Counterexample

Both hypotheses are needed. The set $(0,1)$ is bounded but not closed, and it is not compact: $x_n = 1/n$ has no convergent subsequence inside it. The set $\mathbb{Z}$ is closed but unbounded, and it is not compact: the sequence $1, 2, 3, \ldots$ has no convergent subsequence. In $\mathbb{R}^n$ these are the only two ways to fail.
