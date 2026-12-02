# Cardinal arithmetic

Two sets have the same cardinal when a bijection joins them. Cardinal arithmetic studies the operations of disjoint union and Cartesian product on these sizes.

## Cardinal numbers

The cardinal of a finite set is its number of elements. The cardinal of the natural numbers is \(\aleph_0\), and the evens also have cardinal \(\aleph_0\) because \(n \mapsto 2n\) is a bijection. A set is countable exactly when it is finite or has cardinal \(\aleph_0\).

## Sums and products

The sum \(|A| + |B|\) is the cardinal of the disjoint union. The product \(|A| \cdot |B|\) is the cardinal of \(A \times B\). For infinite cardinals both operations collapse to the larger factor: \(\aleph_0 + \aleph_0 = \aleph_0\), and \(\aleph_0 \cdot \aleph_0 = \aleph_0\). The grid of pairs of naturals is countable by diagonals, so the product of two countable sets is countable.

## Counting the continuum

The real numbers have cardinal \(2^{\aleph_0}\), the cardinal of the power set of the naturals. The interval \((0,1)\) alone has this cardinal, since a tangent substitution bijects it with the line. Addition and multiplication fix it: \(2^{\aleph_0} + 2^{\aleph_0} = 2^{\aleph_0}\), and the plane has the same cardinal as the line. Whether \(2^{\aleph_0}\) is \(\aleph_1\) is independent of the usual axioms.

Cardinal arithmetic counts without ordering, and its laws show that infinity absorbs the operations that enlarge finite sets.

## Theorem (Cantor's theorem)

For every set $A$ there is an injection $A \to \mathcal{P}(A)$ but no surjection $A \to \mathcal{P}(A)$. Hence $|A| < |\mathcal{P}(A)|$ strictly.

## Proof

The map $a \mapsto \{a\}$ is injective. Suppose $f : A \to \mathcal{P}(A)$ were surjective and put $D = \{a \in A : a \notin f(a)\}$. The set $D$ is a subset of $A$, so by surjectivity $D = f(a_0)$ for some $a_0$. If $a_0 \in D$ then by the definition of $D$, $a_0 \notin f(a_0) = D$, a contradiction; if $a_0 \notin D$ then $a_0 \notin f(a_0)$, so $a_0 \in D$, again a contradiction. Both cases fail, so no such $f$ exists.

## Worked example

Take $A = \{1,2,3\}$ and the map $f(a) = \{a\}$ followed by every set containing $1$.

**Step 1.** $|\mathcal{P}(A)| = 2^3 = 8$.

**Step 2.** The diagonal set is $D = \{a : a \notin f(a)\}$.

**Step 3.** Since $1 \in f(1)$ and $2 \notin f(2)$, $3 \notin f(3)$ when those sets are singletons, $D = \{2,3\}$.

**Answer.** $\{2,3\}$ is a subset of $A$ no value of this particular $f$ names.

**Check.** $\{2,3\}$ has two elements, so it is not any $\{a\}$, confirming the diagonal escapes the range.

### Counterexample

The temptation is to read the argument as a statement about a universal set, and that fails: there is no set $V$ of all sets, because $\mathcal{P}(V)$ would have to be a subset of $V$ while Cantor's theorem gives $|\mathcal{P}(V)| > |V|$. Russell's paradox is the same failure in membership form: $\{x : x \notin x\}$ cannot exist.
