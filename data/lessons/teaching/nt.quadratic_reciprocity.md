# Quadratic Reciprocity

**Law of quadratic reciprocity:** For distinct odd primes \(p\) and \(q\), the symbols \((p/q)\) and \((q/p)\) agree unless both primes are 3 mod 4, in which case they disagree. The product is \((-1)^{((p-1)/2)((q-1)/2)}\).

## Worked: 5 and 7 agree

Since 5 is 1 mod 4, the sign is positive and \((5/7) = (7/5)\):
1. Reduce: 7 is 2 mod 5, so \((7/5) = (2/5)\).
2. 2 is a non-residue mod 5 (the squares are 1 and 4 only), so \((2/5) = -1\).
3. Hence \((5/7) = -1\) with no search mod 7.

So reciprocity trades a mod 7 question for a mod 5 question, then finishes by inspection.

## Worked: 3 and 11 disagree

Both 3 and 11 are 3 mod 4, so the sign is negative: \((3/11) = -(11/3)\):
1. Reduce: 11 is 2 mod 3, so \((11/3) = (2/3)\).
2. Squares mod 3 are just 1, so \((2/3) = -1\).
3. Hence \((3/11) = 1\): indeed \(5^2 = 25\), and \(25 - 3 = 22\) is a multiple of 11.

So the minus sign flips the answer: \((3/11) = 1\) while \((11/3) = -1\).

## Worked: computing 3 over 5 fast

Evaluate \((3/5)\) two ways and compare:
1. Direct: residues mod 5 are 1 and 4, and 3 is missing, so \((3/5) = -1\).
2. Reciprocity: 5 is 1 mod 4, so \((3/5) = (5/3) = (2/3) = -1\).
3. Both routes agree at -1.

So reciprocity is a shortcut, not a new rule: small cases verify by hand.

## Theorem (quadratic reciprocity)

For distinct odd primes $p$ and $q$,
<!-- verify: Legendre symbols need distinct odd primes (blind sampling misfires) -->
$$\left(\frac{p}{q}\right)\left(\frac{q}{p}\right)=(-1)^{\frac{(p-1)(q-1)}{4}},$$
so the two symbols agree unless both primes are $3\bmod 4$, in which case they are opposite.

## Proof

Both symbols equal $(-1)^{s}$ and $(-1)^{t}$ where $s$ is the number of $1\le j\le (q-1)/2$ with $pj\bmod q>(q-1)/2$, and $t$ is the analogous count for $q$ against $p$ (Gauss's lemma). Eisenstein's lattice argument counts the integer points in the rectangle $1\le x\le(p-1)/2$, $1\le y\le(q-1)/2$ two ways: the points above the diagonal $py=qx$ number $s$ and those below number $t$, while the total is $\frac{(p-1)(q-1)}{4}$. Hence $s+t\equiv\frac{(p-1)(q-1)}{4}\pmod 2$, which is the stated identity.

## Worked example

Evaluate $\left(\frac{17}{61}\right)$.

**Step 1.** Reduce 61 mod 17: $61=3\cdot17+10$, so $\left(\frac{17}{61}\right)=\left(\frac{10}{61}\right)$.

**Step 2.** Flip with reciprocity: $61\equiv 10\pmod{17}$, so $\left(\frac{10}{61}\right)=\left(\frac{61}{17}\right)=\left(\frac{10}{17}\right)$, and since $17\equiv 61\equiv 1\pmod 4$ there is no sign.

**Step 3.** Factor $10=2\cdot 5$, giving $\left(\frac{2}{17}\right)\left(\frac{5}{17}\right)$.

**Step 4.** The supplementary law for 2 gives $\left(\frac{2}{p}\right)=(-1)^{(p^{2}-1)/8}$, and $17\equiv 1\pmod 8$ gives $+1$.

**Step 5.** Flip $\left(\frac{5}{17}\right)=\left(\frac{17}{5}\right)=\left(\frac{2}{5}\right)=-1$ using $17\equiv 2\pmod 5$ and $\left(\frac{2}{5}\right)=-1$.

**Answer.** $\left(\frac{17}{61}\right)=1\cdot(-1)=-1$.

**Check.** Squaring $1,2,\dots,30$ modulo 61 gives 1,4,9,16,25,36,49,3,20,39,60,22,47,13,42,12,45,19,56,34,14,57,41,27,15,5,58,52,48,46; the value 17 does not occur, confirming a non-residue.

### Common mistake

Forgetting the sign $(-1)^{(p-1)(q-1)/4}$ when both primes are $3\bmod 4$; for instance $\left(\frac{3}{7}\right)=-\left(\frac{7}{3}\right)$.
