# Compactness

**Compact:** a metric space in which every open cover has a finite subcover; compactness upgrades local information to global, and on the line it means closed and bounded.

## The finite subcover property

A collection of open sets covers a space when every point lies in at least one of them. The space is compact when every such cover, however large or irregular, contains finitely many members that already cover the whole space. The definition is abstract but exactly right: it is the property that lets a local statement at each point be combined into a global one, because the finitely many members of the subcover can be handled one at a time. The empty set is compact, and the closed bounded intervals of the line are the model examples.

## Compact and sequentially compact

In a metric space, compactness is equivalent to sequential compactness: every sequence has a subsequence converging to a point of the space. The proof that compactness gives a subsequence uses the finite subcover to show a sequence cannot keep a positive distance from every point, and the converse assembles a finite subcover from the failure of sequential compactness. This equivalence is what makes compactness usable, because a convergent subsequence is usually easier to produce than a finite subcover, by the Bolzano-Weierstrass theorem on the line.

## Continuity and closed bounded

A continuous real-valued function on a compact space is bounded and attains its maximum and minimum, because the continuous image of a compact space is compact and a compact subset of the line is closed and bounded. On the line the Heine-Borel theorem identifies the compact sets as exactly the closed bounded ones, so the extreme value theorem of the calculus is the statement that a closed bounded interval is compact. In a general metric space compact sets are always closed and bounded, but the converse can fail without the extra structure of Euclidean space.

## Theorem (The continuous image of a compact space is compact)

If $X$ is compact and $f : X \to Y$ continuous, then $f(X)$ is compact.

## Proof

Let $\{V_i\}$ be an open cover of $f(X)$. Each $f^{-1}(V_i)$ is open in $X$ by continuity, and they cover $X$ because every $x$ has $f(x) \in V_i$ for some $i$. Compactness gives a finite subcover $f^{-1}(V_{i_1}), \ldots, f^{-1}(V_{i_n})$. For $y \in f(X)$ there is $x$ with $f(x) = y$, and $x \in f^{-1}(V_{i_j})$ for some $j$, so $y \in V_{i_j}$. Hence the corresponding $V_{i_j}$ cover $f(X)$.

## Worked example

Show $f(x) = x^2$ attains a maximum and minimum on $[-1,2]$.

**Step 1.** $[-1,2]$ is closed and bounded in $\mathbb{R}$, hence compact.

**Step 2.** $x^2$ is continuous, so its image is compact, hence closed and bounded, and therefore contains its supremum and infimum.

**Step 3.** On $[-1,2]$ the values run from $0$ at $x = 0$ to $4$ at $x = 2$.

**Answer.** The minimum is $0$ at $x = 0$ and the maximum is $4$ at $x = 2$.

**Check.** $f(-1) = 1 < 4 = f(2)$, and $f(0) = 0$ is the smallest square possible, so the extreme value theorem is confirmed concretely.

### Counterexample

Compactness is needed, and dropping it kills the conclusion. On $(0,1)$ the continuous function $x$ has no maximum and no minimum: its image is $(0,1)$, which is bounded but not closed and not compact. The same function on $[0,1]$ attains both, and the single missing endpoint is the entire difference.
