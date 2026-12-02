# Pratt certificates

A Pratt certificate proves primality by exhibiting a primitive root and recursively certifying the factors of p minus one. It turns primality into a small proof tree.

## The certificate

The prover gives a primitive root g and the factorisation of p minus one. For each prime factor q, the prover also gives a certificate that q is prime.

## The verification

The verifier checks that g has order p minus one by testing the powers at each prime factor. The recursion bottoms out at small primes.

## The size

The certificate length is governed by the number of prime factors of the predecessors. Smooth chains give short proofs.

To check your understanding, exhibit a primitive root, check the order and count factors.

Pratt certificates make primality verifiable in polynomial time, with the recursion carrying the proof down to the base primes.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Pratt certificates prove primality compactly)

Every prime $p$ has a certificate consisting of a primitive root $g$ such that $g^{p-1}\equiv 1$, $g^{(p-1)/q}\not\equiv 1\pmod p$ for each prime $q\mid p-1$, together with recursively certified primes $q$. The certificate has $O(\log^2 p)$ bits and is verified in polynomial time.

## Proof

If $g$ has order $p-1$ modulo $p$ then the powers of $g$ give $p-1$ distinct non-zero residues, so the unit group has size $p-1$ and $p$ is prime. The order is $p-1$ exactly when $g^{p-1}\equiv 1$ and no proper divisor $(p-1)/q$ already returns $1$. Verification only exponentiates and compares, and the recursion bottoms out at $2$.

## Worked example

Certify $p=31$.

**Step 1.** $p-1=30=2\cdot 3\cdot 5$.

**Step 2.** Take $g=3$: $3^{30}\equiv 1$, $3^{15}\equiv 30\equiv -1$, $3^{10}\equiv 25\ne 1$, $3^{6}\equiv 16\ne 1\pmod{31}$.

**Step 3.** Recursively certify $2$, $3$ and $5$; for $5$ take $g=2$ and check $2^{4}\equiv 16\equiv 1$ with $2^{2}\equiv 4\ne 1\pmod 5$.

**Answer.** $31$ is prime, with certificate $(3;\ 2,3,5)$.

**Check.** All three exclusion conditions hold, so the order of $3$ is $30$, which equals $p-1$.

### Common mistake

Checking only $g^{p-1}\equiv 1$. That holds for many composite moduli via Fermat liars; the order must be exactly $p-1$.
