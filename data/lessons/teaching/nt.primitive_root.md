# Primitive Roots

**Primitive root:** For prime \(p\), a base \(g\) is primitive when its order is \(p - 1\): its powers \(g^0\) through \(g^{p-2}\) cover every nonzero residue mod \(p\). Every prime has \(\varphi(p-1)\) of them.

## Worked: 2 is primitive mod 5

List the powers of 2 mod 5:
1. \(2^0 = 1\), \(2^1 = 2\), \(2^2 = 4\), \(2^3 = 3\) mod 5.
2. The set 1, 2, 4, 3 is all four nonzero residues.
3. So the order is 4, which equals \(5 - 1\): base 2 is primitive mod 5.

So one orbit covers the whole group: that is what primitive means.

## Worked: 2 is not primitive mod 7

Same base, new modulus:
1. Powers: \(2^1 = 2\), \(2^2 = 4\), \(2^3 = 1\) mod 7, then the cycle repeats.
2. The orbit 2, 4, 1 has 3 elements, not 6.
3. Since 3 differs from \(7 - 1 = 6\), base 2 is not primitive mod 7.

So primitivity depends on the modulus, not the base alone: 2 works mod 5 and fails mod 7.

## Worked: counting them mod 7

The primitive roots mod 7 are exactly the elements of order 6:
1. Test \(g = 3\): powers run 3, 2, 6, 4, 5, 1, all six distinct, so the order is 6.
2. Test \(g = 5\): powers run 5, 4, 6, 2, 3, 1, all six distinct, so the order is 6.
3. Count check: \(\varphi(7-1) = \varphi(6) = 2\), matching the pair 3, 5.

So the count \(\varphi(p-1)\) predicts and listing confirms: exactly 2 primitive roots mod 7.

## Theorem (which moduli have primitive roots)

A primitive root modulo $n$ is a unit $g$ whose powers $g^{0},g^{1},\dots$ run through all of $(\mathbb Z/n)^\times$. Primitive roots exist exactly for $n=1,2,4,p^{k},2p^{k}$ with $p$ an odd prime and $k\ge 1$.

## Proof

For $n=p$ prime, $(\mathbb Z/p)^\times$ is a finite subgroup of the multiplicative group of a field. A finite subgroup $G$ of a field's unit group is cyclic: if $|G|=N$ and $d\mid N$, the equation $x^{d}=1$ has at most $d$ roots in a field, so the number of elements of order dividing $d$ is at most $d$; the standard order-counting argument then shows some element has order $N$. For $p^{k}$ and $2p^{k}$ one lifts a primitive root of $p$ (Hensel-style) and uses $(\mathbb Z/p^{k})^\times\cong(\mathbb Z/p)^\times\times$ a $p$-group. For $n$ divisible by two odd primes or by $4$ and an odd prime, the group is a product of at least two even-order factors and is not cyclic.

## Worked example

Take $p=7$ and test $g=3$.

**Step 1.** $\varphi(7)=6$, so $3$ is primitive iff its order is $6$.

**Step 2.** Compute powers: $3^{1}=3$, $3^{2}=9\equiv 2$, $3^{3}=6$, $3^{4}=18\equiv 4$, $3^{5}=12\equiv 5$, $3^{6}=15\equiv 1$.

**Step 3.** The first return to $1$ is at exponent $6$, so $\operatorname{ord}_{7}(3)=6=\varphi(7)$.

**Answer.** $3$ is a primitive root mod $7$, generating $1,3,2,6,4,5$.

**Check.** $g=2$ gives $2,4,1$ and order $3\ne 6$, so it is a unit but not primitive; the count of primitive roots is $\varphi(6)=2$, namely $3$ and $5$.

### Common mistake

Assuming every unit is primitive, or expecting a primitive root modulo $8$: $(\mathbb Z/8)^\times=\{1,3,5,7\}$ has exponent $2$, not $4$, so no element has order $4$.
