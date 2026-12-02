# Normalizers and centralizers

The normalizer of a subgroup is the largest subgroup in which it is normal, and the centralizer of an element is the set of elements that commute with it.

## Definitions

\(N_G(H)=\{g\in G: gHg^{-1}=H\}\) contains \(C_G(H)=\{g\in G: gh=hg \text{ for all } h\in H\}\).

## Class size

The conjugacy class of an element has size equal to the index of its centralizer.

## Centres

The centre is the intersection of all centralizers, and in the symmetric group only the identity is central.

To check your understanding, write the normalizer, use orbit-stabilizer and intersect centralizers.

Normalizers measure how far a subgroup is from being normal, and centralizers measure commutativity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The normaliser and the number of conjugates)

For a subgroup $H \le G$, the normaliser $N_G(H) = \{g : gHg^{-1} = H\}$ is the largest subgroup of $G$ in which $H$ is normal, and the number of conjugates of $H$ is $[G : N_G(H)]$.

## Proof

$N_G(H)$ contains $H$ and is a subgroup: if $gHg^{-1} = H$ and $kHk^{-1} = H$ then $(gk)H(gk)^{-1} = H$ and $g^{-1}Hg = H$. Normality of $H$ in a subgroup $M$ means $M \subseteq N_G(H)$, giving maximality. The action of $G$ on its subgroups by conjugation has stabiliser $N_G(H)$ at $H$, so the orbit-stabiliser theorem gives the conjugate count.

## Worked example

Count the Sylow $3$-subgroups of $S_3$ via the normaliser.

**Step 1.** $H = A_3$ is normal in $S_3$, so $N_G(H) = S_3$.

**Step 2.** The index is $6/6 = 1$.

**Step 3.** So there is exactly one conjugate.

**Answer.** $n_3 = 1$, consistent with Sylow's congruence $n_3 \equiv 1 \pmod 3$.

**Check.** The count $[S_3 : N_{S_3}(A_3)] = 1$ matches $n_3 = 1$, confirming the formula rather than merely the answer.

### Counterexample

The normaliser can be strictly larger than the centraliser, and conflating them gives wrong counts. For $H = \{e, (12)\}$ in $S_3$ the centraliser is $H$ itself of order $2$, while the normaliser is also $H$, since conjugating by $(13)$ gives $\{e,(13)\} \ne H$. Taking $G = S_4$ with $H = \langle(12)\rangle$ shows the gap: the normaliser has order $4$ (permuting the pair and swapping within it), but the centraliser has order $2$, so the two subgroups differ.
