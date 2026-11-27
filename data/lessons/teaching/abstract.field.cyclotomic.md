# Cyclotomic polynomials

The polynomial \(x^n - 1\) has all \(n\)-th roots of unity as roots, but most of those roots are shared with \(x^d - 1\) for a proper divisor \(d\) of \(n\). The cyclotomic polynomial \(\Phi_n\) keeps only the roots of exact order \(n\). It is the factor of \(x^n - 1\) that belongs to \(n\) alone, its degree is \(\varphi(n)\), and it is irreducible over \(\mathbb{Q}\). That irreducibility is what makes the degree of \(\mathbb{Q}(\zeta_n)\) equal to \(\varphi(n)\).

## The cyclotomic polynomial

**Definition.** Fix \(n \ge 1\) and let

\[
\zeta_n = e^{2\pi i/n}.
\]

The \(n\)-th roots of unity are \(\zeta_n^0, \zeta_n^1, \dots, \zeta_n^{n-1}\). The root \(\zeta_n^k\) has exact order \(n/\gcd(k,n)\), so it has exact order \(n\) exactly when \(\gcd(k,n) = 1\). Such a root is a **primitive \(n\)-th root of unity**. Define

\[
\Phi_n(x) = \prod_{\substack{1 \le k \le n \\ \gcd(k,n)=1}} \bigl(x - \zeta_n^k\bigr).
\]

The product has \(\varphi(n)\) factors, so \(\deg \Phi_n = \varphi(n)\) by definition. The roots are distinct, so \(\Phi_n\) is separable over \(\mathbb{Q}\).

Every \(n\)-th root of unity has an exact order \(d\) that divides \(n\), and the roots of exact order \(d\) are precisely the primitive \(d\)-th roots. Grouping the factors of \(x^n - 1\) by exact order gives the fundamental identity

\[
x^n - 1 = \prod_{d \mid n} \Phi_d(x).
\]

The degree identity is a derivation from the factorisation, because the degrees of the factors add to the degree of the product. It reads

\[
n = \sum_{d \mid n} \varphi(d),
\]

which is also the count of elements of a cyclic group of order \(n\) by their order.

The identity determines \(\Phi_n\) recursively. Since \(x^n - 1\) and every \(\Phi_d\) for \(d < n\) are monic with integer coefficients, dividing gives \(\Phi_n \in \mathbb{Z}[x]\). The first few values are

\[
\Phi_1 = x - 1, \quad
\Phi_2 = x + 1, \quad
\Phi_3 = x^2 + x + 1, \quad
\Phi_4 = x^2 + 1, \quad
\Phi_6 = x^2 - x + 1.
\]

For a prime \(p\),

\[
\Phi_p(x) = \frac{x^p - 1}{x - 1} = 1 + x + \dots + x^{p-1},
\]

and for a prime power,

\[
\Phi_{p^k}(x) = \Phi_p\bigl(x^{p^{k-1}}\bigr) = 1 + x^{p^{k-1}} + x^{2p^{k-1}} + \dots + x^{(p-1)p^{k-1}}.
\]

Thus \(\Phi_8 = x^4 + 1\) and \(\Phi_9 = x^6 + x^3 + 1\).

**Proposition.** For \(n > 1\),

\[
\Phi_n(1) =
\begin{cases}
p, & n = p^k \text{ for a prime } p \text{ and } k \ge 1, \\
1, & n \text{ has at least two distinct prime factors}.
\end{cases}
\]

Also \(\Phi_1(1) = 0\).

*Proof.* Divide \(x^n - 1 = (x-1)\prod_{d \mid n,\, d>1}\Phi_d(x)\) by \(x-1\). Evaluating the resulting identity

\[
1 + x + \dots + x^{n-1} = \prod_{\substack{d \mid n \\ d > 1}} \Phi_d(x)
\]

at \(x = 1\) gives

\[
n = \prod_{\substack{d \mid n \\ d > 1}} \Phi_d(1).
\]

Induct on \(n\). If \(n = p^k\), the divisors \(d > 1\) are \(p, p^2, \dots, p^k\). The induction hypothesis gives \(\Phi_{p^j}(1) = p\) for \(j < k\), so the product is \(p^{k-1}\Phi_{p^k}(1) = p^k\), hence \(\Phi_{p^k}(1) = p\). If \(n\) has at least two distinct prime factors, every proper divisor \(d > 1\) is either a prime power or has at least two distinct prime factors. By induction, the prime-power divisors \(p, p^2, \dots, p^{a_p}\) for each prime \(p \mid n\) contribute \(p^{a_p}\) in total, and every other proper divisor contributes \(1\). The product of the proper values is therefore \(\prod_{p \mid n} p^{a_p} = n\), so \(\Phi_n(1) = 1\). The case \(n = 1\) is immediate from \(\Phi_1 = x - 1\). \(\square\)

**Example.** Factor \(x^{12} - 1\). The divisors of \(12\) are \(1, 2, 3, 4, 6, 12\), so

\[
x^{12} - 1 = \Phi_1 \Phi_2 \Phi_3 \Phi_4 \Phi_6 \Phi_{12}.
\]

The first five factors are listed above, and the last is forced by the identity:

\[
\Phi_{12}(x) = x^4 - x^2 + 1.
\]

The value \(\Phi_{12}(1) = 1\) agrees with the proposition because \(12\) has two distinct prime factors. The degree count is \(1+1+2+2+2+4 = 12\).

**Counterexample.** The cyclotomic polynomial \(\Phi_4 = x^2 + 1\) is not \(x^4 - 1\). The latter factors as

\[
x^4 - 1 = (x-1)(x+1)(x^2+1) = \Phi_1 \Phi_2 \Phi_4,
\]

so it contains the roots of order \(1\), \(2\) and \(4\), not only the primitive fourth roots. Replacing \(\Phi_n\) by \(x^n - 1\) would replace the degree \(\varphi(n)\) by \(n\), which for \(n = 12\) is the difference between \(4\) and \(12\).

## Irreducibility over the rationals

**Theorem.** For every \(n \ge 1\), the cyclotomic polynomial \(\Phi_n\) is irreducible in \(\mathbb{Q}[x]\).

The theorem is false over fields of characteristic dividing \(n\). Over \(\mathbb{F}_2\), for example, \(x^2 + 1 = (x+1)^2\). The statement is specifically about characteristic zero.

*Proof for prime \(n = p\).* Start from

\[
\Phi_p(x) = \frac{x^p - 1}{x - 1} = x^{p-1} + x^{p-2} + \dots + x + 1.
\]

Substitute \(x + 1\):

\[
\Phi_p(x+1) = \frac{(x+1)^p - 1}{x}
= x^{p-1} + \binom{p}{1}x^{p-2} + \dots + \binom{p}{p-2}x + p.
\]

Every nonleading coefficient is divisible by \(p\), and the constant term \(p\) is not divisible by \(p^2\). Eisenstein's criterion at \(p\) makes \(\Phi_p(x+1)\) irreducible in \(\mathbb{Q}[x]\). The substitution \(x \mapsto x+1\) is an automorphism of \(\mathbb{Q}[x]\), so \(\Phi_p(x)\) is irreducible as well.

*Proof sketch for general \(n\).* Let \(f \in \mathbb{Z}[x]\) be a monic irreducible factor of \(\Phi_n\), and let \(\zeta\) be a root of \(f\). Then \(\zeta\) is a primitive \(n\)-th root of unity. We show that every primitive \(n\)-th root is a root of \(f\).

Let \(p\) be a prime with \(p \nmid n\). Suppose, for contradiction, that \(\zeta^p\) is not a root of \(f\). Since \(\zeta^p\) is another primitive \(n\)-th root and \(\Phi_n = f g\), it is a root of \(g\). Reduce the coefficients modulo \(p\). In a splitting field over \(\mathbb{F}_p\), the residue of \(\zeta\) is a root of \(f\), and the residue of \(\zeta^p\) is a root of \(g\). In characteristic \(p\),

\[
g(\zeta^p) = g(\zeta)^p,
\]

so \(g(\zeta) = 0\) as well. Thus \(f\) and \(g\) share the root \(\zeta\) modulo \(p\), and \(\Phi_n\) modulo \(p\) has a repeated root. Then \(x^n - 1\) modulo \(p\) has a repeated root. But

\[
\gcd(x^n - 1, n x^{n-1}) = 1 \quad \text{in } \mathbb{F}_p[x]
\]

because \(p \nmid n\), so \(x^n - 1\) is separable modulo \(p\). This is a contradiction. Therefore \(\zeta^p\) is a root of \(f\) for every prime \(p \nmid n\).

Every primitive \(n\)-th root has the form \(\zeta^k\) with \(\gcd(k,n) = 1\), and \(k\) is a product of primes that do not divide \(n\). Applying the previous paragraph one prime at a time shows that \(\zeta^k\) is a root of \(f\). Hence \(f\) has at least \(\varphi(n)\) roots, so \(\deg f \ge \varphi(n)\). Since \(f\) divides \(\Phi_n\) and \(\deg \Phi_n = \varphi(n)\), we get \(f = \Phi_n\). Therefore \(\Phi_n\) is irreducible. \(\square\)

The prime case has a self-contained Eisenstein proof. The general case is included because the reduction modulo \(p\) argument is the step that fails when \(p \mid n\), and that failure is exactly why the theorem needs characteristic zero.

## Cyclotomic extensions and examples

**Theorem.** Let \(\zeta_n\) be a primitive \(n\)-th root of unity. Then \(\mathbb{Q}(\zeta_n)/\mathbb{Q}\) is a Galois extension of degree \(\varphi(n)\), with Galois group

\[
\mathrm{Gal}\bigl(\mathbb{Q}(\zeta_n)/\mathbb{Q}\bigr) \cong (\mathbb{Z}/n\mathbb{Z})^{\times}.
\]

*Proof.* The field \(\mathbb{Q}(\zeta_n)\) is the splitting field of \(x^n - 1\), so it is normal, and it is separable because the characteristic is zero. Hence it is Galois. The minimal polynomial of \(\zeta_n\) over \(\mathbb{Q}\) is \(\Phi_n\) by the irreducibility theorem, so \([\mathbb{Q}(\zeta_n):\mathbb{Q}] = \deg \Phi_n = \varphi(n)\).

For each \(k\) with \(\gcd(k,n) = 1\), the assignment \(\sigma_k(\zeta_n) = \zeta_n^k\) extends to a \(\mathbb{Q}\)-automorphism of \(\mathbb{Q}(\zeta_n)\). The inverse is \(\sigma_{k^{-1}}\), and \(\sigma_k \sigma_l = \sigma_{kl}\), so the map \(k \mapsto \sigma_k\) is a homomorphism from \((\mathbb{Z}/n\mathbb{Z})^{\times}\) into the Galois group. Distinct \(k\) give distinct automorphisms because they send \(\zeta_n\) to distinct roots. Both groups have \(\varphi(n)\) elements, so the map is an isomorphism. \(\square\)

**Worked example: \(n = 12\).** The primitive twelfth roots are \(\zeta_{12}^k\) for \(k \in \{1,5,7,11\}\), and

\[
\Phi_{12}(x) = x^4 - x^2 + 1.
\]

The extension \(\mathbb{Q}(\zeta_{12})/\mathbb{Q}\) has degree \(\varphi(12) = 4\). Concretely, \(\zeta_{12} = e^{\pi i/6}\) satisfies

\[
\zeta_{12}^3 = i, \qquad \zeta_{12}^2 = \frac{1 + i\sqrt{3}}{2},
\]

so \(\mathbb{Q}(\zeta_{12}) = \mathbb{Q}(i, \sqrt{3})\), a biquadratic extension of degree \(4\). The group of units modulo \(12\) is

\[
(\mathbb{Z}/12\mathbb{Z})^{\times} = \{1, 5, 7, 11\},
\]

and every element has square \(1\), so the Galois group is \(C_2 \times C_2\), not the cyclic group \(C_4\). The factorisation

\[
x^{12} - 1 = (x-1)(x+1)(x^2+x+1)(x^2+1)(x^2-x+1)(x^4-x^2+1)
\]

shows the six cyclotomic factors, one for each divisor of \(12\).

**Misconception.** A primitive \(n\)-th root of unity is not the same thing as a primitive root modulo \(n\). The first is a complex number whose order is exactly \(n\). The second is an integer whose powers generate the whole unit group \((\mathbb{Z}/n\mathbb{Z})^{\times}\). The exponent \(k\) in \(\zeta_n^k\) only has to be coprime to \(n\), while a primitive root modulo \(n\) generates every unit. For \(n = 8\), the primitive eighth roots are \(\zeta_8, \zeta_8^3, \zeta_8^5, \zeta_8^7\), but \((\mathbb{Z}/8\mathbb{Z})^{\times}\) is \(C_2 \times C_2\) and has no primitive root at all. The two phrases coincide only in special cases, such as prime \(n\).

## Connections and related ideas

The factorisation \(x^n - 1 = \prod_{d \mid n} \Phi_d(x)\) is the prototype for the Galois theory of roots of unity. The degree \(\varphi(n)\), the group \((\mathbb{Z}/n\mathbb{Z})^{\times}\) and the irreducibility of \(\Phi_n\) are the three facts that constructible polygons, Kummer extensions and the arithmetic of cyclotomic fields all use. The next step is to ask which subfields of \(\mathbb{Q}(\zeta_n)\) correspond to which subgroups of the unit group, which is the fundamental theorem applied to this extension.
