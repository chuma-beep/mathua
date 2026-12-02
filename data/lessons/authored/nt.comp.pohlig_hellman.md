# The Pohlig-Hellman algorithm

Pohlig-Hellman solves a discrete logarithm one prime factor of the group order at a time. A smooth group order makes the problem easy.

## The reduction

The exponent is recovered modulo each prime power dividing the group order. The Chinese remainder theorem then combines the residues.

## The cost

The work is dominated by the largest prime factor, not by the full order. A group order with only small factors offers almost no security.

## The defence

Cryptographic groups are chosen with a large prime factor in their order. That choice forces the largest subproblem to stay hard.

To check your understanding, factor the order, find the largest factor and choose a large prime factor.

Pohlig-Hellman exploits the factorisation of the group order, which is why key generation insists on a large prime factor.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (discrete log reduces to prime-power subgroups)

If $N=\prod p_i^{e_i}$, solving $g^{x}=h$ in a group of order $N$ reduces to solving it in each subgroup of order $p_i^{e_i}$ and recombining by the Chinese remainder theorem, at cost $\sum_i e_i\,(\log N+\sqrt{p_i})$.

## Proof

The map $x\mapsto g^{x}$ is an isomorphism $\mathbb Z/N\to\langle g\rangle$. Reducing an equation mod $p_i^{e_i}$ gives a smaller discrete log in the subgroup of that order, and the solutions agree modulo each prime power, so CRT recovers $x$ uniquely mod $N$. Within one prime power the logarithm is built one base-$p$ digit at a time, each digit needing a search of size $p$.

## Worked example

Solve $3^{x}\equiv 13\pmod{31}$.

**Step 1.** $N=30=2\cdot 3\cdot 5$. Mod $2$: $3^{15}\equiv -1$ and $13^{15}\equiv -1$, so $x\equiv 1\pmod 2$.

**Step 2.** Mod $3$: the subgroup generator is $3^{10}\equiv 25$, and $13^{10}\equiv 5\equiv 25^{2}$, so $x\equiv 2\pmod 3$.

**Step 3.** Mod $5$: the generator is $3^{6}\equiv 16$, and $13^{6}\equiv 16\equiv 16^{1}$, so $x\equiv 1\pmod 5$.

**Step 4.** CRT on $1\bmod 2$, $2\bmod 3$, $1\bmod 5$ gives $x=11$.

**Answer.** $x=11$.

**Check.** $3^{11}=177147$ and $177147\bmod 31=13$, since $31\cdot 5714=177134$.

### Common mistake

Running the small searches in the full group instead of the prime-power subgroups, which throws away the speedup and can also produce the wrong residue.
