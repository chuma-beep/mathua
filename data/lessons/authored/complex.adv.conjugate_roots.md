# Conjugate roots of real polynomials

A polynomial with real coefficients that has \(3 - 2i\) as a root must also have \(3 + 2i\) as a root. The reason is that conjugation commutes with real arithmetic, and it forces the non-real roots to appear in pairs.

## Why pairs appear

For a polynomial \(p\) with real coefficients, \(p(\bar z) = \overline{p(z)}\): conjugating the input conjugates the output, because the coefficients are unchanged by conjugation. So if \(p(z_0) = 0\), then \(\overline{p(z_0)} = 0\), which is \(p(\bar z_0) = 0\).

The pair is therefore not a coincidence of the example but a theorem. Only the pair with the same real part and the opposite imaginary part qualifies; \(-3 + 2i\) is not forced by \(3 - 2i\).

## Multiplicity and degree

The pairing preserves multiplicity: if \(z_0\) is a root of multiplicity \(k\), so is \(\bar z_0\), because the factorisation over the reals pairs \((z - z_0)(z - \bar z_0) = z^2 - 2\operatorname{Re}(z_0) z + |z_0|^2\), a real quadratic.

So a real polynomial factors into linear factors for its real roots and irreducible real quadratics for its conjugate pairs, which is the version of the fundamental theorem of algebra that stays inside the reals.

## Counting roots

A real polynomial of odd degree has at least one real root, because the non-real roots come in pairs and cannot account for an odd count. A polynomial of degree four with two non-real roots therefore has two real roots, counted with multiplicity.

That counting is often enough to answer a question without finding any root: degree minus the number of non-real roots, each counted twice, is the number of real roots.

## Theorem (conjugate pairs for real polynomials)

Let $p(z)=a_nz^n+\cdots+a_0$ with every $a_j$ real. If $p(z_0)=0$ then $p(\overline{z_0})=0$, and the multiplicity of $\overline{z_0}$ equals that of $z_0$.

## Proof

Conjugation is a field automorphism fixing the reals, so for real coefficients
$$ p(\overline{z_0})=\sum a_j\overline{z_0}^{\,j}=\overline{\sum a_j z_0^{\,j}}=\overline{p(z_0)}=0. $$
For multiplicities, write $p(z)=(z-z_0)^m q(z)$ with $q(z_0)\ne0$; conjugating the identity gives $p(z)=(\overline z-\overline{z_0})^m\overline{q(\overline z)}$ when coefficients are real, so $p$ has a zero of order at least $m$ at $\overline{z_0}$. Applying the same argument to $\overline{z_0}$ gives equality.

## Worked example

Factor $p(z)=z^4+4$ over the reals and over the complex numbers.

**Step 1.** Solve $z^4=-4=4e^{i\pi}$, giving $z=\sqrt2\,e^{i(\pi+2\pi k)/4}$ for $k=0,1,2,3$: $z=\sqrt2e^{i\pi/4},\sqrt2e^{i3\pi/4},\sqrt2e^{i5\pi/4},\sqrt2e^{i7\pi/4}$.

**Step 2.** In Cartesian form these are $1+i$, $-1+i$, $-1-i$, $1-i$ — two conjugate pairs.

**Step 3.** Pair them: $(z-(1+i))(z-(1-i))=z^2-2z+2$ and $(z-(-1+i))(z-(-1-i))=z^2+2z+2$.

**Answer.** $z^4+4=(z^2-2z+2)(z^2+2z+2)$, a product of real quadratics with negative discriminants.

**Check.** Expand: $z^4+(2-2)z^3+(2+2-4)z^2+(4-4)z+4=z^4+4$, matching.

### Common mistake

Real coefficients do not force every root to be real, only that non-real roots occur in conjugate pairs, and a real root has no partner. The polynomial $z^2+1$ has the conjugate pair $\pm i$ and no real root, while $z^2-1$ has the two real roots $\pm1$, which are their own conjugates and must not be double counted.
