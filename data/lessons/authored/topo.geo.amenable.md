# Amenable groups

Amenability is the existence of translation-invariant finitely additive means on bounded functions. Abelian and finite groups are amenable, while a free group of rank two is not.

## Abelian groups

Every abelian group is amenable. The group \(\mathbb{Z}^n\) is the standard example, and its Følner sets are large boxes.

## Free groups

A free group of rank at least two is not amenable. The two-generator free group already contains a paradoxical decomposition.

## Finite groups

Every finite group is amenable. The uniform measure is already invariant, so the mean is immediate.

To check your understanding, recognise amenability, recognise non-amenability and use the uniform measure.

Amenability separates lattices from free groups.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (abelian groups are amenable, free groups are not).** A discrete group $G$ is amenable if it carries a finitely additive left-invariant probability measure on all subsets, equivalently if for every finite $F \subseteq G$ and $\epsilon > 0$ there is a finite nonempty $A \subseteq G$ with $|FA \triangle A| \le \epsilon|A|$ (a Følner set). Every abelian group is amenable; $F_2$, the free group on two generators, is not.

## Proof

Abelian case: let $G = \mathbb{Z}^d$ and $A_n = [-n,n]^d \cap \mathbb{Z}^d$. For a finite $F \subseteq [-m,m]^d$ and $n > m$, the set $FA$ is contained in $[-(n+m), n+m]^d$ and contains $[-(n-m), n-m]^d$, so $|FA \triangle A| \le |[-(n+m),n+m]^d| - |[-(n-m),n-m]^d| = (2n+2m+1)^d - (2n-2m+1)^d$, which is $O(n^{d-1})$ while $|A| = (2n+1)^d$. The ratio tends to $0$ as $n \to \infty$, giving Følner sets; a general abelian group is a quotient of a direct sum of copies of $\mathbb{Z}$ by a subgroup, and amenability passes to quotients and direct limits, so every abelian group is amenable.

Free group: suppose a finitely additive invariant measure $\mu$ on all subsets of $F_2 = \langle a, b \rangle$ with $\mu(F_2) = 1$ existed. Let $S(x)$ be the set of reduced words beginning with $x \in \{a, a^{-1}, b, b^{-1}\}$. The four sets $S(a), S(a^{-1}), S(b), S(b^{-1})$ are disjoint, and their union is $F_2 \setminus \{e\}$, so their measures sum to $1$. But $a^{-1}S(a) = F_2 \setminus S(a^{-1})$: multiplying a word starting with $a$ on the left by $a^{-1}$ cancels the first letter and yields every word not starting with $a^{-1}$. Invariance gives $\mu(S(a)) = \mu(a^{-1}S(a)) = 1 - \mu(S(a^{-1}))$, and similarly for $b$. Adding the two equations, $\mu(S(a)) + \mu(S(b)) = 2 - \mu(S(a^{-1})) - \mu(S(b^{-1}))$, so the total measure of the four sets is $2$, contradicting that it is $1$.

## Worked example

Test Følner sets for $\mathbb{Z}$ with $F = \{-1, 0, 1\}$.

**Step 1.** Take $A_n = \{0, 1, \dots, n-1\}$, so $|A_n| = n$.

**Step 2.** $FA_n = \{-1, 0, \dots, n\}$, with $n + 2$ elements.

**Step 3.** The symmetric difference is $\{-1, n\}$, of size $2$.

**Step 4.** So $|FA_n \triangle A_n|/|A_n| = 2/n \to 0$.

**Answer.** $A_n$ is a Følner sequence for $\mathbb{Z}$ with any fixed finite $F$, and the same computation in $\mathbb{Z}^d$ with boxes gives ratio $O(1/n)$.

**Check.** For the specific $F$ above and $n = 100$ the ratio is $0.02$, and for $\epsilon = 0.01$ it suffices to take $n = 200$.

### Counterexample

$F_2 = \langle a, b \rangle$ has no Følner sequence, so the Følner criterion fails as badly as possible. Let $S = \{a, a^{-1}, b, b^{-1}\}$ and let $A \subseteq F_2$ be finite and nonempty. Its Cayley graph is the $4$-regular tree. The subgraph induced on $A$ is a forest with $c \ge 1$ components, so it has $|A| - c$ edges; summing degrees over $A$ in the whole tree gives $4|A| = 2(|A| - c) + \partial A$, where $\partial A$ is the number of edges from $A$ to its complement, hence $\partial A = 2|A| + 2c \ge 2|A| + 2$. Each vertex outside $A$ has at most $4$ neighbours in $A$, so $|SA \setminus A| \ge (2|A|+2)/4 = (|A|+1)/2$. Therefore $|SA \triangle A| \ge |SA\setminus A| \ge (|A|+1)/2$, and the ratio is at least $1/2$ for every finite $A$. Taking $\epsilon = 1/4$ with $F = S$ shows no finite set can be approximately invariant, so $F_2$ is not amenable, even though its boundary action is transitive.
