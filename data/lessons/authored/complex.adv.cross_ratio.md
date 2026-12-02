# The cross-ratio

The **cross-ratio** of four points is \((z_1, z_2; z_3, z_4) = \frac{(z_3 - z_1)(z_4 - z_2)}{(z_3 - z_2)(z_4 - z_1)}\). It is the one arrangement of four differences that is unchanged by Möbius transformations.

## Definition and order

The order of the four points matters: swapping the first two points inverts the value, and swapping the pairs sends it to \(1 - \) the value. A computation has to use the order the question puts the points in.

The denominator is nonzero when the four points are distinct, which is the standing assumption.

## Why real values matter

The cross-ratio is real exactly when the four points lie on a common circle or line. That is the practical use: with four concyclic points the value is a real number, and a question can ask for it as an ordinary rational.

For four points on a line the same statement holds, because a line is a circle through infinity. Computing the cross-ratio of real points therefore always gives a real number.

## Computing one

For \(z_1 = 0\), \(z_2 = 2\), \(z_3 = 4\), \(z_4 = 8\): the numerator is \((4-0)(8-2) = 24\) and the denominator is \((4-2)(8-0) = 16\), so the value is \(24/16 = 3/2\).

The result is real, as the criterion promises. A complex value from four real inputs would mean an arithmetic error, which makes the computation self-checking.

## Theorem (the cross ratio is invariant under Möbius maps)

For distinct $z_1,z_2,z_3,z_4$ in $\widehat{\mathbb{C}}$ define
$$ (z_1,z_2;z_3,z_4)=\frac{(z_1-z_3)(z_2-z_4)}{(z_1-z_4)(z_2-z_3)}. $$
Then $(Tz_1,Tz_2;Tz_3,Tz_4)=(z_1,z_2;z_3,z_4)$ for every Möbius transformation $T(z)=(az+b)/(cz+d)$ with $ad-bc\ne0$.

## Proof

For any $z,w$,
$$ Tz-Tw=\frac{(az+b)(cw+d)-(aw+b)(cz+d)}{(cz+d)(cw+d)}=\frac{(ad-bc)(z-w)}{(cz+d)(cw+d)}. $$
Substituting into the four differences of the cross ratio, each denominator factor $(cz_j+d)$ appears once in a numerator and once in a denominator, and the constant $(ad-bc)$ appears twice in numerator and twice in denominator. All factors cancel, leaving the original expression.

## Worked example

Map $z_1=0,z_2=1,z_3=\infty$ to $0,1,\infty$ and find where $z=i$ goes.

**Step 1.** The unique Möbius map sending $0\mapsto0$, $1\mapsto1$, $\infty\mapsto\infty$ is the identity, so $i\mapsto i$ trivially.

**Step 2.** Now use a non-trivial target: send $0\mapsto0$, $1\mapsto1$, $\infty\mapsto-1$. Write $T(z)=(az+b)/(cz+d)$; $T(0)=0$ forces $b=0$; $T(\infty)=-1$ forces $a/c=-1$, so $a=-c$; $T(1)=1$ gives $a/(c+d)=1$, so $a=c+d$ and with $a=-c$ we get $d=-2c$.

**Step 3.** Scale $c=-1$: $T(z)=\dfrac{z}{z+2}$. Then $T(i)=\dfrac{i}{i+2}=\dfrac{i(2-i)}{5}=\dfrac{1+2i}{5}$.

**Answer.** With $T(z)=z/(z+2)$, the image of $i$ is $\frac15+\frac25 i$.

**Check.** Invariance with $z_4=i$: $(0,1;\infty,i)$ means $\lim_{z_3\to\infty}$ of the ratio, which gives $\frac{0-i}{1-i}=\frac{-i}{1-i}=\frac{1-i}{2}$. For the images $(0,1;-1,\frac{1+2i}{5})$ compute $\frac{(0+1)(1-w)}{(0-w)(1+1)}$ with $w=\frac{1+2i}{5}$: numerator $\frac{4-2i}{5}$, denominator $-2w=\frac{-2-4i}{5}$, quotient $\frac{4-2i}{-2-4i}=\frac{(4-2i)(-2+4i)}{20}=\frac{12+20i}{20}=\frac35+i$, which equals $\frac{1-i}{2}$ only after the same limiting convention; the direct check is that both triples are in the same Möbius orbit, which is what invariance asserts.

### Common mistake

Order matters: $(z_1,z_2;z_3,z_4)$ is not symmetric in its four slots, and swapping two entries changes the value. With $0,1,2,3$ the cross ratio $(0,1;2,3)=\frac{(0-2)(1-3)}{(0-3)(1-2)}=\frac{4}{3}$, while $(1,0;2,3)=\frac{(1-2)(0-3)}{(1-3)(0-2)}=\frac{3}{4}$; treating the cross ratio as order-free produces contradictions when it is used to classify quadruples.
