# Square Roots Modulo a Prime

**Modular square root:** For an odd prime $p$ and a quadratic residue $a$, the congruence $x^2 \equiv a \pmod p$ has exactly two solutions, $x$ and $p-x$. The smaller one lies in $1,\dots,(p-1)/2$.

## Two roots when one exists

The polynomial $x^2-a$ has at most two roots over a field, and if $x$ is one then $-x = p-x$ is the other. When $a$ is a nonresidue there are no roots at all, which Euler's criterion detects by computing $a^{(p-1)/2} \bmod p$: the value is 1 for a residue and $-1$ for a nonresidue.

## Worked: roots modulo 11 and 13

1. Modulo 11, $4^2 = 16 \equiv 5$ and $7^2 = 49 \equiv 5$, so the roots of 5 are 4 and 7.
2. Modulo 13, $4^2 = 16 \equiv 3$ and $9^2 = 81 \equiv 3$, so the roots of 3 are 4 and 9.
3. The smaller root is the one below $p/2$, here 4 in both cases.

## Finding a root in practice

For small $p$, search the residues. For large $p$ with $p \equiv 3 \pmod 4$, the root is $a^{(p+1)/4}$; for $p \equiv 1 \pmod 4$, the Tonelli-Shanks algorithm handles the general case. Both run in polynomial time once a quadratic nonresidue is available.

## Theorem (square roots when $p\equiv 3\pmod 4$)

Let $p\equiv 3\pmod 4$ be prime and let $a$ be a quadratic residue mod $p$. Then
$$r\equiv a^{(p+1)/4}\pmod p$$
satisfies $r^{2}\equiv a\pmod p$, and the two roots are $\pm r$.

## Proof

The exponent $(p+1)/4$ is an integer because $p\equiv 3\pmod 4$. Squaring,
$$r^{2}\equiv a^{(p+1)/2}=a\cdot a^{(p-1)/2}\equiv a\cdot 1=a\pmod p,$$
by Euler's criterion, which gives $a^{(p-1)/2}\equiv 1$ for a residue. Since a nonzero quadratic has exactly two roots in the field, they are $r$ and $-r$.

## Worked example

Take $p=11$ and $a=9$.

**Step 1.** Check $a$ is a residue: $3^{2}=9$, yes. Also $9^{(11-1)/2}=9^{5}$: $9^{2}=81\equiv 4$, $9^{4}\equiv 16\equiv 5$, so $9^{5}\equiv 5\cdot 9=45\equiv 1$.

**Step 2.** The exponent is $(11+1)/4=3$.

**Step 3.** Compute $9^{3}=729$ and reduce: $11\cdot 66=726$, so $729\equiv 3\pmod{11}$.

**Answer.** The roots of $x^{2}\equiv 9\pmod{11}$ are $x\equiv 3$ and $x\equiv 8$.

**Check.** $3^{2}=9$ and $8^{2}=64=55+9\equiv 9\pmod{11}$, and no other residue squares to $9$ because a quadratic has at most two roots mod a prime.

### Common mistake

Using the formula when $p\equiv 1\pmod 4$: there $(p+1)/4$ is not an integer and the identity $a^{(p+1)/2}=a$ fails. For $p=13$ and $a=3$, $(p+1)/4=3.5$.
