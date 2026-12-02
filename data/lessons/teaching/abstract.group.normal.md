# Normal Subgroups

**Normal subgroup:** $N \le G$ is normal if $gNg^{-1} = N$ for every $g$: conjugation never leaves the set. Normality is exactly what quotients require, only normal subgroups admit a well-defined coset multiplication.

## Worked: A_3 is normal in S_3

Check conjugation stays inside $A_3 = \{e, (1\,2\,3), (1\,3\,2)\}$:
1. Conjugating a 3-cycle by any permutation gives a 3-cycle (conjugation preserves cycle type).
2. Both 3-cycles already lie in $A_3$, and $geg^{-1} = e$.
3. So $gA_3g^{-1} = A_3$ for every $g$: normal. (Index 2 always forces this.)

So normality can follow from a counting argument rather than checking every conjugate.

## Worked: {e, (1 2)} is not normal in S_3

Conjugate $(1\,2)$ by $(1\,3)$:
1. Track 2 through $(1\,3)(1\,2)(1\,3)$, right to left: $(1\,3)$ fixes 2, $(1\,2)$ sends $2 \to 1$, $(1\,3)$ sends $1 \to 3$. So $2 \to 3$; similarly $3 \to 2$. The conjugate is $(2\,3)$.
2. $(2\,3)$ is not in $\{e, (1\,2)\}$: conjugation escaped the set.
3. So the subgroup is not normal and indeed $S_3/\{e,(1\,2)\}$ has no group structure.

So one escaped conjugate kills normality, and with it any hope of quotienting.

## Abelian shortcut

Every subgroup of an abelian group is normal, since $ghg^{-1} = h$ always. Non-abelian groups are where normality becomes a real question.

## Theorem (Equivalent conditions for normality)

A subgroup $N \le G$ is normal if and only if $gNg^{-1} = N$ for every $g$, if and only if every left coset is a right coset, if and only if $N$ is a union of conjugacy classes.

## Proof

Normality means $gNg^{-1} \subseteq N$ for all $g$; applying this to $g^{-1}$ gives the reverse inclusion. If $gN = Ng$ for every $g$, then $gng^{-1} \in N$ for every $n$, so $gNg^{-1} \subseteq N$. Conversely if $N$ is normal and $x = gn \in gN$, then $x = (gng^{-1})g \in Ng$, so $gN \subseteq Ng$ and symmetry gives equality. The conjugacy-class description is the same statement read elementwise: $n \in N$ implies all its conjugates lie in $N$.

## Worked example

Show $A_3$ is normal in $S_3$.

**Step 1.** $A_3 = \{e, (123), (132)\}$ has index $2$.

**Step 2.** Any subgroup of index $2$ is normal: its two cosets are $H$ and its complement, so left and right cosets coincide.

**Step 3.** Directly, conjugating a 3-cycle gives a 3-cycle, and all 3-cycles lie in $A_3$.

**Answer.** $A_3 \trianglelefteq S_3$.

**Check.** The conjugacy classes of $S_3$ are $\{e\}$, the three transpositions and the two 3-cycles, and $A_3$ is a union of the first and third, as normality requires.

### Counterexample

Normality is not inherited by subgroups. In $S_4$ the subgroup $V = \{e, (12)(34), (13)(24), (14)(23)\}$ is normal, and the subgroup $H = \{e, (12)(34)\} \le V$ is not normal in $S_4$: conjugating $(12)(34)$ by $(123)$ gives $(13)(24) \notin H$. Subgroups of normal subgroups need not be normal, which is why the relation is not transitive.
