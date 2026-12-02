# Dirichlet's Theorem on Arithmetic Progressions

**Dirichlet's theorem:** The progression \(a, a+m, a+2m\), onward holds infinitely many primes exactly when \(a\) and \(m\) are coprime. The proof studies character sums \(L(s,\chi)\) mod \(m\) and their non-vanishing at \(s = 1\).

## Worked: primes 1 mod 4

Take \(a = 1\), \(m = 4\) with \(\gcd(1,4) = 1\):
1. The progression reads 1, 5, 9, 13, 17, 21, 29, and so on.
2. Primes appear throughout: 5, 13, 17, 29 are all 1 mod 4.
3. Dirichlet guarantees this never stops: infinitely many primes sit in this lane.

So coprimality opens the lane, and the theorem says traffic never ends.

## Worked: the even lane fails

Take \(a = 2\), \(m = 2\) with \(\gcd(2,2) = 2\):
1. The progression reads 2, 4, 6, 8, and so on: every term even.
2. The only even prime is 2 itself, appearing once at the start.
3. No theorem can help: the common divisor 2 blocks every later term.

So the coprime hypothesis is sharp: sharing a factor strangles the progression to finitely many primes.

## Worked: primes 3 mod 4

Take \(a = 3\), \(m = 4\) with \(\gcd(3,4) = 1\):
1. The progression reads 3, 7, 11, 15, 19, 23, and so on.
2. Primes 3, 7, 11, 19, 23 appear; 15 factors as \(3 \cdot 5\).
3. Again infinite: Euclid-style arguments show this case directly, and Dirichlet covers every coprime lane uniformly.

So 3 mod 4 behaves like 1 mod 4: coprime lanes always deliver infinitely many primes.

## Theorem (Dirichlet's theorem on arithmetic progressions)

If $\gcd(a,q)=1$ then the progression $a,a+q,a+2q,\dots$ contains infinitely many primes; in fact the primes in the residue class $a\bmod q$ have density $1/\varphi(q)$ among all primes.

## Proof

Consider $\sum_{p\equiv a\,(q)}p^{-s}$ and the Dirichlet $L$-functions $L(s,\chi)$ for characters $\chi$ modulo $q$. Orthogonality of characters gives
$$\sum_{p\equiv a\,(q)}\frac{1}{p^{s}}=\frac{1}{\varphi(q)}\sum_{\chi}\overline{\chi(a)}\sum_{p}\frac{\chi(p)}{p^{s}}.$$
The principal character contributes $\sum_{p\nmid q}p^{-s}$, which diverges as $s\to1^{+}$ (Euler's divergence of $\sum 1/p$). Each non-principal character contributes a convergent quantity at $s=1$, because $\log L(s,\chi)$ stays bounded there once $L(1,\chi)\ne0$; that non-vanishing is the one genuinely analytic step. Hence the sum over the class diverges logarithmically, so the class contains infinitely many primes. $\square$

## Worked example

Count primes in the two classes modulo 4 below 100.

**Step 1.** Primes $\equiv1\pmod4$ up to 100: $5,13,17,29,37,41,53,61,73,89,97$, eleven of them.

**Step 2.** Primes $\equiv3\pmod4$ up to 100: $3,7,11,19,23,31,43,47,59,67,71,79,83$, thirteen of them.

**Step 3.** Compare with the density prediction $1/\varphi(4)=\tfrac12$: the counts $11$ and $13$ are close, and the total is $24$ of the 25 odd primes below 100 with $2$ excluded.

**Step 4.** Note the order: here the $3\bmod4$ class leads, which is the Chebyshev bias, not a contradiction of Dirichlet's theorem.

**Answer.** $\pi(100;4,1)=11$ and $\pi(100;4,3)=13$, consistent with the equal-density prediction.

**Check.** The two counts sum to $24$, and the primes below 100 number $25$; the missing one is $2$, which belongs to neither odd class.

### Common mistake

Concluding from a finite count that one class has more primes. Equidistribution is asymptotic: the two counts differ by an unbounded error term, and their difference changes sign at $26861$.
