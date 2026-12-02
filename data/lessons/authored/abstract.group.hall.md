# Hall subgroups

A Hall subgroup has order coprime to its index. Hall's theorem says finite solvable groups contain a Hall subgroup for every set of prime divisors.

## Definition

For a set of primes, a Hall subgroup has order built from those primes and index built from the remaining primes.

## Existence

Solvable groups contain Hall subgroups for every prime set, and any two such subgroups are conjugate.

## Counting

The number of Hall subgroups divides the index and is congruent to one modulo each prime in the set.

To check your understanding, split the primes, assume solvability and use the divisibility.

Hall subgroups are the solvable analogue of Sylow subgroups.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Hall subgroups in solvable groups)

Let $G$ be a finite solvable group and $\pi$ a set of primes dividing $|G|$. Then $G$ has a Hall $\pi$-subgroup, that is a subgroup whose order is the $\pi$-part of $|G|$ and whose index is coprime to every prime in $\pi$, and any two such subgroups are conjugate.

## Proof

Induct on $|G|$. If $G$ has a normal subgroup $N$ of index a prime $q$, consider the cases $q \in \pi$ and $q \notin \pi$. In the first case a Hall $\pi$-subgroup of $N$ has order equal to the $\pi$-part of $|G|/q$ times $q$; one extends it by an element of order $q$ generating a complement, using the Schur–Zassenhaus splitting for the coprime action. In the second case a Hall subgroup of $G/N$ pulls back. Conjugacy follows from the same induction together with the conjugacy of complements.

## Worked example

Find a Hall $\{2,3\}$-subgroup of $S_4$.

**Step 1.** $|S_4| = 24 = 2^3\cdot3$, so the $\{2,3\}$-part is all of $|S_4|$.

**Step 2.** The subgroup itself must have order $24$, so it is $S_4$.

**Step 3.** A more informative case: a Hall $\{2\}$-subgroup has order $8$, and $D_4 \le S_4$ is one.

**Answer.** $S_4$ is its own Hall $\{2,3\}$-subgroup, and the Sylow $2$-subgroups are the Hall $\{2\}$-subgroups.

**Check.** The index of $D_4$ in $S_4$ is $3$, coprime to $2$, so the Hall condition holds, and all Sylow $2$-subgroups are conjugate.

### Counterexample

Hall subgroups need not exist outside solvable groups, which is why solvability is the hypothesis. In $A_5$, of order $60$, take $\pi = \{3,5\}$; a Hall $\pi$-subgroup would have order $15$. But a group of order $15$ is cyclic, and $A_5$ has no element of order $15$, so no such subgroup exists. Simplicity of $A_5$ is the obstruction, and the theorem genuinely requires solvability.
