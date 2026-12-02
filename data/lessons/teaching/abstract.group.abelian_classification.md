# Classification of finite abelian groups

## Prime Power Pieces

Every finite abelian group decomposes into cyclic groups of prime power order.

The decomposition is unique up to reordering of the factors.

This is the structure theorem for finite abelian groups.

## Counting the Types

The number of abelian groups of order p to the n equals the number of partitions of n.

For a general order, multiply the counts attached to the prime exponents.

The classification problem becomes a small combinatorial calculation.

## Invariant Factors

The invariant factor form orders the cyclic factors so that each order divides the next.

The elementary divisor form keeps the prime powers separate.

Converting between the two forms is a reliable check on the decomposition.

To classify groups of a given order, factor the order and write the exponent of each prime. The number of partitions of each exponent gives the number of types. Multiply those counts to obtain the total for the order.

Two groups of the same order can have different decompositions, so the count is a count of isomorphism types. The partition data records those types without listing every element.

## Theorem (Fundamental theorem of finite abelian groups)

Every finite abelian group is a direct product of cyclic groups of prime power order, and the multiset of these orders is unique.

## Proof

Induct on $|G|$. If $G$ has a proper nontrivial subgroup $H$ with $G \cong H \times K$, apply induction to both factors. Existence of such a splitting uses Cauchy's theorem to find an element of maximal order, then shows $G = \langle g\rangle \times K$ for a suitable complement $K$ by choosing $K$ maximal with $\langle g\rangle \cap K = \{e\}$. Uniqueness follows by comparing the counts of elements of order dividing $p^k$ in the two decompositions.

## Worked example

Classify abelian groups of order $72 = 2^3 \cdot 3^2$.

**Step 1.** Partitions of $3$: $3$, $2+1$, $1+1+1$; partitions of $2$: $2$, $1+1$.

**Step 2.** This gives $3 \times 2 = 6$ combinations.

**Step 3.** They are $C_8 \times C_9$, $C_8 \times C_3 \times C_3$, $C_4 \times C_2 \times C_9$, $C_4 \times C_2 \times C_3^2$, $C_2^3 \times C_9$, $C_2^3 \times C_3^2$.

**Answer.** There are exactly six abelian groups of order $72$, up to isomorphism.

**Check.** Each has order $72$ and the partition counts $p(3)p(2) = 3\cdot2 = 6$ match the enumeration, confirming completeness.

### Counterexample

Uniqueness of the decomposition is essential to a classification, and without it the statement would be vacuous. $C_6 \cong C_2 \times C_3$ shows that a cyclic group of composite order splits, so cyclic groups of non-prime-power order are not the atoms; the invariant factors $(6)$ and the elementary divisors $(2,3)$ describe the same group. Only the prime-power factors are unique.
