# The Jacobi Symbol

**Jacobi symbol:** For an odd positive $n$ with prime factorisation $n = p_1^{e_1}\cdots p_k^{e_k}$, the Jacobi symbol is $(a/n) = (a/p_1)^{e_1}\cdots(a/p_k)^{e_k}$, the product of Legendre symbols. It is defined for composite odd $n$, which the Legendre symbol is not.

## Extending Legendre to composite moduli

The Jacobi symbol inherits multiplicativity in both arguments and the reciprocity law, so it can be computed by factoring $n$ or by the reciprocity algorithm without factoring. Its value is $\pm 1$ when $\gcd(a,n)=1$ and 0 otherwise.

## Worked: two factorisations

1. $(2/15) = (2/3)(2/5) = (-1)(-1) = 1$.
2. $(7/15) = (7/3)(7/5) = (1/3)(2/5) = 1 \cdot (-1) = -1$.
3. $(6/35) = (2/35)(3/35) = (-1)(1) = -1$.

## What Jacobi does and does not tell you

$(a/n) = -1$ proves that $a$ is not a square modulo $n$. But $(a/n) = 1$ does not prove that $a$ is a square when $n$ is composite: the symbol is a product of Legendre symbols, and an even number of failures can cancel. That gap is why the Jacobi symbol alone cannot decide quadratic residuosity for composite $n$.

## Theorem (the Jacobi symbol is multiplicative)

For odd $n>1$ define $\left(\frac{a}{n}\right)=\prod_{i}\left(\frac{a}{p_i}\right)^{e_i}$ over the prime factorisation $n=\prod p_i^{e_i}$. Then $\left(\frac{ab}{n}\right)=\left(\frac{a}{n}\right)\left(\frac{b}{n}\right)$ and $\left(\frac{a}{mn}\right)=\left(\frac{a}{m}\right)\left(\frac{a}{n}\right)$. If $\left(\frac{a}{n}\right)=-1$ then $a$ is a non-residue mod $n$; if $\left(\frac{a}{n}\right)=1$ then $a$ may still be a non-residue.

## Proof

Multiplicativity in the numerator is immediate from multiplicativity of each Legendre symbol, and multiplicativity in the denominator is immediate from the product definition after merging prime factors. For the last claim: if $a\equiv x^{2}\pmod n$ then $a\equiv x^{2}$ modulo every prime $p\mid n$, so every Legendre factor is $+1$ and the product is $+1$; contrapositively a product of $-1$ forces a non-residue. The converse fails because an even number of prime factors can each be non-residues.

## Worked example

Take $a=2$ and $n=15=3\cdot 5$.

**Step 1.** $\left(\frac{2}{3}\right)=-1$ since the squares mod $3$ are $0,1$.

**Step 2.** $\left(\frac{2}{5}\right)=-1$ since the squares mod $5$ are $0,1,4$.

**Step 3.** Multiply: $\left(\frac{2}{15}\right)=(-1)(-1)=1$.

**Step 4.** List the squares mod $15$: $0,1,4,9,1,10,6,4,9,1$ — that is $\{0,1,4,6,9,10\}$. The value $2$ is absent.

**Answer.** $\left(\frac{2}{15}\right)=1$ although $2$ is not a square mod $15$.

**Check.** $\left(\frac{2}{15}\right)=\left(\frac{2}{3}\right)\left(\frac{2}{5}\right)=(-1)(-1)=1$ reproduces the value, and direct squaring confirms $2\notin\{x^{2}\bmod 15\}$.

### Common mistake

Treating $\left(\frac{a}{n}\right)=1$ as a certificate that $a$ is a square. Only $-1$ is decisive; $+1$ is inconclusive for composite $n$.
