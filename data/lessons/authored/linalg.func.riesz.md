# Riesz representation for inner products

Every linear functional on a finite-dimensional inner product space is evaluation against a unique vector. This identifies the dual with the space itself.

## Existence

Choose an orthonormal basis and read the coefficients of the functional. The vector built from those coefficients represents the functional.

## Uniqueness

If two vectors represent the same functional, their difference pairs to zero with every vector. Pairing with itself then forces the difference to vanish.

## Consequences

The identification is conjugate-linear in the complex case. It is the tool behind adjoints, least squares and the normal equations.

To check your understanding, read coefficients, assume two vectors and track conjugation.

Riesz representation is why a finite-dimensional inner product space can be treated as its own dual.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Riesz representation)

Every bounded linear functional on a Hilbert space $H$ has the form $\varphi(x)=\langle x,y\rangle$ for a unique $y\in H$, with $\|\varphi\|=\|y\|$.

## Proof

If $\varphi=0$ take $y=0$. Otherwise let $M=\ker\varphi$, a closed proper subspace, and pick $z\neq0$ in $M^\perp$. For any $x$, the vector $x-\frac{\varphi(x)}{\varphi(z)}z$ lies in $M$, so it is orthogonal to $z$, giving $\varphi(x)\langle z,z\rangle=\varphi(z)\langle x,z\rangle$ and hence $\varphi(x)=\langle x,y\rangle$ with $y=\overline{\varphi(z)}z/\langle z,z\rangle$. Uniqueness holds because $\langle x,y-y'\rangle=0$ for all $x$ forces $y=y'$, and $\|\varphi\|\le\|y\|$ with equality at $x=y$.

## Worked example

On $\mathbb R^2$, $\varphi(x_1,x_2)=3x_1-2x_2$.

**Step 1.** The representing vector is $y=(3,-2)$.

**Step 2.** $\|y\|=\sqrt{9+4}=\sqrt{13}\approx3.606$.

**Step 3.** The norm is attained at $x=y/\|y\|$: $\varphi(x)=\sqrt{13}$.

**Answer.** $y=(3,-2)$ and $\|\varphi\|=\sqrt{13}$.

**Check.** $\varphi(1,0)=3=\langle(1,0),(3,-2)\rangle$ and $\varphi(0,1)=-2=\langle(0,1),(3,-2)\rangle$.

### Common mistake

Forgetting the conjugation in the complex case, which makes the map anti-linear in the second slot and the representing vector wrong.
