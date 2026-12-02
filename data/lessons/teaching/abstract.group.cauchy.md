# Cauchy's theorem for groups

Cauchy's theorem for groups is part of the abstract algebra curriculum. This lesson develops the idea in three sections, from the defining picture through the main computation to the interpretation.

## The Theorem

Cauchy's theorem states that if a finite group G has order n and a prime p divides n, then G contains an element of order p. The element need not be unique, and the subgroup it generates has order p by Lagrange's theorem. The result is a converse of the elementary fact that the order of an element divides the order of the group.

The theorem is weaker than the full Sylow theorems but much easier to state. It guarantees at least one element of each prime order, not a subgroup of the largest possible prime power. For a group of order 12, for example, it guarantees elements of orders 2 and 3, while Sylow theory describes the subgroups of orders 4 and 3.

The proof can be built from the class equation or from a group action on ordered tuples. The action approach counts tuples whose entries multiply to the identity and shows that the number of fixed tuples is divisible by p. A fixed tuple with all entries equal gives the required element.

## Prime Divisors

The number of distinct prime divisors of the group order is the number of different prime orders that Cauchy guarantees. For n = 60 = 2^2 times 3 times 5, the theorem guarantees elements of orders 2, 3 and 5. It does not guarantee elements of orders 4 or 6, because those are not prime.

The largest prime divisor gives the largest prime order that must appear. This is often useful in a quick existence question. A group of order 100 = 2^2 times 5^2 must contain an element of order 5, and the largest guaranteed prime order is 5, not 25.

Counting prime divisors is a matter of factoring n and discarding repeated factors. The exponent of a prime does not change the count, because the theorem asks for an element of order p rather than p to a power. That distinction is the most common source of errors in exercises.

## Prime Power Groups

A group whose order is p^k for a prime p is called a p-group. In such a group the only prime divisor is p, so Cauchy guarantees an element of order p. The centre of a nontrivial p-group is also nontrivial, which follows from the class equation and is a separate but related result.

Not every element of a p-group has order p. An element can have order p^2 or higher, up to p^k. The theorem only promises that at least one element has the smallest nontrivial prime order. For a cyclic group of order p^k there is exactly one subgroup of order p, and its non-identity elements all have order p.

If the order is written as p^k, the exponent k counts repeated prime factors. Finding it is the same as finding the exponent in the prime factorisation. For n = 81 = 3^4, the group is a 3-group and Cauchy guarantees an element of order 3, while the exponent of the group order is 4.

## Theorem (Cauchy's theorem for finite groups)

If a prime $p$ divides $|G|$, then $G$ has an element of order $p$.

## Proof

Consider $X = \{(g_1, \ldots, g_p) : g_1\cdots g_p = e\}$, of size $|G|^{p-1}$, divisible by $p$. The cyclic group $C_p$ acts by cyclic rotation of the entries, and rotation preserves the product condition. Orbits have size $1$ or $p$; those of size $1$ are constant tuples $(g,\ldots,g)$ with $g^p = e$. Since $p$ divides $|X|$ and the size-$p$ orbits contribute multiples of $p$, the number of fixed points is divisible by $p$, so besides $(e,\ldots,e)$ there is another, giving $g \ne e$ with $g^p = e$.

## Worked example

Use Cauchy to show a group of order $6$ has elements of orders $2$ and $3$.

**Step 1.** The primes $2$ and $3$ divide $6$.

**Step 2.** Cauchy gives $a$ with $a^2 = e$ and $b$ with $b^3 = e$, both nonidentity.

**Step 3.** The subgroup $\langle b\rangle$ has index $2$, hence is normal.

**Answer.** Any group of order $6$ has a normal subgroup of order $3$ and an element of order $2$.

**Check.** Both $C_6$ and $S_3$ satisfy this, and in $S_3$ the normal subgroup of order $3$ is $A_3$ with the transpositions providing the order-$2$ elements.

### Counterexample

Cauchy's theorem is special to primes. A divisor of $|G|$ that is composite need not be realised: $A_4$ has order $12$ and no element of order $6$, even though $6$ divides $12$. A hypothetical element of order $6$ would be a 6-cycle, which is odd, so it cannot lie in $A_4$; the prime case survives because the proof uses only the cyclic action of $C_p$.
