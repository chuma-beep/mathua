# Composition Series

**Composition series:** A composition series of a group $G$ is a chain $\{e\} = G_0 \triangleleft G_1 \triangleleft \cdots \triangleleft G_n = G$ in which each quotient $G_{i+1}/G_i$ is simple. Those quotients are the composition factors, and $n$ is the length.

## Refining a subgroup chain until the factors are simple

Start with a normal series. Whenever some $G_{i+1}/G_i$ is not simple it has a proper nontrivial normal subgroup, and the correspondence theorem lifts it to a subgroup strictly between $G_i$ and $G_{i+1}$. Insert that subgroup and repeat. For a finite group the process stops, so every finite group has a composition series.

## Worked: the composition factors of Z_12

Refine the factorisation $12 = 2 \cdot 2 \cdot 3$.

1. Build $\{0\} \triangleleft \langle 6 \rangle \triangleleft \langle 3 \rangle \triangleleft Z_{12}$, using the subgroups of orders 2, 4 and 12.
2. The quotients $\langle 6 \rangle/\{0\}$, $\langle 3 \rangle/\langle 6 \rangle$ and $Z_{12}/\langle 3 \rangle$ are $Z_2$, $Z_2$ and $Z_3$.
3. Each is simple, so the length is 3 and the factors are $Z_2, Z_2, Z_3$.

## Jordan-Holder and solvable groups

The Jordan-Holder theorem says any two composition series of the same finite group have the same multiset of composition factors, so the factors are invariants even though the series need not be unique. A group is solvable exactly when all its composition factors are cyclic of prime order, because a simple abelian group must be cyclic of prime order.

## Theorem (Jordan–Hölder)

Any two composition series of a finite group have the same length and isomorphic factors up to order.

## Proof

Induct on $|G|$. If $G$ is simple there is nothing to prove. Otherwise take two composition series starting $G \trianglerighteq N_1$ and $G \trianglerighteq M_1$. If $N_1 = M_1$, induction on $N_1$ finishes. If not, then $N_1 M_1 = G$ by maximality, and $D = N_1 \cap M_1$ is normal in both. Refine a composition series of $D$ and use the isomorphism $N_1/D \cong G/M_1$ and $M_1/D \cong G/N_1$ from the second isomorphism theorem, then apply induction to compare the refinements.

## Worked example

Give a composition series of $S_4$ and its factors.

**Step 1.** $\{e\} \trianglelefteq V \trianglelefteq A_4 \trianglelefteq S_4$.

**Step 2.** The factors are $V$ of order $4$, $A_4/V \cong C_3$, $S_4/A_4 \cong C_2$.

**Step 3.** $V$ is not simple, so refine it to $\{e\} \trianglelefteq C_2 \trianglelefteq V$.

**Answer.** The composition factors are $C_2, C_2, C_3, C_2$, with product $24 = |S_4|$.

**Check.** The product of the factor orders equals the group order, and any other composition series has the same multiset by Jordan–Hölder.

### Counterexample

Composition series do not see the extension structure, so groups with the same factors can differ. Both $C_4$ and $C_2 \times C_2$ have order $4$; the first has a composition series with factors $C_2, C_2$ and the second the same factors, yet the groups are not isomorphic. Jordan–Hölder gives an invariant, not a classification.
