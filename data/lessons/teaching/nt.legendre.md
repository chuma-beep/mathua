# Legendre Symbol

**Legendre symbol:** For an odd prime \(p\) and integer \(a\), the symbol \((a/p)\) is 0 when \(p\) divides \(a\), 1 when \(a\) is a nonzero square mod \(p\), and -1 otherwise. It compresses the question "is \(a\) a square mod \(p\)" into one value.

## Worked: residues mod 5

Square every nonzero residue mod 5 and sort the outputs:
1. \(1^2 = 1\) and \(4^2 = 16 = 1\) mod 5, so 1 is a residue.
2. \(2^2 = 4\) and \(3^2 = 9 = 4\) mod 5, so 4 is a residue.
3. Nothing squares to 2 or 3, so both are non-residues.

So \((1/5) = 1\), \((4/5) = 1\), and \((2/5) = -1\): exactly half the nonzero residues are squares.

## Worked: Euler criterion mod 7

Euler's criterion says \((a/p) = 1\) exactly when \(a^{(p-1)/2} = 1\) mod \(p\). Test \(a = 2\), \(p = 7\):
1. The exponent is \((7-1)/2 = 3\).
2. \(2^3 = 8 = 1\) mod 7, so the criterion fires.
3. Confirm by hand: \(3^2 = 9 = 2\) mod 7, so 2 is indeed a square.

So one exponentiation replaces a full search: Euler detects the witness 3 without listing every square.

## Worked: the supplement for 2

The supplement says \((2/p) = 1\) exactly when \(p\) is 1 or 7 mod 8. Check \(p = 17\):
1. 17 mod 8 is 1, so the supplement predicts \((2/17) = 1\).
2. Confirm with \(x = 6\): \(6^2 = 36\), and \(36 - 2 = 34\) is a multiple of 17.
3. Contrast \(p = 5\): 5 mod 8 is 5, predicting -1, matching \((2/5) = -1\) above.

So the residue class of \(p\) mod 8 decides \((2/p)\) with no search at all.

## Theorem (Euler's criterion)

Let $p$ be an odd prime and $p\nmid a$. Then
$$a^{(p-1)/2}\equiv \left(\frac{a}{p}\right)\pmod p,$$
where $\left(\frac{a}{p}\right)=1$ when $a$ is a quadratic residue mod $p$ and $-1$ otherwise.

## Proof

The group $(\mathbb Z/p)^\times$ is cyclic of order $p-1$; let $g$ be a generator and write $a\equiv g^k$. Then
$$a^{(p-1)/2}\equiv g^{k(p-1)/2}=\left(g^{(p-1)/2}\right)^{k}\equiv(-1)^k,$$
because $g^{(p-1)/2}$ has order $2$ and the only element of order $2$ in a field is $-1$. A unit is a square exactly when its discrete logarithm $k$ is even, since the squares are $g^{2},g^{4},\dots$ Hence $a^{(p-1)/2}\equiv 1$ iff $a$ is a residue and $\equiv-1$ iff it is not.

## Worked example

Take $p=13$ and $a=3$.

**Step 1.** The exponent is $(p-1)/2=6$, so compute $3^{6}\bmod 13$.

**Step 2.** $3^{2}=9$, $3^{4}=81\equiv 3$, hence $3^{6}=3^{4}\cdot 3^{2}\equiv 3\cdot 9=27\equiv 1$.

**Step 3.** Criterion gives $\left(\frac{3}{13}\right)=1$, so $3$ is a square mod $13$.

**Answer.** $3$ is a quadratic residue mod $13$, and indeed $4^{2}=16\equiv 3$.

**Check.** The residues mod $13$ are $1,4,9,3,12,10$ (from $1^2,\dots,6^2$); $3$ appears and $2$ does not. For $a=2$: $2^{6}=64\equiv 12\equiv-1$, correctly predicting a non-residue.

### Common mistake

Applying the criterion when $p\mid a$ (then $a^{(p-1)/2}\equiv 0$, not $\pm1$), or using it with a composite modulus, where no such criterion holds.
