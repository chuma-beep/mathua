# Elliptic curve cryptography

Elliptic curve cryptography replaces modular multiplication with addition on a curve. The group law is geometric, and the discrete logarithm problem becomes harder for the same key size.

## The curve equation

A short Weierstrass curve has the form y squared equals x cubed plus a x plus b. Points satisfy the equation modulo a prime, together with a point at infinity.

## The group law

Two points add by drawing a line, finding the third intersection and reflecting. The slope is a rational function of the coordinates, computed modulo the prime.

## Key size

The number of points is close to the prime by Hasse's bound. That bound is why a much smaller elliptic curve matches the security of a large multiplicative group.

To check your understanding, evaluate the right side, compute the slope numerator and state Hasse's bound.

Elliptic curve cryptography is the same discrete logarithm idea on a richer group, and the group law is where the arithmetic lives.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the chord–tangent law makes an elliptic curve a group)

Let $E:y^{2}=x^{3}+ax+b$ over a field $K$ with $4a^{3}+27b^{2}\ne0$. With the point at infinity $\mathcal O$ as identity and the rule "three collinear points on $E$ sum to $\mathcal O$", the set $E(K)$ is an abelian group.

## Proof

The law is closed: a line meets the cubic in three points counted with multiplicity (Bézout, or explicit substitution giving a cubic in $x$), and the third point is again on $E$ because the curve is symmetric about the $x$-axis. The point $\mathcal O$ is the identity because a vertical line meets $E$ only at $(x,\pm y)$ plus $\mathcal O$, so $P+(-P)=\mathcal O$.

Commutativity is immediate from the symmetry of the chord construction. Associativity is the substantial axiom; it follows because the group law is the restriction of the divisor class group $\mathrm{Pic}^{0}(E)$, which is a group by construction, and $P\mapsto[P]-[\mathcal O]$ is a bijection onto it.

## Worked example

Work on $E:y^{2}=x^{3}+x+1$ over $\mathbb F_{5}$.

**Step 1.** List points: squares mod $5$ are $0,1,4$. At $x=0$ the value is $1$, so $(0,\pm1)$; at $x=2$ it is $11\equiv1$, so $(2,\pm1)$; at $x=3$ it is $31\equiv1$, so $(3,\pm1)$; at $x=4$ it is $69\equiv4$, so $(4,\pm2)$. Nine points with $\mathcal O$.

**Step 2.** Add $P=(0,1)$ and $Q=(2,1)$. The slope is $(1-1)/(2-0)=0$, so the line is $y=1$. Substituting into $y^{2}=x^{3}+x+1$ gives $x^{3}+x=0$, that is $x(x^{2}+1)=0$, with roots $0$, $2$, $3$ mod $5$. The third point is $(3,1)$, and the sum is its negative: $P+Q=(3,4)$.

**Step 3.** Double $P$. The tangent slope is $(3x^{2}+a)/(2y)=(0+1)/2=3$ mod $5$. The tangent is $y=1+3x$; substituting gives $x^{3}+x^{2}=0$, with a double root at $0$ and a simple root at $x=4$. The third point is $(4,3)$, so $2P=(4,2)$.

**Answer.** $P+Q=(3,4)$ and $2P=(4,2)$.

**Check.** $(4,2)$ satisfies $y^{2}=4$ and $x^{3}+x+1=64+4+1=69\equiv4$ mod $5$, so it is on the curve, and Hasse's bound $|N-6|\le2\sqrt5\approx4.47$ allows the count $N=9$.

### Common mistake

Adding coordinates componentwise. On a curve, $(x_1,y_1)+(x_2,y_2)\ne(x_1+x_2,\,y_1+y_2)$; the second point must lie on the same line first. The other classic error is using the $y=1$ chord rule when the two $y$-values differ and then forgetting to negate the third intersection.
