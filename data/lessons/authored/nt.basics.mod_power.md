# Modular exponentiation

Modular exponentiation computes a power without ever forming the full integer. The method is repeated squaring, and it is the arithmetic behind every public-key cryptosystem in this domain.

## Repeated squaring

Write the exponent in binary and square the base at each step. A one bit multiplies the running result by the current square, while a zero bit only advances to the next square. Every intermediate value is reduced modulo the modulus, so the numbers stay small.

## Reducing the exponent

When the base is coprime to the modulus, Euler's theorem lets the exponent be reduced modulo phi of the modulus. The reduced exponent gives the same residue and keeps the repeated-squaring loop short. The modulus and the base are unchanged by the reduction.

## Multiplying residues

A product of two powers is the power of the sum of the exponents. Reduce each power first, multiply the residues and reduce once more. This is the move that turns a long product into a short sequence of modular multiplications.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (square and multiply)

Repeated squaring computes $a^n\bmod m$ in $O(\log n)$ multiplications, using $a^{2k}=(a^k)^2$ and $a^{2k+1}=a\cdot(a^k)^2$.

## Proof

Write $n$ in binary. Reading the bits from the top, each step squares the running value and multiplies by $a$ when the next bit is 1, so after processing $t$ bits the accumulator equals $a^{\lfloor n/2^{r-t}\rfloor}$, where $r$ is the bit length. Induction on $t$ proves the invariant, and at $t=r$ the accumulator is $a^n$.

## Worked example

**Step 1.** Compute $3^{100}\bmod 7$. First note $3^6 = 729 = 104\cdot 7+1$, so $3^6\equiv 1$.

**Step 2.** Reduce the exponent: $100 = 16\cdot 6+4$.

**Step 3.** So $3^{100}\equiv (3^6)^{16}\cdot 3^4\equiv 3^4 = 81\equiv 4\pmod 7$.

**Answer.** $3^{100}\equiv 4\pmod 7$.

**Check.** $81 = 11\cdot 7+4$, and $3^{96}\equiv 1$ by the order result.

### Common mistake

Reducing the base modulo $m$ but forgetting that the exponent must be reduced modulo $\varphi(m)$ only when the base is coprime to $m$; for $\gcd(a,m)>1$ Euler's theorem does not apply.
