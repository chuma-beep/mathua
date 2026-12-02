# Elliptic Curves and BSD

**Elliptic curve:** A nonsingular cubic \(E: y^2 = x^3+ax+b\) whose discriminant is nonzero, i.e. \(4a^3+27b^2\) differs from 0. Its points form an abelian group under chord-tangent addition, and over the rationals that group is finitely generated (Mordell-Weil).

## Worked: doubling on y squared equals x cubed minus 2

Take \(E: y^2 = x^3-2\) and \(P = (3,5)\); double it via the tangent slope \(m = 3x^2/2y\):
1. Slope at \(P\): \(m = 27/10\).
2. New \(x\): \(m^2-2x = 729/100-6 = 129/100\).
3. Reflect for the new \(y\): \(m(x-x_{new})-y = (27/10)(171/100)-5 = -383/1000\).

So \(2P = (129/100, -383/1000)\) lies on \(E\): doubling manufactures genuine new rationals from old.

## Worked: Hasse count mod 5

Take \(E: y^2 = x^3+1\) over the field of 5 elements and count points:
1. \(x = 0\) gives \(y^2 = 1\), so \(y = 1, 4\): two points.
2. \(x = 1\) gives \(y^2 = 2\): no solution (squares mod 5 are 0, 1, 4); \(x = 2\) gives \(y^2 = 9 = 4\), so \(y = 2, 3\): two points.
3. \(x = 3\) gives \(y^2 = 28 = 3\): none; \(x = 4\) gives \(y^2 = 65 = 0\), so \(y = 0\): one point; plus the point at infinity: 6 total.

So the count is 6 against \(p+1 = 6\): error 0, inside Hasse's \(2\sqrt{5}\) bound.

## Worked: rank zero and BSD

Take \(E: y^2 = x^3-x\) over the rationals:
1. Rational points: \((-1,0)\), \((0,0)\), \((1,0)\), plus infinity, each doubling to infinity.
2. So every rational point is torsion: the rank is 0 with no point of infinite order.
3. BSD predicts \(L(E,1)\) differs from 0 for rank 0, and indeed it is about 0.66.

So torsion-only forces rank 0 while the L-value stays nonzero: BSD holding in the simplest case.

## Theorem (the group law and Mordell–Weil)

Let $E:y^2=x^3+ax+b$ with $4a^3+27b^2\ne0$. The set $E(\mathbb Q)$ together with the point at infinity $O$ forms an abelian group under the chord–tangent law, in which collinear triples sum to $O$; and $E(\mathbb Q)\cong\mathbb Z^{r}\oplus E(\mathbb Q)_{\mathrm{tors}}$ with $r$ finite and $E(\mathbb Q)_{\mathrm{tors}}$ one of the fifteen groups listed by Mazur.

## Proof

*Group law.* The line through $P,Q\in E$ meets the cubic in a third point $R$ by Bézout, and $P+Q:=-R$ is rational whenever $P,Q$ are. Commutativity is clear from the symmetry of the construction. Associativity is checked by comparing the two cubics through the nine points involved: both pass through the same eight, so they share the ninth, which yields the identity $(P+Q)+R=P+(Q+R)$. The point $O$ is the identity and $-P$ is the reflection in the $x$-axis, so the axioms hold. Non-singularity ($4a^3+27b^2\ne0$) is what makes every line meet the curve in exactly three points.

*Mordell–Weil.* The weak Mordell–Weil theorem shows $E(\mathbb Q)/2E(\mathbb Q)$ is finite, and the height function $h$ satisfies $h(2P)=4h(P)+O(1)$; a descent on heights then shows the classes generate the whole group, so $E(\mathbb Q)$ is finitely generated and the structure theorem for finitely generated abelian groups gives the displayed form. $\square$

## Worked example

Compute $2P$ on $E:y^2=x^3-2$ for $P=(3,5)$.

**Step 1.** Here $a=0$, so the tangent slope at $P$ is $\lambda=(3x_1^2+a)/(2y_1)=(27+0)/10=\frac{27}{10}$.

**Step 2.** $x_3=\lambda^2-2x_1=\frac{729}{100}-6=\frac{129}{100}$.

**Step 3.** $y_3=\lambda(x_1-x_3)-y_1=\frac{27}{10}\left(3-\frac{129}{100}\right)-5=\frac{4617}{1000}-\frac{5000}{1000}=-\frac{383}{1000}$.

**Step 4.** So $2P=\left(\frac{129}{100},-\frac{383}{1000}\right)$.

**Answer.** $2P=\left(\frac{129}{100},-\frac{383}{1000}\right)$, a rational point of large height, as expected from $h(2P)\approx4h(P)$.

**Check.** $\left(\frac{383}{1000}\right)^2=\frac{146689}{1000000}=0.146689$ and $\left(\frac{129}{100}\right)^3-2=\frac{2146689}{1000000}-2=0.146689$, so the point lies on the curve.

### Common mistake

Treating $E(\mathbb Q)$ as finite or as a free abelian group with no torsion. Curves such as $y^2=x^3-x$ have rank 0 and torsion $\mathbb Z/2\times\mathbb Z/2$ from $(0,0),(1,0),(-1,0)$, so rank and torsion are separate invariants.
