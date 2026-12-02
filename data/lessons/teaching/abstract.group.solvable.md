# Solvable Groups

**Solvable group:** $G$ is solvable if it has a subnormal series down to 1 with abelian quotients, equivalently, the derived series $G \rhd G' \rhd G'' \rhd \cdots$ reaches 1. Solvability is what makes polynomials solvable by radicals.

## Worked: S_3 is solvable in two steps

Run the derived series of $S_3$:
1. $S_3' = A_3$: commutators of permutations are exactly the even ones.
2. $A_3$ is abelian (cyclic of order 3), so $A_3' = 1$.
3. Two steps reach 1: $S_3$ is solvable, with series $1 \lhd A_3 \lhd S_3$ and abelian quotients of orders 3 and 2.

So solvability is witnessed by an explicit short series, not an abstract property.

## Worked: S_5 is not solvable

Suppose $S_5$ had an abelian-quotient series:
1. The only nontrivial proper normal subgroup of $S_5$ is $A_5$ (simplicity).
2. Any series must pass through $A_5$, whose own only quotients are itself (non-abelian) and 1.
3. No abelian quotient can appear: $S_5$ is not solvable and this is why quintics resist radicals.

So simplicity blocks solvability: with nowhere abelian to step, the series cannot exist.

## p-groups are solvable

Finite $p$-groups are nilpotent, hence solvable. The hard direction of Galois theory is that $S_n$ for $n \ge 5$ breaks the pattern.

## Theorem (Solvability and abelian quotients)

A finite group $G$ is solvable if and only if it has a composition series whose factors are cyclic of prime order.

## Proof

If $G$ is solvable, take a subnormal series with abelian factors and refine each abelian factor to a composition series; refinement of an abelian group yields cyclic factors of prime order, since a minimal normal subgroup of an abelian group is simple abelian, hence cyclic of prime order. Conversely a series with cyclic prime factors has abelian factors, so $G$ is solvable.

## Worked example

Show $S_4$ is solvable.

**Step 1.** The series $\{e\} \le V \le A_4 \le S_4$ has factors $V$, $A_4/V \cong C_3$ and $S_4/A_4 \cong C_2$.

**Step 2.** $V \cong C_2 \times C_2$ is abelian.

**Step 3.** So all factors are abelian and $S_4$ is solvable.

**Answer.** $S_4$ is solvable, with derived length $3$.

**Check.** The derived series is $S_4 \trianglerighteq A_4 \trianglerighteq V \trianglerighteq \{e\}$, terminating as required, and no shorter series exists since $A_4$ is nonabelian.

### Counterexample

$S_5$ is not solvable, which is why the quintic has no general radical formula. Its composition factor $A_5$ is simple and nonabelian, and a composition series of a solvable group cannot have such a factor. The connection is exact: solvability of the Galois group is equivalent to solvability by radicals, and $S_5$ fails it at the single obstruction $A_5$.
