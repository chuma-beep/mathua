# Sylow Theorems

**Sylow $p$-subgroup:** For $|G| = p^k m$ with $p$ not dividing $m$, a subgroup of order $p^k$. Sylow guarantees one exists, all are conjugate, and their count $n_p$ satisfies $n_p \equiv 1 \bmod p$ with $n_p$ dividing $m$.

## Worked: Sylow 2-subgroups of order 12

For $|G| = 12 = 2^2 \cdot 3$:
1. A Sylow 2-subgroup has order 4: exists by Sylow.
2. $n_2$ divides 3 and is odd: $n_2 \in \{1, 3\}$.
3. Either one normal Sylow 2-subgroup or three conjugate ones, the arithmetic narrows it to two cases.

So Sylow turns "what subgroups exist?" into a short finite checklist.

## Worked: n_5 in a group of order 15

For $|G| = 15 = 3 \cdot 5$:
1. A Sylow 5-subgroup has order 5.
2. $n_5$ divides 3 and $n_5 \equiv 1 \bmod 5$: candidates 1, 3, only 1 works.
3. So $n_5 = 1$: the Sylow 5-subgroup is unique, hence normal.

So congruence plus divisibility can force normality with no further work.

## Worked: n_3 possibilities in order 12

For $|G| = 12$ again: $n_3$ divides 4 and $n_3 \equiv 1 \bmod 3$.
1. Divisors of 4: 1, 2, 4. Only 1 and 4 are 1 mod 3.
2. So $n_3 \in \{1, 4\}$: either a normal Sylow 3-subgroup or four of them.
3. Both occur across different groups of order 12, the constraints are sharp.

So the Sylow conditions bound the answer tightly but need not pin it uniquely.

## Theorem (Sylow's theorems)

Let $|G| = p^a m$ with $p \nmid m$. Then $G$ has a subgroup of order $p^a$; any two such are conjugate; the number $n_p$ of them satisfies $n_p \equiv 1 \pmod p$ and $n_p \mid m$.

## Proof

Existence: let $G$ act on the set of $p^a$-element subsets by left multiplication; counting orbits and comparing $p$-adic valuations shows some orbit has stabiliser of order divisible by $p^a$, hence exactly $p^a$. Conjugacy: a Sylow $p$-subgroup acting on the cosets of another has a fixed point, which forces containment and then equality. Counting: the normaliser of a Sylow subgroup has index $n_p$, and the same fixed-point argument applied to the action of a Sylow subgroup on the set of all Sylow subgroups shows $n_p \equiv 1$.

## Worked example

Show every group of order $15$ is cyclic.

**Step 1.** $n_5 \equiv 1 \pmod 5$ divides $3$, so $n_5 = 1$.

**Step 2.** $n_3 \equiv 1 \pmod 3$ divides $5$, so $n_3 \in \{1\}$ since $4 \nmid 5$.

**Step 3.** Both Sylow subgroups are normal, intersect trivially, and generate $G$, so $G \cong C_3 \times C_5 \cong C_{15}$.

**Answer.** Every group of order $15$ is cyclic.

**Check.** $C_{15}$ indeed has a unique subgroup of order $3$ and a unique one of order $5$, matching the counts $n_3 = n_5 = 1$.

### Counterexample

The congruence alone is not enough without the divisibility, and both conditions are needed. For $|G| = 12$ we have $n_2 \equiv 1 \pmod 2$, which merely says $n_2$ is odd, and $n_2 \mid 3$, so $n_2 \in \{1, 3\}$; both occur, since $A_4$ has three Sylow 2-subgroups and $C_{12}$ has one. Sylow's theorem constrains the count without determining it.
