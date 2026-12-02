# Möbius Transformations

**Mobius transformation:** The map $w=(az+b)/(cz+d)$ with $ad-bc \ne 0$ is bijective on the sphere $\hat{\mathbb C}$. These maps form the group $PSL(2,\mathbb C)$: they preserve cross-ratios and send circles and lines to circles and lines.

## Worked: one over z is the swap map

Check $w=1/z$ against the definition:
1. Read the coefficients: $a=0$, $b=1$, $c=1$, $d=0$.
2. Test the determinant: $ad-bc=0-1=-1 \ne 0$.
3. Track the poles: $w$ sends 0 to $\infty$ and $\infty$ to 0.

So $1/z$ is Mobius: inversion plus reflection, swapping inside and outside the unit circle.

## Worked: one over z fixes the unit circle

Apply $w=1/z$ to $|z|=1$:
1. Take moduli: $|w|=1/|z|$.
2. Impose $|z|=1$: then $|w|=1$ as well.
3. Conclude the unit circle maps onto itself, inside exchanging with outside.

So Mobius maps preserve the circle-line family: this one sends the unit circle to itself while swapping 0 with $\infty$.

## Worked: pinning three points with z minus one over z plus one

Study $w=(z-1)/(z+1)$:
1. Plug in $z=1$: $w=0/2=0$.
2. Plug in $z=-1$: the denominator vanishes, so $w=\infty$.
3. Let $|z|$ grow: $w$ tends to 1.

So one Mobius map sends 1 to 0, $-1$ to $\infty$, and $\infty$ to 1; in general any three distinct points go to any other three, which is 3-transitivity.

## Theorem (Möbius transformations map circles to circles)

A map $T(z)=\dfrac{az+b}{cz+d}$ with $ad-bc\neq 0$ is a bijection of the Riemann sphere $\widehat{\mathbb{C}}$ that is analytic wherever $cz+d\neq 0$, and it sends every circle or line in $\widehat{\mathbb{C}}$ to a circle or line, because the two families are exactly the sets on which a suitable cross-ratio is real.

## Proof

First, $T$ is injective: $T(z_1)=T(z_2)$ gives $(az_1+b)(cz_2+d)=(az_2+b)(cz_1+d)$, and the cross terms cancel to $(ad-bc)(z_1-z_2)=0$. It is surjective on $\widehat{\mathbb{C}}$ because $w=T(z)$ inverts as $z=\dfrac{dw-b}{-cw+a}$, again using $ad-bc\neq 0$. The four elementary maps $z\mapsto z+b$, $z\mapsto az$, $z\mapsto 1/z$ and their compositions generate $T$; the first two are similarities, which plainly preserve circles and lines, so it remains to check $z\mapsto 1/z$. Put $w=1/z$ with $z=x+iy$: then $w=\bar z/|z|^2$, so $x=u/(u^2+v^2)$ and $y=-v/(u^2+v^2)$. A circle $x^2+y^2+Dx+Ey+F=0$ becomes $1+Du-Ev+F(u^2+v^2)=0$, which is a circle when $F\neq 0$ and a line when $F=0$. Hence the family of circles and lines is preserved, and the inverse image statement follows by applying the same argument to $T^{-1}$.

## Worked example

Map the upper half-plane onto the unit disc with $T(z)=\dfrac{z-i}{z+i}$.

**Step 1.** Check three boundary points. On the real axis $z=t\in\mathbb{R}$,
$$|T(t)|=\frac{|t-i|}{|t+i|}=1,$$
since the two factors are conjugates. So the real axis, which is the boundary of the half-plane, goes to the unit circle.

**Step 2.** Check one interior point. $T(i)=0$, and $T(2i)=\dfrac{i}{3i}=\tfrac13$, both inside the unit disc.

**Step 3.** Check that the image is the whole disc by inverting: $w=\dfrac{z-i}{z+i}$ gives $z=\dfrac{-i(w+1)}{w-1}$, which is finite for every $w\neq 1$ and sends $|w|<1$ to $\operatorname{Im}z>0$.

**Answer.** $T$ maps $\{\operatorname{Im}z>0\}$ bijectively onto $\{|w|<1\}$, with $T(i)=0$ and $T(\infty)=1$.

**Check.** The boundary point $z=0$ goes to $-1$, of modulus 1, and the interior point $z=2i$ goes to $1/3$, of modulus less than 1, consistent with the half-plane landing inside the disc.

### Common mistake

A fractional linear formula with $ad-bc=0$ is not a Möbius transformation at all: $T(z)=\dfrac{2z+2}{z+1}=2$ for $z\neq -1$ collapses the plane to a point. Always check the determinant before reasoning about circles and discs.
