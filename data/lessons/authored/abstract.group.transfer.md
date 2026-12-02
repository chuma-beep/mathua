# The transfer homomorphism

The transfer is a homomorphism from a group to the abelianization of a subgroup. It turns index and Sylow data into constraints on simple groups.

## Construction

Choose coset representatives and multiply the representatives that appear when a group element acts on the cosets.

## Kernel

The transfer controls the intersection of the subgroup with the commutator subgroup.

## Sylow data

The number \(n_p\) of Sylow \(p\)-subgroups is congruent to one modulo \(p\) and divides the index of a Sylow subgroup.

To check your understanding, choose representatives, compute the commutator and apply the congruence.

The transfer converts a subgroup of small index into an abelian quotient.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Transfer and normal $p$-complements)

Let $G$ be finite with abelian Sylow $p$-subgroup $P$, and let $N_G(P) = C_G(P)$. Then $G$ has a normal $p$-complement.

## Proof

The transfer map $V : G \to P/P'$ is a homomorphism whose restriction to $P$ is the product of conjugations by representatives of the double cosets, and when $N_G(P) = C_G(P)$ this restriction is the identity on $P/P'$. The kernel of $V$ then has order prime to $p$ and index $|P|$, giving the normal $p$-complement. The key step is that the double coset contribution collapses because the normaliser equals the centraliser.

## Worked example

Apply the criterion to a group of order $15$.

**Step 1.** A Sylow $5$-subgroup $P$ has normaliser of order $15$ or $5$; by Sylow $n_5 = 1$, so $N_G(P) = G$.

**Step 2.** $G$ is abelian, so $C_G(P) = G = N_G(P)$.

**Step 3.** The theorem gives a normal $5$-complement of order $3$.

**Answer.** $G$ has a normal subgroup of order $3$, consistent with $G \cong C_{15}$.

**Check.** The complement has index $5$, and its existence follows already from Sylow, so the transfer theorem agrees with the direct count.

### Counterexample

The commutator condition cannot be dropped. In $A_5$ a Sylow $5$-subgroup $P$ of order $5$ has normaliser of order $10$, strictly larger than its centraliser, which is $P$ itself. $A_5$ is simple, so it has no normal $5$-complement, and the hypothesis $N_G(P) = C_G(P)$ fails. The transfer argument needs the normaliser to be no bigger than the centraliser, and any extra fusion destroys the conclusion.
