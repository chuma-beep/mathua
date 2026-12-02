# Burnside's p^q theorem

A group whose order has at most two prime divisors is solvable. Burnside proved this with character theory.

## Statement

If \(|G|=p^a q^b\) for primes p and q, then G is solvable.

## Character input

The proof studies a non-linear irreducible character and shows its degree is divisible by a prime power.

## Consequence

Groups of order p^a q^b have a nontrivial normal subgroup, so induction on the order applies.

To check your understanding, factor the order, take a non-linear character and find a normal subgroup.

Burnside's theorem is the classical application of characters to group structure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Burnside's $p^a q^b$ theorem)

Every group of order $p^a q^b$ for primes $p, q$ is solvable.

## Proof

Using character theory: suppose $G$ is a minimal counterexample. One shows $G$ is simple by a character argument on induction from a proper subgroup, then that a simple group of order $p^a q^b$ has a nontrivial conjugacy class of size a prime power, and that an element whose class size is a prime power lies in the centre, contradicting simplicity. The key step uses the fact that a character value $\chi(g)/\chi(1)$ is an algebraic integer and that a sum of roots of unity of modulus $1$ with a nonzero algebraic integer value forces $\chi(g) = \chi(1)$, making $g$ central modulo the kernel.

## Worked example

Apply the theorem to groups of order $12 = 2^2\cdot3$.

**Step 1.** $12 = p^2q$ with $p = 2$, $q = 3$.

**Step 2.** The theorem gives solvability.

**Step 3.** Indeed the groups of order $12$ are $C_{12}$, $C_6\times C_2$, $A_4$, $D_6$ and the dicyclic group, all solvable.

**Answer.** Every group of order $12$ is solvable, with $A_4$ having derived length $2$.

**Check.** $A_4$ has the normal subgroup $V_4$ with abelian quotient $C_3$, matching a solvable series of length two.

### Counterexample

The exponent count cannot be increased, and $A_5$ is the obstruction. Its order is $60 = 2^2\cdot3\cdot5$, a product of three primes, and $A_5$ is simple nonabelian, hence not solvable. Any generalisation to three primes fails at the smallest possible example, which is why the theorem is stated for two.
