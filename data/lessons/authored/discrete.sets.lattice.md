# Lattices

A lattice is a partially ordered set in which every pair of elements has a least upper bound and a greatest lower bound. Meet and join are the two binary operations those bounds define.

## Meet and join

The join \(a\vee b\) is the least element above both, and the meet \(a\wedge b\) is the greatest element below both. Both must exist for every pair.

## Algebraic laws

Meet and join are commutative, associative and idempotent, and they absorb each other. Those identities can replace the order definition.

## Distributivity

A distributive lattice satisfies \(a\wedge(b\vee c)=(a\wedge b)\vee(a\wedge c)\). Boolean algebras are the complemented distributive case.

To check your understanding, find the least upper bound, apply absorption and distribute meet over join.

A lattice is an order with two canonical binary operations. The algebraic identities and the order definition describe the same structure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (finite meets and joins exist by induction)

In a lattice, every non-empty finite subset has a greatest lower bound and a least upper bound.

## Proof

Binary meets exist by definition. Induct on the size $n$ of the finite set $S$. For $n=1$ the single element is its own meet. For $n>1$ write $S = T\cup\{x\}$ with $|T| = n-1$; by induction $T$ has a meet $t$, and then $t\wedge x$ is a lower bound of $S$ because it lies below $t$ and below $x$, and any lower bound $z$ of $S$ satisfies $z\le t$ and $z\le x$, hence $z\le t\wedge x$. So $t\wedge x$ is the greatest lower bound. The join case is dual, exchanging $\le$ with $\ge$.

## Worked example

Let $L$ be the positive divisors of $12$ ordered by divisibility, with meet $\gcd$ and join $\operatorname{lcm}$.

**Step 1.** Compute $\gcd(4,6) = 2$ and note $2$ divides both and every common divisor divides $2$.

**Step 2.** Compute $\operatorname{lcm}(4,6) = 12$, which is divisible by both and divides every common multiple within $L$.

**Step 3.** Observe the order is not total: neither $4$ nor $6$ divides the other, so $L$ is a lattice that is not a chain.

**Answer.** The meet of $4$ and $6$ is $2$ and the join is $12$; both exist inside $L$.

**Check.** $\gcd(2,4) = 2$ and $\operatorname{lcm}(2,4) = 4$, consistent with $2\le 4$ in the divisibility order.

### Common mistake

Assuming every finite poset is a lattice. Take $\{a,b,c\}$ with $a<b$ and $a<c$ and no relation between $b$ and $c$: the pair $\{b,c\}$ has the lower bound $a$ but also needs a greatest one, and there is no element above $a$ and below both $b$ and $c$, so the join does not exist.
