# The Frattini subgroup

The Frattini subgroup is the intersection of all maximal subgroups. Its elements are the non-generators, which no minimal generating set can contain.

## Definition

\(\Phi(G)\) is normal, and for a finite \(p\)-group it equals \(G^p[G,G]\).

## Non-generators

A set generates \(G\) together with a Frattini element exactly when it generates \(G\) without it.

## Quotient

For a cyclic group of order \(p^k\), the quotient by \(\Phi(G)\) has order \(p\).

To check your understanding, intersect maximals, remove one element and compute the order.

The Frattini subgroup controls minimal generating sets.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The Frattini subgroup is the set of nongenerators)

For a finite group $G$, the Frattini subgroup $\Phi(G)$, the intersection of all maximal subgroups, consists exactly of those elements that can be removed from any generating set: $g \in \Phi(G)$ if and only if whenever $G = \langle g, S\rangle$ then $G = \langle S\rangle$.

## Proof

If $g \notin \Phi(G)$ there is a maximal subgroup $M$ with $g \notin M$. Then $\langle g, M\rangle$ is a subgroup strictly containing $M$, hence equal to $G$, while $M \ne G$, so $g$ is a genuine generator. Conversely if $g \in \Phi(G)$ and $G = \langle g, S\rangle$ with $\langle S\rangle \ne G$, extend $\langle S\rangle$ to a maximal subgroup $M$, which contains both $S$ and $g$, hence $G$, a contradiction.

## Worked example

Compute $\Phi(G)$ for a finite $p$-group and check the nongenerator property.

**Step 1.** In a $p$-group every maximal subgroup has index $p$ and is normal, and $\Phi(G) = G^p[G,G]$.

**Step 2.** For $G = C_{p^2}$ the maximal subgroup is $\langle g^p\rangle$, so $\Phi = \langle g^p\rangle$.

**Step 3.** Indeed $g^p$ generates nothing new: if $G = \langle g^p, S\rangle$ then $S$ already generates $G$, since $\langle S\rangle$ contains an element of order $p^2$.

**Answer.** $\Phi(C_{p^2}) = \langle g^p\rangle$, the unique subgroup of order $p$.

**Check.** The quotient $C_{p^2}/\langle g^p\rangle$ has order $p$ and is elementary abelian, as the formula $\Phi = G^p[G,G]$ predicts.

### Counterexample

The nongenerator description fails for infinite groups, where it can be vacuous. In $(\mathbb{Z}, +)$ the maximal subgroups are the subgroups $p\mathbb{Z}$ for primes $p$, whose intersection is $\{0\}$, so $\Phi = \{0\}$; but the element $6$ is a nongenerator in the sense that $\langle 6, S\rangle = \mathbb{Z}$ can hold with $S$ not generating, since $\langle 6, 35\rangle = \mathbb{Z}$ and neither alone does. Finiteness is what makes the maximal-subgroup argument work.
