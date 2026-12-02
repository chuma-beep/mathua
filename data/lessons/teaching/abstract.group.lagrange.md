# Lagrange's Theorem

**Lagrange's theorem:** For finite $G$ and subgroup $H$, $|H|$ divides $|G|$. The cosets of $H$ partition $G$ into equal pieces of size $|H|$, so the index $[G:H] = |G|/|H|$ counts them.

## Worked: cosets of {0, 3} in Z_6

Partition $Z_6$ by the subgroup $\{0, 3\}$:
1. Coset $0 + H = \{0, 3\}$; coset $1 + H = \{1, 4\}$; coset $2 + H = \{2, 5\}$.
2. Three cosets, each of size 2, covering all 6 elements with no overlap.
3. So $[Z_6 : H] = 3$ and $2 \cdot 3 = 6$: the subgroup order divides the group order.

So cosets tile the group evenly, divisibility is just counting tiles.

## Worked: no subgroup of order 4 in a group of order 6

Suppose $|G| = 6$ with $H \le G$ of order 4:
1. Lagrange forces $|H|$ to divide 6; 4 does not divide 6.
2. The cosets would need to tile 6 elements with pieces of size 4, impossible without overlap.
3. So no such $H$ exists, in any group of order 6.

So Lagrange rules subgroups out by arithmetic alone, before any structural analysis.

## Converse fails

Divisibility is necessary, not sufficient: $A_4$ has order 12 but no subgroup of order 6, even though 6 divides 12. Lagrange constrains; it does not construct.

## Theorem (Lagrange's theorem)

If $H$ is a subgroup of a finite group $G$, then $|G| = |H|\,[G:H]$, so $|H|$ divides $|G|$.

## Proof

The left cosets $gH$ partition $G$: every $g$ lies in $gH$, and if $aH \cap bH \ne \emptyset$ then $a^{-1}b \in H$, from which $aH = bH$. The map $h \mapsto gh$ is a bijection $H \to gH$, so every coset has $|H|$ elements. If there are $k$ cosets, $|G| = k|H|$.

## Worked example

Determine the possible orders of subgroups of a group of order $21$.

**Step 1.** The divisors of $21$ are $1, 3, 7, 21$.

**Step 2.** Subgroups of each of these orders may exist, and no others.

**Step 3.** Sylow's theorem further forces a normal subgroup of order $7$, since $n_7 \equiv 1 \pmod 7$ divides $3$, hence $n_7 = 1$.

**Answer.** Subgroup orders lie in $\{1,3,7,21\}$, and a normal subgroup of order $7$ exists.

**Check.** The index of the order-$7$ subgroup is $3$, prime, so conjugating it gives at most $3$ conjugates, all of order $7$ sharing the identity, which is consistent with only one existing.

### Counterexample

The converse of Lagrange fails, so divisibility does not guarantee a subgroup. The group $A_4$ has order $12$, and $6$ divides $12$, yet $A_4$ has no subgroup of order $6$: such a subgroup would have index $2$, hence be normal, and would contain all eight 3-cycles together with the identity, which already exceeds $6$ elements. Lagrange's theorem restricts orders; it does not realise them.
