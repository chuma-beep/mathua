# The Schroder-Bernstein Theorem

## Injections and surjections

Two sets have the same cardinality when a bijection exists between them. Schroder-Bernstein reduces that requirement to two one-way maps: an injection from A into B and an injection from B into A are enough to produce a bijection. The theorem is useful because one-way embeddings are often easy to write down.

For finite sets the statement is immediate from counting. The content lies in the infinite case, where an injection can miss elements and a surjection can repeat them. The proof must manufacture a bijection without assuming that either injection is surjective.

## The Cantor-Bernstein argument

Compose the two injections to obtain a map from A into itself. The image misses some part of A, and iterating the missed part produces a countable chain of subsets. Splitting A into the part that survives the iteration and the part that does not lets the proof use one injection on the first piece and the other on the second.

The construction is sometimes described with a back-and-forth bookkeeping rule. Each element is assigned a direction according to how many inverse steps it can take. Elements with an even history go one way and elements with an odd history go the other, and the resulting map is both injective and surjective.

## Consequences

The theorem shows that the closed interval and the whole real line have the same cardinality, since each embeds into the other. It also gives a convenient way to prove equipotence between sets of very different geometric shape without writing an explicit formula for a bijection.

Schroder-Bernstein is a statement about cardinality, not about order or measure. The interval and the line have equal cardinality even though the interval is bounded. Keeping those notions separate prevents the common mistake of treating a bijection as if it had to preserve distance.

## Theorem (Schröder–Bernstein)

If there are injections $f : A \to B$ and $g : B \to A$, then there is a bijection $h : A \to B$.

## Proof

Let $A_0 = A \setminus g(B)$ and $A_{n+1} = g(f(A_n))$, and let $A_\infty$ be the complement of $\bigcup_n A_n$ in $A$. Define $h$ to be $f$ on $\bigcup_n A_n$ and $g^{-1}$ on $A_\infty$. This is well defined because $g$ is injective. It is injective: $f$ is injective, $g^{-1}$ is injective, and the images $f(A_n) = g^{-1}(A_{n+1})$ and $f(A_\infty)$ are disjoint from each other. It is surjective: $B = f(\bigcup A_n) \cup g(A_\infty)$, since an element $b \notin f(\bigcup A_n)$ has $g(b) \notin A_{n+1}$ for every $n$ and $g(b) \notin A_0$, so $g(b) \in A_\infty$.

## Worked example

Let $A = [0,1]$ and $B = [0,2]$ with $f(x) = x/2$ and $g(y) = y/2$.

**Step 1.** $A_0 = [0,1] \setminus [0,1] = \emptyset$.

**Step 2.** Every $A_n = \emptyset$, so $A_\infty = A$.

**Step 3.** So $h = g^{-1}$ on all of $A$, that is $h(x) = 2x$.

**Answer.** $h(x) = 2x$ is a bijection $[0,1] \to [0,2]$.

**Check.** $h$ is strictly increasing and hits every $y \in [0,2]$ as $y/2 \in [0,1]$, agreeing with the interval lengths $1$ and $2$.

### Counterexample

The naive construction fails. With $A = B = [0,1]$, $f(x) = x/2$ and $g(y) = y/2$, the map "identity where possible, otherwise $f$" gives $h(0) = 0$ and $h(1) = 1/2 = f(1)$, so $h$ misses every point of $(1/2, 1)$ and is not surjective. The chain decomposition exists precisely to decide, point by point, which side of the argument each element belongs to.
