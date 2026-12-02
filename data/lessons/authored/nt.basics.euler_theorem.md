# Euler's theorem

Euler's theorem says every unit modulo n becomes 1 when raised to the totient of n. It generalises Fermat's little theorem from primes to arbitrary moduli.

## Euler's totient

The totient phi of n counts the integers from 1 to n that are coprime to n. For a prime power p to the k it is p to the k minus p to the k minus 1. A product of coprime factors multiplies their totients.

## Reducing an exponent

When a is coprime to n, a raised to phi of n is congruent to 1 modulo n. An exponent can therefore be reduced modulo phi without changing the residue. This is the modular version of reducing an angle modulo a full turn.

## Multiples of phi

Any multiple of phi sends a unit to 1 modulo n. That fact converts a large power into a single residue. It is the reason RSA decryption returns the original message.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Euler's theorem)

If $\gcd(a,m)=1$ then $a^{\varphi(m)}\equiv 1\pmod m$.

## Proof

Let $r_1,\dots,r_{\varphi(m)}$ be the residues coprime to $m$. Multiplication by $a$ permutes them, because $ar_i\equiv ar_j$ implies $r_i\equiv r_j$ after cancelling $a$. Multiplying the two lists gives $a^{\varphi(m)}r_1\cdots r_{\varphi(m)}\equiv r_1\cdots r_{\varphi(m)}$, and the product of the $r_i$ is coprime to $m$, so it can be cancelled.

## Worked example

**Step 1.** Compute $2^{100}\bmod 9$: $\varphi(9)=6$, and $\gcd(2,9)=1$, so $2^6\equiv 1$.

**Step 2.** $100 = 16\cdot 6+4$, so $2^{100}\equiv 2^4 = 16$.

**Step 3.** Reduce: $16\equiv 7\pmod 9$.

**Answer.** $2^{100}\equiv 7\pmod 9$.

**Check.** Powers of 2 modulo 9 cycle $2,4,8,7,5,1$ with period 6, and 100 has remainder 4 in that cycle, which is 7.

### Common mistake

Applying the theorem without coprimality: $2^{\varphi(4)}=2^2=4\not\equiv 1\pmod 4$, because $\gcd(2,4)=2$.
